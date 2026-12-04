package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestNewRouter_Root checks the root route keeps its original response.
// TestNewRouter_Root 校验根路由保持原有响应。
func TestNewRouter_Root(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	NewRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Body.String(), "openleaf\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
	if got, want := rec.Header().Get("Content-Type"), "text/plain; charset=utf-8"; got != want {
		t.Fatalf("content-type = %q, want %q", got, want)
	}
}
