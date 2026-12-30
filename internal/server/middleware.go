package server

import (
	"crypto/subtle"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ardianryan/dapodik-bridge/internal/config"
)

// ResponseWriterWrapper intercepts status code for access logging
type ResponseWriterWrapper struct {
	http.ResponseWriter
	StatusCode int
}

func (rw *ResponseWriterWrapper) WriteHeader(code int) {
	rw.StatusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// LoggingAndMetricsMiddleware logs incoming HTTP requests with reverse proxy IP detection
func LoggingAndMetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		remoteAddr := r.RemoteAddr
		forwardedFor := r.Header.Get("X-Forwarded-For")
		if forwardedFor == "" {
			forwardedFor = r.Header.Get("X-Real-IP")
		}
		if idx := strings.Index(forwardedFor, ","); idx != -1 {
			forwardedFor = strings.TrimSpace(forwardedFor[:idx])
		}

		wrapper := &ResponseWriterWrapper{
			ResponseWriter: w,
			StatusCode:     http.StatusOK,
		}

		next.ServeHTTP(wrapper, r)

		duration := time.Since(start)
		if forwardedFor != "" {
			log.Printf("[HTTP] %s %s %d %s (remote: %s, forwarded: %s)",
				r.Method, r.URL.Path, wrapper.StatusCode, duration, remoteAddr, forwardedFor)
		} else {
			log.Printf("[HTTP] %s %s %d %s (remote: %s)",
				r.Method, r.URL.Path, wrapper.StatusCode, duration, remoteAddr)
		}
	})
}

// isAllowedOrigin validates whether the requesting origin is localhost/loopback or explicitly allowed
func isAllowedOrigin(origin string, customOrigins string) bool {
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	hostname := u.Hostname()
	if hostname == "localhost" || hostname == "127.0.0.1" || hostname == "::1" {
		return true
	}
	if customOrigins != "" {
		for _, o := range strings.Split(customOrigins, ",") {
			if strings.TrimSpace(o) == origin {
				return true
			}
		}
	}
	return false
}

// CORSMiddleware restricts cross-origin access to localhost and explicitly configured origins
func CORSMiddleware(cfg *config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := false

		if origin != "" {
			allowedList := ""
			if cfg != nil {
				allowedList = cfg.CORSAllowedOrigins
			}
			if isAllowedOrigin(origin, allowedList) {
				allowed = true
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, X-Requested-With")
				w.Header().Set("Vary", "Origin")
			}
		}

		if r.Method == http.MethodOptions {
			if !allowed && origin != "" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// isBrowserDashboardRequest reports whether a request to "/" will render the HTML dashboard.
func isBrowserDashboardRequest(r *http.Request) bool {
	return r.Header.Get("Accept") != "" &&
		(r.Header.Get("Sec-Fetch-Dest") == "document" || strings.Contains(r.Header.Get("Accept"), "text/html"))
}

// AuthMiddleware validates Bearer API key if configured
func AuthMiddleware(cfg *config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Health check is always public so reverse proxy / load balancer health probes work.
		// Root JSON metadata is public, but HTML dashboard on "/" requires authentication.
		if r.URL.Path == "/api/v1/health" || (r.URL.Path == "/" && !isBrowserDashboardRequest(r)) {
			next.ServeHTTP(w, r)
			return
		}

		// If no API key is set, authentication is disabled
		if cfg.APIKey == "" {
			next.ServeHTTP(w, r)
			return
		}

		// Accept API key only via Authorization: Bearer header (avoid leaking secrets in URL query logs)
		authHeader := r.Header.Get("Authorization")
		token := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}

		if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(cfg.APIKey)) != 1 {
			writeJSONError(w, http.StatusUnauthorized, "Unauthorized: missing or invalid API key", 0)
			return
		}

		next.ServeHTTP(w, r)
	})
}
