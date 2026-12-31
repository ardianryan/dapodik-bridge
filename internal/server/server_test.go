package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ardianryan/dapodik-bridge/internal/config"
	"github.com/ardianryan/dapodik-bridge/internal/database"
	"github.com/ardianryan/dapodik-bridge/internal/models"
)

func TestRootEndpoint(t *testing.T) {
	cfg := &config.Config{
		Port: 4712,
		Host: "0.0.0.0",
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	srv.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp models.Response
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !resp.Success {
		t.Errorf("expected success true, got false")
	}
}

func TestDashboardEndpoint(t *testing.T) {
	cfg := &config.Config{
		Port: 4712,
		Host: "0.0.0.0",
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	// Test /dashboard directly
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if rr.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("expected text/html content type, got %s", rr.Header().Get("Content-Type"))
	}

	// Test / with Accept: text/html (browser request)
	reqBrowser := httptest.NewRequest(http.MethodGet, "/", nil)
	reqBrowser.Header.Set("Accept", "text/html,application/xhtml+xml")
	rrBrowser := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrBrowser, reqBrowser)

	if rrBrowser.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rrBrowser.Code)
	}
	if rrBrowser.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("expected text/html content type, got %s", rrBrowser.Header().Get("Content-Type"))
	}
}

func TestHealthEndpoint(t *testing.T) {
	cfg := &config.Config{
		Port:   4712,
		DBHost: "127.0.0.1",
		DBPort: 5432,
		DBName: "dapodik_dasmen",
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rr := httptest.NewRecorder()

	srv.Routes().ServeHTTP(rr, req)

	// Since local postgres might not be active during unit tests, expect either 200 (if active) or 503 (degraded)
	if rr.Code != http.StatusOK && rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status 200 or 503, got %d", rr.Code)
	}

	var resp models.Response
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
}

func TestAuthMiddleware(t *testing.T) {
	cfg := &config.Config{
		Port:   4712,
		APIKey: "my-secret-token",
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	// 1. Without Token -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/kesejahteraan", nil)
	rrUnauth := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrUnauth, reqUnauth)

	if rrUnauth.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401 Unauthorized, got %d", rrUnauth.Code)
	}

	// 2. With Wrong Token -> 401
	reqWrong := httptest.NewRequest(http.MethodGet, "/api/v1/kesejahteraan", nil)
	reqWrong.Header.Set("Authorization", "Bearer wrong-key")
	rrWrong := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrWrong, reqWrong)

	if rrWrong.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401 Unauthorized, got %d", rrWrong.Code)
	}

	// 3. Health check should bypass auth -> not 401
	reqHealth := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rrHealth := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrHealth, reqHealth)

	if rrHealth.Code == http.StatusUnauthorized {
		t.Errorf("health endpoint should not require auth, got %d", rrHealth.Code)
	}

	// 4. Query param api_key must not authenticate
	reqQuery := httptest.NewRequest(http.MethodGet, "/api/v1/kesejahteraan?api_key=my-secret-token", nil)
	rrQuery := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrQuery, reqQuery)

	if rrQuery.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401 for query param api_key, got %d", rrQuery.Code)
	}

	// 5. HTML dashboard on "/" must require auth when APIKey is configured
	reqDashRoot := httptest.NewRequest(http.MethodGet, "/", nil)
	reqDashRoot.Header.Set("Accept", "text/html,application/xhtml+xml")
	rrDashRoot := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrDashRoot, reqDashRoot)

	if rrDashRoot.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401 for unauthenticated HTML dashboard on /, got %d", rrDashRoot.Code)
	}

	// 6. JSON metadata on "/" stays public
	reqRootJSON := httptest.NewRequest(http.MethodGet, "/", nil)
	rrRootJSON := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrRootJSON, reqRootJSON)

	if rrRootJSON.Code != http.StatusOK {
		t.Errorf("expected status 200 for JSON root metadata, got %d", rrRootJSON.Code)
	}
}

