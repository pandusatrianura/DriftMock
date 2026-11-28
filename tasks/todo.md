# Tasks: DriftMock Enterprise Perfection (v1.1.0)

## Phase 1: Engine & Protocol Foundations

- [x] **Task 1: W3C CORS Header Compliance in Proxy**
  - **Description:** Update `internal/proxy/cors.go` so `Access-Control-Allow-Credentials: true` is only set when `Origin` is present and non-wildcard, adhering to W3C Fetch specification.
  - **Acceptance:**
    - [x] When request has `Origin: https://app.example.com`, response sets `Access-Control-Allow-Origin: https://app.example.com` and `Access-Control-Allow-Credentials: true`.
    - [x] When request has no `Origin` header, response sets `Access-Control-Allow-Origin: *` and does NOT set `Access-Control-Allow-Credentials`.
  - **Verification:** `go test -v ./internal/proxy -run TestHandleCORS`
  - **Files:** `internal/proxy/cors.go`, `internal/proxy/cors_test.go`
  - **Scope:** S (2 files)

- [x] **Task 2: Body-Aware Request Matching in Matcher**
  - **Description:** Add body hashing and exact key calculation to `internal/matcher/` so `POST`/`PUT`/`PATCH` requests with distinct payloads match distinct stubs.
  - **Acceptance:**
    - [x] `BuildExactKeyWithBody(method, path, query, body)` computes deterministic key with body hash.
    - [x] `Match()` checks Tier 1a (with body hash), falling back to Tier 1b (without body hash).
    - [x] Existing stubs without body hash continue to match via Tier 1b.
  - **Verification:** `go test -v ./internal/matcher/... -run TestMatcher_BodyAware`
  - **Files:** `internal/matcher/matcher.go`, `internal/matcher/matcher_test.go`
  - **Scope:** S (2 files)

- [x] **Task 3: Wire Body Hash in Recorder Proxy & Stub Model**
  - **Description:** Update `internal/proxy/recorder.go` and `internal/model/stub.go` so request bodies are hashed and passed to the Matcher and stored in Stub metadata if present.
  - **Acceptance:**
    - [x] Recorded stubs store `Request.Body` or body hash.
    - [x] Proxy checks for duplicate recordings using body hash.
  - **Verification:** `go test -v ./internal/proxy/... -run TestRecorderProxy`
  - **Files:** `internal/model/stub.go`, `internal/proxy/recorder.go`, `internal/proxy/recorder_test.go`
  - **Scope:** S (3 files)

---

## Checkpoint 1: Foundations
- [x] Run `go test -v ./internal/matcher/... ./internal/proxy/...`
- [x] Confirm all tests pass without errors.

---

## Phase 2: Enterprise Network & Performance

- [x] **Task 4: Self-Signed TLS Support (`--insecure` / `-k`)**
  - **Description:** Add `--insecure` (`-k`) CLI flag and `DRIFTMOCK_INSECURE` env var support to `record` and `check`, configuring `http.Transport` with `InsecureSkipVerify: true`.
  - **Acceptance:**
    - [x] `driftmock check --insecure` connects to self-signed HTTPS test server without certificate errors.
    - [x] `driftmock record --insecure` forwards to self-signed HTTPS upstream without errors.
    - [x] Default remains secure (`InsecureSkipVerify: false`).
  - **Verification:** `go test -v ./internal/cli/... -run TestInsecureTLS`
  - **Files:** `internal/cli/record.go`, `internal/cli/check.go`, `internal/cli/env.go`, `internal/proxy/recorder.go`, `internal/diff/runner.go`
  - **Scope:** M (5 files)

- [x] **Task 5: Concurrent Worker Pool in Check Runner**
  - **Description:** Implement a bounded worker pool in `internal/diff/runner.go` with configurable concurrency (`--concurrency` / `-c`, default 5, env `DRIFTMOCK_CONCURRENCY`).
  - **Acceptance:**
    - [x] Runner spawns bounded worker goroutines over a channel of stubs.
    - [x] Results are gathered thread-safely and sorted by Stub ID.
    - [x] Context cancellation stops worker pool cleanly.
  - **Verification:** `go test -v -race ./internal/diff/... -run TestRunner_Concurrency`
  - **Files:** `internal/diff/runner.go`, `internal/diff/runner_test.go`, `internal/cli/check.go`, `internal/cli/env.go`
  - **Scope:** M (4 files)

---

## Checkpoint 2: Network & Performance
- [x] Run `go test -v -race ./internal/diff/... ./internal/cli/...`
- [x] Confirm clean execution with zero race conditions.

---

## Phase 3: Developer Experience & CI/CD Integration

- [x] **Task 6: Live Stub Hot-Reload Endpoint (`POST /__driftmock/reload`)**
  - **Description:** Add management endpoint in `internal/proxy/replayer.go` that triggers `rp.Reload()` and returns `200 OK` with JSON status and updated stub count.
  - **Acceptance:**
    - [x] `POST /__driftmock/reload` reloads all stubs from disk.
    - [x] Returns `{"status":"reloaded","stubs_count":N}` with header `X-DriftMock-Action: reload`.
    - [x] Newly added stub files immediately match without restarting the server.
  - **Verification:** `go test -v ./internal/proxy -run TestReplayer_HotReload`
  - **Files:** `internal/proxy/replayer.go`, `internal/proxy/replayer_test.go`
  - **Scope:** S (2 files)

- [x] **Task 7: CI Summary Markdown Report Export (`--report-file`)**
  - **Description:** Add `--report-file` flag and `DRIFTMOCK_REPORT_FILE` env var to `driftmock check`, generating a GitHub Flavored Markdown (GFM) summary report.
  - **Acceptance:**
    - [x] Generates markdown table with Status, Method, Path, Stub ID, and Error/Diff summary.
    - [x] Includes status header and metric badges (`PASSED` or `FAILED`).
    - [x] File is written atomically to specified path.
  - **Verification:** `go test -v ./internal/diff -run TestRenderMarkdownReport`
  - **Files:** `internal/diff/report_markdown.go`, `internal/diff/report_markdown_test.go`, `internal/cli/check.go`, `internal/cli/env.go`
  - **Scope:** M (4 files)

---

## Checkpoint 3: DX & Reporter
- [x] Run `go test -v ./internal/proxy/... ./internal/diff/... ./internal/cli/...`
- [x] Confirm hot-reload and report generation work end-to-end.

---

## Phase 4: DevOps & Cloud Orchestration

- [x] **Task 8: Kubernetes Production Manifests & GitHub Actions Release Workflow**
  - **Description:** Create Kubernetes manifests in `deploy/k8s/` and a GitHub Actions workflow in `.github/workflows/release.yml` for multi-architecture releases.
  - **Acceptance:**
    - [x] `deploy/k8s/deployment.yaml`, `service.yaml`, `configmap.yaml`, `pvc.yaml` created with non-root security context and `/healthz` probe.
    - [x] `.github/workflows/release.yml` triggers on tag push `v*` and builds Linux/macOS/Windows binaries for `amd64` and `arm64`.
    - [x] Update `README.md` with new flags (`--concurrency`, `--insecure`, `--report-file`, `POST /__driftmock/reload`).
  - **Verification:** `go test -v -cover ./...` and `go vet ./...`
  - **Files:** `deploy/k8s/*.yaml`, `.github/workflows/release.yml`, `README.md`
  - **Scope:** M (6 files)

---

## Final Checkpoint
- [x] `go test -v -race -cover ./...` (100% pass across all packages).
- [x] `go vet ./...` (clean output).
- [x] Commit and push to GitHub.
