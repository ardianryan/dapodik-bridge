package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/ardianryan/dapodik-bridge/internal/config"
	"github.com/ardianryan/dapodik-bridge/internal/models"
)

// raporProxyClient reuses TCP connections (HTTP keep-alive) when pushing batches to Dapodik WebService 5774.
var raporProxyClient = &http.Client{
	Timeout: 45 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        16,
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:     90 * time.Second,
	},
	// Never follow redirects so the server-side Dapodik WS token cannot leak to another host.
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type RaporPushRequest struct {
	Endpoint    string            `json:"endpoint,omitempty"`    // "postNilai" (default) or "postMatevRapor"
	SemesterID  string            `json:"semester_id,omitempty"` // Optional semester_id query param
	Table       string            `json:"table,omitempty"`       // Defaults to "rapor" for postNilai
	ChunkSize   int               `json:"chunk_size,omitempty"`  // Default 50, max 200
	Concurrency int               `json:"concurrency,omitempty"` // Default 2, max 4
	Retries     int               `json:"retries,omitempty"`     // Default 2, max 5
	Rows        []json.RawMessage `json:"rows"`                  // Grade or matev payloads
}

type RaporChunkResult struct {
	ChunkIndex int    `json:"chunk_index"`
	RowCount   int    `json:"row_count"`
	StatusCode int    `json:"status_code"`
	Attempts   int    `json:"attempts"`
	Success    bool   `json:"success"`
	Error      string `json:"error,omitempty"`
}

type RaporPushResult struct {
	Endpoint        string             `json:"endpoint"`
	TargetBaseURL   string             `json:"target_base_url"`
	TotalRows       int                `json:"total_rows"`
	ChunkSize       int                `json:"chunk_size"`
	Concurrency     int                `json:"concurrency"`
	ChunksTotal     int                `json:"chunks_total"`
	ChunksSucceeded int                `json:"chunks_succeeded"`
	ChunksFailed    int                `json:"chunks_failed"`
	Chunks          []RaporChunkResult `json:"chunks"`
}

var allowedRaporEndpoints = map[string]bool{
	"postNilai":      true,
	"postMatevRapor": true,
}

// handleRaporPush proxies batched e-Rapor writes to the official Dapodik WebService (port 5774)
// using a single server-side API key so clients only authenticate against dapodik-bridge.
// Only allowlisted rapor write endpoints are permitted; identity tables are never touched.
func (s *Server) handleRaporPush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed. Use POST", 0)
		return
	}

	start := time.Now()
	var req RaporPushRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 10<<20)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Format JSON tidak valid", time.Since(start).Milliseconds())
		return
	}

	endpoint := strings.TrimSpace(req.Endpoint)
	if endpoint == "" {
		endpoint = "postNilai"
	}
	if !allowedRaporEndpoints[endpoint] {
		writeJSONError(w, http.StatusForbidden, "Endpoint tidak diizinkan. Hanya 'postNilai' dan 'postMatevRapor' yang diperbolehkan.", time.Since(start).Milliseconds())
		return
	}

	if len(req.Rows) == 0 {
		writeJSONError(w, http.StatusBadRequest, "Field 'rows' wajib diisi minimal 1 data", time.Since(start).Milliseconds())
		return
	}

	wsURL := strings.TrimRight(strings.TrimSpace(s.cfg.DapodikWSURL), "/")
	if wsURL == "" {
		wsURL = config.DefaultDapodikWSURL
	}
	if strings.TrimSpace(s.cfg.DapodikWSToken) == "" {
		writeJSONError(w, http.StatusBadRequest, "DAPODIK_WS_TOKEN belum dikonfigurasi pada daemon bridge.", time.Since(start).Milliseconds())
		return
	}
	if strings.TrimSpace(s.cfg.SchoolNPSN) == "" {
		writeJSONError(w, http.StatusBadRequest, "SCHOOL_NPSN belum dikonfigurasi pada daemon bridge.", time.Since(start).Milliseconds())
		return
	}

	targetURL, err := buildRaporTargetURL(wsURL, endpoint, s.cfg.SchoolNPSN, req.SemesterID, req.Table)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, fmt.Sprintf("URL WebService tidak valid: %v", err), time.Since(start).Milliseconds())
		return
	}

	chunkSize := req.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 50
	} else if chunkSize > 200 {
		chunkSize = 200
	}

	concurrency := req.Concurrency
	if concurrency <= 0 {
		concurrency = 2
	} else if concurrency > 4 {
		concurrency = 4
	}

	retries := req.Retries
	if retries < 0 {
		retries = 0
	} else if retries > 5 {
		retries = 5
	}

	chunks := chunkRawMessages(req.Rows, chunkSize)
	results := make([]RaporChunkResult, len(chunks))

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, chunk := range chunks {
		wg.Add(1)
		go func(idx int, batch []json.RawMessage) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			results[idx] = sendRaporChunk(ctx, targetURL, s.cfg.DapodikWSToken, idx, batch, retries)
		}(i, chunk)
	}
	wg.Wait()

	succeeded := 0
	failed := 0
	for _, res := range results {
		if res.Success {
			succeeded++
		} else {
			failed++
		}
	}

	out := RaporPushResult{
		Endpoint:        endpoint,
		TargetBaseURL:   wsURL,
		TotalRows:       len(req.Rows),
		ChunkSize:       chunkSize,
		Concurrency:     concurrency,
		ChunksTotal:     len(chunks),
		ChunksSucceeded: succeeded,
		ChunksFailed:    failed,
		Chunks:          results,
	}

	meta := &models.MetaInfo{
		TotalCount:  len(req.Rows),
		Count:       succeeded,
		BridgeVer:   config.AppVersion,
		ExecutionMs: time.Since(start).Milliseconds(),
	}

	statusCode := http.StatusOK
	if failed > 0 && succeeded == 0 {
		statusCode = http.StatusBadGateway
	} else if failed > 0 {
		statusCode = http.StatusMultiStatus
	}

	writeJSON(w, statusCode, out, meta)
}

