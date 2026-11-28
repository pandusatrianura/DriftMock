package proxy_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pandusatrianura/driftmock/internal/model"
	"github.com/pandusatrianura/driftmock/internal/proxy"
	"github.com/pandusatrianura/driftmock/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplayer_ReloadEndpoint(t *testing.T) {
	tempDir := t.TempDir()
	store, err := storage.NewFileStore(tempDir)
	require.NoError(t, err)

	replayer, err := proxy.NewReplayer(store, proxy.ReplayOptions{})
	require.NoError(t, err)
	assert.Equal(t, 0, replayer.Matcher().Count())

	// 1. Initial request to /api/items -> 404
	req := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	rec := httptest.NewRecorder()
	replayer.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)

	// 2. Add a new stub file on disk
	stub := &model.Stub{
		ID: "GET_api_items",
		Request: model.RequestPattern{
			Method: "GET",
			Path:   "/api/items",
		},
		Response: model.ResponsePattern{
			StatusCode: 200,
			Body:       map[string]any{"items": []string{"item1"}},
		},
	}
	_, err = store.Save(stub)
	require.NoError(t, err)

	// 3. Call POST /__driftmock/reload
	reloadReq := httptest.NewRequest(http.MethodPost, "/__driftmock/reload", nil)
	reloadRec := httptest.NewRecorder()
	replayer.ServeHTTP(reloadRec, reloadReq)

	assert.Equal(t, http.StatusOK, reloadRec.Code)
	assert.Equal(t, "reload", reloadRec.Header().Get("X-DriftMock-Action"))
	var reloadResp map[string]any
	err = json.Unmarshal(reloadRec.Body.Bytes(), &reloadResp)
	require.NoError(t, err)
	assert.Equal(t, "reloaded", reloadResp["status"])
	assert.Equal(t, float64(1), reloadResp["stubs_count"])
	assert.Equal(t, 1, replayer.Matcher().Count())

	// Verify GET /__driftmock/reload is rejected with 405 Method Not Allowed
	getReq := httptest.NewRequest(http.MethodGet, "/__driftmock/reload", nil)
	getRec := httptest.NewRecorder()
	replayer.ServeHTTP(getRec, getReq)
	assert.Equal(t, http.StatusMethodNotAllowed, getRec.Code)

	// 4. Request to /api/items -> now matches and returns 200 OK!
	req2 := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	rec2 := httptest.NewRecorder()
	replayer.ServeHTTP(rec2, req2)
	assert.Equal(t, http.StatusOK, rec2.Code)
}
