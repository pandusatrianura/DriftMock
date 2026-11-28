package diff

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/pandusatrianura/driftmock/internal/model"
	"github.com/pandusatrianura/driftmock/internal/storage"
)

// RunnerOptions configures execution of the contract drift check suite.
type RunnerOptions struct {
	TargetBaseURL      string
	Timeout            time.Duration
	Concurrency        int
	InsecureSkipVerify bool
	HTTPClient         *http.Client
	DiffOptions        DiffOptions
}

// Runner iterates over stored stubs, queries the live target, and collects semantic diff reports.
type Runner struct {
	store   storage.Store
	differ  *Differ
	options RunnerOptions
	client  *http.Client
}

// NewRunner creates an initialized Runner instance.
func NewRunner(store storage.Store, opts RunnerOptions) *Runner {
	if opts.Timeout <= 0 {
		opts.Timeout = 10 * time.Second
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = 5
	}

	client := opts.HTTPClient
	if client == nil {
		transport := &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: opts.InsecureSkipVerify,
			},
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
		}
		client = &http.Client{
			Timeout:   opts.Timeout,
			Transport: transport,
		}
	}

	return &Runner{
		store:   store,
		differ:  NewDiffer(opts.DiffOptions),
		options: opts,
		client:  client,
	}
}

// Run executes the contract drift check against all stubs in storage using a concurrent worker pool.
func (r *Runner) Run(ctx context.Context) ([]*model.DiffReport, error) {
	stubs, err := r.store.List()
	if err != nil {
		return nil, fmt.Errorf("failed to list stubs: %w", err)
	}

	if len(stubs) == 0 {
		return []*model.DiffReport{}, nil
	}

	concurrency := r.options.Concurrency
	if concurrency <= 0 {
		concurrency = 5
	}
	if concurrency > len(stubs) {
		concurrency = len(stubs)
	}

	type job struct {
		index int
		stub  *model.Stub
	}

	jobs := make(chan job, len(stubs))
	reports := make([]*model.DiffReport, len(stubs))

	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				select {
				case <-ctx.Done():
					mu.Lock()
					if firstErr == nil {
						firstErr = ctx.Err()
					}
					mu.Unlock()
					return
				default:
				}

				report, err := r.checkSingleStub(ctx, j.stub)
				if err != nil {
					// Record network/transport errors as breaking diff items
					report = &model.DiffReport{
						Method: j.stub.Request.Method,
						Path:   j.stub.Request.Path,
						StubID: j.stub.ID,
						Items: []model.DiffItem{
							NewBreakingDiff(
								"network",
								fmt.Sprintf("target request failed: %v", err),
								"reachable",
								"unreachable",
							),
						},
					}
				}

				mu.Lock()
				reports[j.index] = report
				mu.Unlock()
			}
		}()
	}

	for i, stub := range stubs {
		jobs <- job{index: i, stub: stub}
	}
	close(jobs)

	wg.Wait()

	if firstErr != nil {
		var validReports []*model.DiffReport
		for _, rep := range reports {
			if rep != nil {
				validReports = append(validReports, rep)
			}
		}
		return validReports, firstErr
	}

	return reports, nil
}

func (r *Runner) checkSingleStub(ctx context.Context, stub *model.Stub) (*model.DiffReport, error) {
	baseURL := strings.TrimRight(r.options.TargetBaseURL, "/")
	reqPath := strings.TrimLeft(stub.Request.Path, "/")
	fullURL := fmt.Sprintf("%s/%s", baseURL, reqPath)

	// Append query parameters if present
	if len(stub.Request.Query) > 0 {
		q := url.Values(stub.Request.Query)
		fullURL = fmt.Sprintf("%s?%s", fullURL, q.Encode())
	}

	var bodyReader io.Reader
	if stub.Request.Body != nil {
		switch b := stub.Request.Body.(type) {
		case string:
			bodyReader = strings.NewReader(b)
		case []byte:
			bodyReader = bytes.NewReader(b)
		default:
			data, err := json.Marshal(b)
			if err == nil {
				bodyReader = bytes.NewReader(data)
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, stub.Request.Method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to build HTTP request for %s %s: %w", stub.Request.Method, fullURL, err)
	}

	// Copy non-redacted request headers
	for k, vv := range stub.Request.Headers {
		for _, v := range vv {
			if v != "[REDACTED]" {
				req.Header.Add(k, v)
			}
		}
	}

	if bodyReader != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read live response body: %w", err)
	}

	// Decompress gzip if live server responds with gzip
	decompressed := decompressIfNeeded(resp.Header.Get("Content-Encoding"), bodyBytes)

	return r.differ.CompareStub(stub, resp.StatusCode, decompressed)
}

func decompressIfNeeded(encoding string, data []byte) []byte {
	if strings.EqualFold(strings.TrimSpace(encoding), "gzip") && len(data) > 0 {
		reader, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return data
		}
		defer reader.Close()
		decompressed, err := io.ReadAll(reader)
		if err != nil {
			return data
		}
		return decompressed
	}
	return data
}

// CompareResponse is a convenience method to compare a stub directly with in-memory response data.
func (r *Runner) CompareResponse(stub *model.Stub, statusCode int, body []byte) (*model.DiffReport, error) {
	return r.differ.CompareStub(stub, statusCode, body)
}