func buildRaporTargetURL(baseURL, endpoint, npsn, semesterID, table string) (string, error) {
	u, err := url.Parse(baseURL + "/" + endpoint)
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("scheme '%s' tidak didukung", u.Scheme)
	}
	q := u.Query()
	q.Set("npsn", npsn)
	if semesterID != "" {
		q.Set("semester_id", semesterID)
	}
	if endpoint == "postNilai" {
		if table == "" {
			table = "rapor"
		}
		q.Set("table", table)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func chunkRawMessages(items []json.RawMessage, size int) [][]json.RawMessage {
	var chunks [][]json.RawMessage
	for i := 0; i < len(items); i += size {
		end := i + size
		if end > len(items) {
			end = len(items)
		}
		chunks = append(chunks, items[i:end])
	}
	return chunks
}

func sendRaporChunk(ctx context.Context, targetURL, token string, idx int, batch []json.RawMessage, maxRetries int) RaporChunkResult {
	body, err := json.Marshal(batch)
	if err != nil {
		return RaporChunkResult{
			ChunkIndex: idx,
			RowCount:   len(batch),
			Attempts:   1,
			Success:    false,
			Error:      err.Error(),
		}
	}

	res := RaporChunkResult{
		ChunkIndex: idx,
		RowCount:   len(batch),
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		res.Attempts = attempt + 1

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
		if err != nil {
			res.Error = err.Error()
			return res
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/plain, */*")
		req.Header.Set("User-Agent", "Dapodik-Bridge/"+config.AppVersion)

		resp, err := raporProxyClient.Do(req)
		if err != nil {
			res.Error = err.Error()
			if attempt < maxRetries {
				select {
				case <-ctx.Done():
					return res
				case <-time.After(time.Duration(attempt+1) * 300 * time.Millisecond):
				}
				continue
			}
			return res
		}

		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		_ = resp.Body.Close()

		res.StatusCode = resp.StatusCode
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			res.Success = true
			res.Error = ""
			return res
		}

		res.Error = fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
		// Retry only on transient server errors or rate limits
		if (resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests) && attempt < maxRetries {
			select {
			case <-ctx.Done():
				return res
			case <-time.After(time.Duration(attempt+1) * 300 * time.Millisecond):
			}
			continue
		}
		return res
	}

	return res
}
