package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthz(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(nil, logger)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected Content-Type %q, got %q", "application/json", ct)
	}

	var got map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if len(got) != 1 || got["status"] != "ok" {
		t.Fatalf("expected {\"status\":\"ok\"}, got %#v", got)
	}
}

func TestNewServerTimeouts(t *testing.T) {
	srv := NewServer(":8080", NewHandler(nil, nil))

	if srv.Addr != ":8080" {
		t.Fatalf("expected Addr :8080, got %q", srv.Addr)
	}
	if srv.ReadHeaderTimeout <= 0 {
		t.Fatalf("expected positive ReadHeaderTimeout, got %v", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout <= 0 {
		t.Fatalf("expected positive ReadTimeout, got %v", srv.ReadTimeout)
	}
	if srv.WriteTimeout <= 0 {
		t.Fatalf("expected positive WriteTimeout, got %v", srv.WriteTimeout)
	}
	if srv.IdleTimeout <= 0 {
		t.Fatalf("expected positive IdleTimeout, got %v", srv.IdleTimeout)
	}
}