func TestDashboardEscapesConfigFields(t *testing.T) {
	cfg := &config.Config{
		Port:   4712,
		DBHost: `<script>alert(1)</script>`,
		DBName: `dapodik"<b>x</b>`,
		DBPort: 5432,
	}
	htmlOut := dashboardHTML(cfg, "1.1.0")
	if strings.Contains(htmlOut, `<script>alert(1)</script>`) {
		t.Errorf("expected DBHost to be HTML-escaped in dashboard output")
	}
	if strings.Contains(htmlOut, `<b>x</b>`) {
		t.Errorf("expected DBName to be HTML-escaped in dashboard output")
	}
}

func TestCORSOptions(t *testing.T) {
	cfg := &config.Config{
		Port: 4712,
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	// 1. Allowed origin (localhost)
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/kesejahteraan", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status 204 No Content for OPTIONS with localhost, got %d", rr.Code)
	}
	if rr.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Errorf("expected CORS allow origin http://localhost:3000, got %s", rr.Header().Get("Access-Control-Allow-Origin"))
	}

	// 2. Disallowed origin (unauthorized domain)
	reqEvil := httptest.NewRequest(http.MethodOptions, "/api/v1/kesejahteraan", nil)
	reqEvil.Header.Set("Origin", "https://evil-attacker.com")
	rrEvil := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrEvil, reqEvil)

	if rrEvil.Code != http.StatusForbidden {
		t.Errorf("expected status 403 Forbidden for unauthorized origin OPTIONS, got %d", rrEvil.Code)
	}
	if rrEvil.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("expected no CORS allow origin header for evil origin, got %s", rrEvil.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestSyncPushSecurity(t *testing.T) {
	// 1. Without server PUSH_TARGET_URL configured -> should return 400 Bad Request
	cfg := &config.Config{
		Port:          4712,
		PushTargetURL: "", // Not configured
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	body := strings.NewReader(`{"target_url": "https://evil.attacker.com/steal-data", "type": "welfare"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sync/push", body)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 when server PushTargetURL is empty, got %d", rr.Code)
	}
}

func TestDBConfigEndpoint(t *testing.T) {
	cfg := &config.Config{
		Port:       4712,
		Host:       "127.0.0.1",
		DBHost:     "127.0.0.1",
		DBPort:     5432,
		DBUser:     "postgres",
		DBPassword: "top-secret-password",
		DBName:     "dapodik_dasmen",
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	// 1. GET returns current DB config without leaking password
	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/config/db", nil)
	rrGet := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrGet, reqGet)

	if rrGet.Code != http.StatusOK {
		t.Fatalf("expected status 200 on GET /api/v1/config/db, got %d", rrGet.Code)
	}
	if strings.Contains(rrGet.Body.String(), "top-secret-password") {
		t.Errorf("GET /api/v1/config/db must never expose db_password")
	}

	// 2. POST rejects invalid port
	badBody := strings.NewReader(`{"db_host":"127.0.0.1","db_port":99999,"db_user":"postgres","db_name":"pendataan"}`)
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/config/db", badBody)
	reqBad.Header.Set("Content-Type", "application/json")
	rrBad := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrBad, reqBad)

	if rrBad.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for invalid port, got %d", rrBad.Code)
	}

	// 3. POST rejects control characters in host
	ctrlBody := strings.NewReader("{\"db_host\":\"127.0.0.1\\nEVIL=1\",\"db_port\":54532,\"db_user\":\"postgres\",\"db_name\":\"pendataan\"}")
	reqCtrl := httptest.NewRequest(http.MethodPost, "/api/v1/config/db", ctrlBody)
	reqCtrl.Header.Set("Content-Type", "application/json")
	rrCtrl := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrCtrl, reqCtrl)

	if rrCtrl.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for newline injection in db_host, got %d", rrCtrl.Code)
	}
}

func TestRaporPushProxy(t *testing.T) {
	var receivedCalls int
	var receivedAuth string
	var receivedTable string

	mockWS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedCalls++
		receivedAuth = r.Header.Get("Authorization")
		receivedTable = r.URL.Query().Get("table")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	defer mockWS.Close()

	cfg := &config.Config{
		Port:           4712,
		Host:           "127.0.0.1",
		APIKey:         "single-bridge-key",
		DapodikWSURL:   mockWS.URL,
		DapodikWSToken: "server-side-ws-token",
		SchoolNPSN:     "20300001",
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	// 1. Rejects request without bridge API key
	reqUnauth := httptest.NewRequest(http.MethodPost, "/api/v1/rapor/push", strings.NewReader(`{"rows":[{"nilai":90}]}`))
	rrUnauth := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrUnauth, reqUnauth)
	if rrUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without bridge API key, got %d", rrUnauth.Code)
	}

	// 2. Rejects non-rapor endpoints (identity protection allowlist)
	reqBlocked := httptest.NewRequest(http.MethodPost, "/api/v1/rapor/push", strings.NewReader(`{"endpoint":"postPesertaDidik","rows":[{"nama":"X"}]}`))
	reqBlocked.Header.Set("Authorization", "Bearer single-bridge-key")
	rrBlocked := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrBlocked, reqBlocked)
	if rrBlocked.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed endpoint, got %d", rrBlocked.Code)
	}

	// 3. Chunks 5 rows with chunk_size=2 into 3 requests using server-side WS token
	payload := `{"endpoint":"postNilai","semester_id":"20261","chunk_size":2,"concurrency":2,"rows":[{"n":1},{"n":2},{"n":3},{"n":4},{"n":5}]}`
	reqOK := httptest.NewRequest(http.MethodPost, "/api/v1/rapor/push", strings.NewReader(payload))
	reqOK.Header.Set("Authorization", "Bearer single-bridge-key")
	reqOK.Header.Set("Content-Type", "application/json")
	rrOK := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrOK, reqOK)

	if rrOK.Code != http.StatusOK {
		t.Fatalf("expected 200 on batched rapor push, got %d: %s", rrOK.Code, rrOK.Body.String())
	}
	if receivedCalls != 3 {
		t.Errorf("expected 3 chunked calls, got %d", receivedCalls)
	}
	if receivedAuth != "Bearer server-side-ws-token" {
		t.Errorf("expected server-side WS token header, got %q", receivedAuth)
	}
	if receivedTable != "rapor" {
		t.Errorf("expected table=rapor query param, got %q", receivedTable)
	}
}

func TestWSConfigEndpoint(t *testing.T) {
	mockWS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"success","rows":[]}`))
	}))
	defer mockWS.Close()

	cfg := &config.Config{
		Port:           4712,
		Host:           "127.0.0.1",
		DapodikWSURL:   mockWS.URL,
		DapodikWSToken: "super-secret-ws-token",
		SchoolNPSN:     "20300001",
	}
	db, _ := database.NewDBManager(t.Context(), cfg)
	srv := NewServer(cfg, db)

	// GET must never expose the WS token
	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/config/ws", nil)
	rrGet := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrGet, reqGet)
	if rrGet.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/v1/config/ws, got %d", rrGet.Code)
	}
	if strings.Contains(rrGet.Body.String(), "super-secret-ws-token") {
		t.Errorf("GET /api/v1/config/ws must never leak dapodik_ws_token")
	}

	// POST rejects invalid URL scheme
	badBody := strings.NewReader(`{"dapodik_ws_url":"file:///etc/passwd","school_npsn":"20300001","save_to_env":false}`)
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/config/ws", badBody)
	reqBad.Header.Set("Content-Type", "application/json")
	rrBad := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rrBad, reqBad)
	if rrBad.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid ws url scheme, got %d", rrBad.Code)
	}
}

