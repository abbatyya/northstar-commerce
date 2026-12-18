package integration

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abbatyya/northstart-commerce/internal/platform/http/health"
)


func TestLiveness(t *testing.T) {
	handler := health.NewHandler();
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()

	handler.Liveness(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d",  rec.Code, http.StatusOK)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
}