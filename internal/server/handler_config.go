package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ardianryan/dapodik-bridge/internal/config"
	"github.com/ardianryan/dapodik-bridge/internal/models"
)

type dbConfigRequest struct {
	Host      string `json:"db_host"`
	Port      int    `json:"db_port"`
	User      string `json:"db_user"`
	Password  string `json:"db_password"`
	Name      string `json:"db_name"`
	SaveToEnv *bool  `json:"save_to_env,omitempty"`
}

type dbConfigResponse struct {
	Host       string `json:"db_host"`
	Port       int    `json:"db_port"`
	User       string `json:"db_user"`
	Name       string `json:"db_name"`
	DatabaseUp bool   `json:"database_up"`
	SavedToEnv bool   `json:"saved_to_env,omitempty"`
	LastError  string `json:"last_error,omitempty"`
}

func (s *Server) handleDBConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	switch r.Method {
	case http.MethodGet:
		host, port, user, dbName := s.db.ActiveTarget()
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		resp := dbConfigResponse{
			Host:       host,
			Port:       port,
			User:       user,
			Name:       dbName,
			DatabaseUp: s.db.IsHealthy(ctx),
			LastError:  s.db.LastError(),
		}
		writeJSON(w, http.StatusOK, resp, &models.MetaInfo{
			Database:    dbName,
			BridgeVer:   config.AppVersion,
			ExecutionMs: time.Since(start).Milliseconds(),
		})

	case http.MethodPost:
		var req dbConfigRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Format JSON tidak valid", time.Since(start).Milliseconds())
			return
		}

		req.Host = strings.TrimSpace(req.Host)
		req.User = strings.TrimSpace(req.User)
		req.Name = strings.TrimSpace(req.Name)

		if req.Host == "" || strings.ContainsAny(req.Host, "\r\n\x00") {
			writeJSONError(w, http.StatusBadRequest, "DB Host wajib diisi dan tidak boleh mengandung karakter kontrol", time.Since(start).Milliseconds())
			return
		}
		if req.Port < 1 || req.Port > 65535 {
			writeJSONError(w, http.StatusBadRequest, "DB Port harus di antara 1 sampai 65535", time.Since(start).Milliseconds())
			return
		}
		if req.User == "" || strings.ContainsAny(req.User, "\r\n\x00") {
			writeJSONError(w, http.StatusBadRequest, "DB User wajib diisi dan tidak boleh mengandung karakter kontrol", time.Since(start).Milliseconds())
			return
		}
		if req.Name == "" || strings.ContainsAny(req.Name, "\r\n\x00") {
			writeJSONError(w, http.StatusBadRequest, "Nama Database wajib diisi dan tidak boleh mengandung karakter kontrol", time.Since(start).Milliseconds())
			return
		}
		if strings.ContainsAny(req.Password, "\r\n\x00") {
			writeJSONError(w, http.StatusBadRequest, "Password tidak boleh mengandung karakter kontrol", time.Since(start).Milliseconds())
			return
		}

		saveEnv := true
		if req.SaveToEnv != nil {
			saveEnv = *req.SaveToEnv
		}

		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()

		connErr := s.db.UpdateConfigAndReconnect(ctx, req.Host, req.Port, req.User, req.Password, req.Name)
		host, port, user, dbName := s.db.ActiveTarget()

		saved := false
		if saveEnv {
			envPath := ".env"
			if exe, err := os.Executable(); err == nil {
				envPath = filepath.Join(filepath.Dir(exe), ".env")
			}
			if err := config.SaveDBConfigToEnv(envPath, host, port, user, req.Password, dbName); err == nil {
				saved = true
			}
		}

		resp := dbConfigResponse{
			Host:       host,
			Port:       port,
			User:       user,
			Name:       dbName,
			DatabaseUp: connErr == nil,
			SavedToEnv: saved,
		}
		meta := &models.MetaInfo{
			Database:    dbName,
			BridgeVer:   config.AppVersion,
			ExecutionMs: time.Since(start).Milliseconds(),
		}

		if connErr != nil {
			resp.LastError = connErr.Error()
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(models.Response{
				Success:   false,
				Message:   fmt.Sprintf("Pengaturan disimpan, tetapi koneksi database gagal: %v", connErr),
				Error:     connErr.Error(),
				Data:      resp,
				Meta:      meta,
				Timestamp: time.Now(),
			})
			return
		}

		writeJSON(w, http.StatusOK, resp, meta)

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed. Use GET or POST", 0)
	}
}
