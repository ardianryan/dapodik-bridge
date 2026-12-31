package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ardianryan/dapodik-bridge/internal/config"
	"github.com/ardianryan/dapodik-bridge/internal/models"
)

type wsConfigRequest struct {
	WSURL     string `json:"dapodik_ws_url"`
	WSToken   string `json:"dapodik_ws_token"`
	NPSN      string `json:"school_npsn"`
	SaveToEnv *bool  `json:"save_to_env,omitempty"`
}

type wsConfigResponse struct {
	WSURL            string `json:"dapodik_ws_url"`
	NPSN             string `json:"school_npsn"`
	TokenConfigured  bool   `json:"token_configured"`
	BridgeKeySet     bool   `json:"bridge_api_key_configured"`
	SavedToEnv       bool   `json:"saved_to_env,omitempty"`
	WebServiceUp     bool   `json:"webservice_up,omitempty"`
	WebServiceStatus int    `json:"webservice_status,omitempty"`
	WebServiceError  string `json:"webservice_error,omitempty"`
}

func (s *Server) handleWSConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	switch r.Method {
	case http.MethodGet:
		wsURL := s.cfg.DapodikWSURL
		if wsURL == "" {
			wsURL = config.DefaultDapodikWSURL
		}
		resp := wsConfigResponse{
			WSURL:           wsURL,
			NPSN:            s.cfg.SchoolNPSN,
			TokenConfigured: s.cfg.DapodikWSToken != "",
			BridgeKeySet:    s.cfg.APIKey != "",
		}
		writeJSON(w, http.StatusOK, resp, &models.MetaInfo{
			BridgeVer:   config.AppVersion,
			ExecutionMs: time.Since(start).Milliseconds(),
		})

	case http.MethodPost:
		var req wsConfigRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Format JSON tidak valid", time.Since(start).Milliseconds())
			return
		}

		wsURL := strings.TrimRight(strings.TrimSpace(req.WSURL), "/")
		if wsURL == "" {
			wsURL = config.DefaultDapodikWSURL
		}
		npsn := strings.TrimSpace(req.NPSN)
		wsToken := strings.TrimSpace(req.WSToken)

		if strings.ContainsAny(wsURL, "\r\n\x00") || strings.ContainsAny(npsn, "\r\n\x00") || strings.ContainsAny(wsToken, "\r\n\x00") {
			writeJSONError(w, http.StatusBadRequest, "Input tidak boleh mengandung karakter kontrol", time.Since(start).Milliseconds())
			return
		}
		parsedURL, err := url.Parse(wsURL)
		if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
			writeJSONError(w, http.StatusBadRequest, "DAPODIK_WS_URL harus berupa URL http/https yang valid (contoh: http://127.0.0.1:5774/WebService)", time.Since(start).Milliseconds())
			return
		}
		if npsn == "" {
			writeJSONError(w, http.StatusBadRequest, "SCHOOL_NPSN wajib diisi", time.Since(start).Milliseconds())
			return
		}

		// Preserve existing server-side token if field is left empty.
		if wsToken == "" {
			wsToken = s.cfg.DapodikWSToken
		}

		s.cfg.DapodikWSURL = wsURL
		s.cfg.SchoolNPSN = npsn
		s.cfg.DapodikWSToken = wsToken

		saveEnv := true
		if req.SaveToEnv != nil {
			saveEnv = *req.SaveToEnv
		}
		saved := false
		if saveEnv {
			envPath := ".env"
			if exe, err := os.Executable(); err == nil {
				envPath = filepath.Join(filepath.Dir(exe), ".env")
			}
			if err := config.SaveWSConfigToEnv(envPath, wsURL, req.WSToken, npsn); err == nil {
				saved = true
			}
		}

		resp := wsConfigResponse{
			WSURL:           wsURL,
			NPSN:            npsn,
			TokenConfigured: wsToken != "",
			BridgeKeySet:    s.cfg.APIKey != "",
			SavedToEnv:      saved,
		}

		if wsToken != "" {
			ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
			defer cancel()

			testURL := fmt.Sprintf("%s/getSekolah?npsn=%s", wsURL, url.QueryEscape(npsn))
			httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, testURL, nil)
			if err == nil {
				httpReq.Header.Set("Authorization", "Bearer "+wsToken)
				httpReq.Header.Set("Accept", "application/json, text/plain, */*")
				httpResp, err := raporProxyClient.Do(httpReq)
				if err != nil {
					resp.WebServiceError = err.Error()
				} else {
					_, _ = io.Copy(io.Discard, io.LimitReader(httpResp.Body, 4096))
					_ = httpResp.Body.Close()
					resp.WebServiceStatus = httpResp.StatusCode
					resp.WebServiceUp = httpResp.StatusCode >= 200 && httpResp.StatusCode < 300
					if !resp.WebServiceUp {
						resp.WebServiceError = fmt.Sprintf("HTTP %d", httpResp.StatusCode)
					}
				}
			}
		}

		writeJSON(w, http.StatusOK, resp, &models.MetaInfo{
			BridgeVer:   config.AppVersion,
			ExecutionMs: time.Since(start).Milliseconds(),
		})

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed. Use GET or POST", 0)
	}
}
