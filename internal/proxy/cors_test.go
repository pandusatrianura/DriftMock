package proxy_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pandusatrianura/driftmock/internal/proxy"
	"github.com/stretchr/testify/assert"
)

func TestHandleCORS_W3CCompliance(t *testing.T) {
	// Case 1: No Origin header (same-origin or non-browser) -> Allow-Origin: *, NO Allow-Credentials
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	handled := proxy.HandleCORS(rec, req)

	assert.False(t, handled)
	assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Credentials"), "Must not set credentials when origin is wildcard")

	// Case 2: Specific Origin header -> Echoes origin, sets Allow-Credentials: true
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/data", nil)
	req.Header.Set("Origin", "https://app.example.com")
	handled = proxy.HandleCORS(rec, req)

	assert.False(t, handled)
	assert.Equal(t, "https://app.example.com", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", rec.Header().Get("Access-Control-Allow-Credentials"))

	// Case 3: OPTIONS Preflight request -> Returns 204 No Content and handled = true
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodOptions, "/api/data", nil)
	req.Header.Set("Origin", "https://app.example.com")
	handled = proxy.HandleCORS(rec, req)

	assert.True(t, handled)
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Equal(t, "https://app.example.com", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", rec.Header().Get("Access-Control-Allow-Credentials"))
}
