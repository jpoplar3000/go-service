package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/jpoplar3000/go-service/internal/config"
)

func newTestServer(t *testing.T, cfg config.Config) *Server {
	t.Helper()
	if cfg.Greeting == "" {
		cfg.Greeting = "Hello"
	}
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	return New(cfg, log, prometheus.NewRegistry())
}

func do(t *testing.T, h http.Handler, method, target string, header http.Header) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	for k, v := range header {
		req.Header[k] = v
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	body := map[string]any{}
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("invalid JSON body %q: %v", rec.Body.String(), err)
		}
	}
	return rec, body
}

func TestHello(t *testing.T) {
	s := newTestServer(t, config.Config{Greeting: "Howdy"})
	tests := []struct {
		target string
		status int
		want   string
	}{
		{"/api/v1/hello", http.StatusOK, "Howdy, world!"},
		{"/api/v1/hello?name=Jon", http.StatusOK, "Howdy, Jon!"},
		{"/api/v1/hello?name=" + strings.Repeat("x", 65), http.StatusBadRequest, ""},
	}
	for _, tt := range tests {
		rec, body := do(t, s, http.MethodGet, tt.target, nil)
		if rec.Code != tt.status {
			t.Errorf("%s: status = %d, want %d", tt.target, rec.Code, tt.status)
		}
		if tt.want != "" && body["message"] != tt.want {
			t.Errorf("%s: message = %v, want %q", tt.target, body["message"], tt.want)
		}
	}
}

func TestAPIToken(t *testing.T) {
	s := newTestServer(t, config.Config{APIToken: "s3cret"})
	tests := map[string]struct {
		auth   string
		status int
	}{
		"missing":   {"", http.StatusUnauthorized},
		"wrong":     {"Bearer nope", http.StatusUnauthorized},
		"no scheme": {"s3cret", http.StatusUnauthorized},
		"valid":     {"Bearer s3cret", http.StatusOK},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := http.Header{}
			if tt.auth != "" {
				h.Set("Authorization", tt.auth)
			}
			rec, _ := do(t, s, http.MethodGet, "/api/v1/hello", h)
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
	// Probes must never require the token.
	if rec, _ := do(t, s, http.MethodGet, "/healthz", nil); rec.Code != http.StatusOK {
		t.Errorf("/healthz status = %d, want 200", rec.Code)
	}
}

func TestReadiness(t *testing.T) {
	s := newTestServer(t, config.Config{})
	if rec, _ := do(t, s, http.MethodGet, "/readyz", nil); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("before ready: status = %d, want 503", rec.Code)
	}
	s.SetReady(true)
	if rec, _ := do(t, s, http.MethodGet, "/readyz", nil); rec.Code != http.StatusOK {
		t.Errorf("after ready: status = %d, want 200", rec.Code)
	}
	s.SetReady(false)
	if rec, _ := do(t, s, http.MethodGet, "/readyz", nil); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("draining: status = %d, want 503", rec.Code)
	}
}

func TestRoutes(t *testing.T) {
	s := newTestServer(t, config.Config{})
	tests := []struct {
		method, target string
		status         int
	}{
		{http.MethodGet, "/", http.StatusOK},
		{http.MethodGet, "/version", http.StatusOK},
		{http.MethodGet, "/nope", http.StatusNotFound},
		{http.MethodPost, "/api/v1/hello", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		if rec, _ := do(t, s, tt.method, tt.target, nil); rec.Code != tt.status {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.target, rec.Code, tt.status)
		}
	}
}

func TestMetrics(t *testing.T) {
	s := newTestServer(t, config.Config{})
	do(t, s, http.MethodGet, "/api/v1/hello?name=a", nil)
	do(t, s, http.MethodGet, "/api/v1/hello?name=b", nil)
	do(t, s, http.MethodGet, "/does-not-exist", nil)

	rec, _ := do(t, s, http.MethodGet, "/metrics", nil)
	out := rec.Body.String()
	for _, want := range []string{
		`http_requests_total{code="200",method="GET",route="GET /api/v1/hello"} 2`,
		`http_requests_total{code="404",method="GET",route="unmatched"} 1`,
		`http_request_duration_seconds_bucket`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("metrics output missing %q", want)
		}
	}
}
