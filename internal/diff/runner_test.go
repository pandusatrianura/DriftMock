package diff_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pandusatrianura/driftmock/internal/diff"
	"github.com/pandusatrianura/driftmock/internal/model"
	"github.com/pandusatrianura/driftmock/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunner_Run(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":   1,
			"name": "Jane",
		})
	}))
	defer server.Close()

	tempDir := t.TempDir()
	store, err := storage.NewFileStore(tempDir)
	require.NoError(t, err)

	stub := &model.Stub{
		ID: "GET_user",
		Request: model.RequestPattern{
			Method: "GET",
			Path:   "/api/v1/user",
		},
		Response: model.ResponsePattern{
			StatusCode: 200,
			Body: map[string]any{
				"id":   1,
				"name": "Jane",
			},
		},
	}
	_, err = store.Save(stub)
	require.NoError(t, err)

	runner := diff.NewRunner(store, diff.RunnerOptions{
		TargetBaseURL: server.URL,
		Timeout:       2 * time.Second,
		DiffOptions:   diff.DefaultDiffOptions(),
	})

	reports, err := runner.Run(context.Background())
	require.NoError(t, err)
	require.Len(t, reports, 1)

	assert.False(t, reports[0].HasBreaking())
	assert.Equal(t, "GET_user", reports[0].StubID)

	// Test CompareResponse convenience method
	directReport, err := runner.CompareResponse(stub, 200, []byte(`{"id": 1, "name": "Jane"}`))
	require.NoError(t, err)
	assert.False(t, directReport.HasBreaking())
}

func TestRunner_TargetUnreachable(t *testing.T) {
	tempDir := t.TempDir()
	store, _ := storage.NewFileStore(tempDir)

	stub := &model.Stub{
		ID: "GET_dead",
		Request: model.RequestPattern{
			Method: "GET",
			Path:   "/dead",
		},
	}
	_, _ = store.Save(stub)

	runner := diff.NewRunner(store, diff.RunnerOptions{
		TargetBaseURL: "http://127.0.0.1:59998",
		Timeout:       500 * time.Millisecond,
	})

	reports, err := runner.Run(context.Background())
	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.True(t, reports[0].HasBreaking())
	assert.Equal(t, "network", reports[0].Items[0].Field)
}

func TestRunner_Concurrency(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	}))
	defer server.Close()

	tempDir := t.TempDir()
	store, err := storage.NewFileStore(tempDir)
	require.NoError(t, err)

	for i := 1; i <= 10; i++ {
		stub := &model.Stub{
			ID: fmt.Sprintf("GET_item_%d", i),
			Request: model.RequestPattern{
				Method: "GET",
				Path:   fmt.Sprintf("/item/%d", i),
			},
			Response: model.ResponsePattern{
				StatusCode: 200,
				Body:       map[string]any{"status": "ok"},
			},
		}
		_, err = store.Save(stub)
		require.NoError(t, err)
	}

	runner := diff.NewRunner(store, diff.RunnerOptions{
		TargetBaseURL: server.URL,
		Timeout:       2 * time.Second,
		Concurrency:   4,
	})

	reports, err := runner.Run(context.Background())
	require.NoError(t, err)
	assert.Len(t, reports, 10)
}

func TestRunner_InsecureTLS(t *testing.T) {
	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"secure": true})
	}))
	defer tlsServer.Close()

	tempDir := t.TempDir()
	store, err := storage.NewFileStore(tempDir)
	require.NoError(t, err)

	stub := &model.Stub{
		ID: "GET_secure",
		Request: model.RequestPattern{
			Method: "GET",
			Path:   "/secure",
		},
		Response: model.ResponsePattern{
			StatusCode: 200,
			Body:       map[string]any{"secure": true},
		},
	}
	_, err = store.Save(stub)
	require.NoError(t, err)

	// 1. With InsecureSkipVerify: true -> should succeed against self-signed TLS
	runnerInsecure := diff.NewRunner(store, diff.RunnerOptions{
		TargetBaseURL:      tlsServer.URL,
		Timeout:            2 * time.Second,
		InsecureSkipVerify: true,
	})
	reports, err := runnerInsecure.Run(context.Background())
	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.False(t, reports[0].HasBreaking())

	// 2. Default (without InsecureSkipVerify: false) -> fails TLS cert verification
	runnerSecure := diff.NewRunner(store, diff.RunnerOptions{
		TargetBaseURL:      tlsServer.URL,
		Timeout:            2 * time.Second,
		InsecureSkipVerify: false,
	})
	reportsSecure, err := runnerSecure.Run(context.Background())
	require.NoError(t, err)
	require.Len(t, reportsSecure, 1)
	assert.True(t, reportsSecure[0].HasBreaking())
	assert.Equal(t, "network", reportsSecure[0].Items[0].Field)
}

func TestRunner_Concurrency_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status": "ok"}`))
	}))
	defer server.Close()

	tempDir := t.TempDir()
	store, err := storage.NewFileStore(tempDir)
	require.NoError(t, err)

	for i := 1; i <= 20; i++ {
		stub := &model.Stub{
			ID: fmt.Sprintf("GET_cancel_%d", i),
			Request: model.RequestPattern{
				Method: "GET",
				Path:   fmt.Sprintf("/item/%d", i),
			},
			Response: model.ResponsePattern{
				StatusCode: 200,
				Body:       map[string]any{"status": "ok"},
			},
		}
		_, err = store.Save(stub)
		require.NoError(t, err)
	}

	runner := diff.NewRunner(store, diff.RunnerOptions{
		TargetBaseURL: server.URL,
		Timeout:       2 * time.Second,
		Concurrency:   4,
	})

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(15*time.Millisecond, cancel)

	_, err = runner.Run(ctx)
	assert.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestRunner_WithRequestBody(t *testing.T) {
	var receivedBody string
	var receivedContentType string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/api/orders", r.URL.Path)
		receivedContentType = r.Header.Get("Content-Type")

		b, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		receivedBody = string(b)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"order_id": "ORD-101", "status": "created"})
	}))
	defer server.Close()

	tempDir := t.TempDir()
	store, err := storage.NewFileStore(tempDir)
	require.NoError(t, err)

	stub := &model.Stub{
		ID: "POST_api_orders",
		Request: model.RequestPattern{
			Method: "POST",
			Path:   "/api/orders",
			Body: map[string]any{
				"item":  "Book",
				"price": 25,
			},
		},
		Response: model.ResponsePattern{
			StatusCode: 201,
			Body: map[string]any{
				"order_id": "ORD-101",
				"status":   "created",
			},
		},
	}
	_, err = store.Save(stub)
	require.NoError(t, err)

	runner := diff.NewRunner(store, diff.RunnerOptions{
		TargetBaseURL: server.URL,
		Timeout:       2 * time.Second,
	})

	reports, err := runner.Run(context.Background())
	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.False(t, reports[0].HasBreaking())

	assert.Equal(t, "application/json", receivedContentType)
	assert.Contains(t, receivedBody, "Book")
	assert.Contains(t, receivedBody, "25")
}


