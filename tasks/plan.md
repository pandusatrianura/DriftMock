# Implementation Plan: DriftMock Enterprise Perfection (v1.1.0)

## Overview
This implementation plan breaks down the 4 high-value perfection areas defined in [tasks/spec.md](file:///e:/github/pandusatrianura/DriftMock/tasks/spec.md) into 8 discrete, verifiable tasks across 4 vertical phases. Each task adheres to single-responsibility boundaries (<5 files touched) and includes automated tests.

---

## Architecture Decisions
1. **Body Hash Exact Matching (Tier 1a):**
   - For requests with bodies (`POST`, `PUT`, `PATCH`), compute a deterministic SHA-256 hash prefix (`sha256(canonical_body)[:16]`).
   - Register exact keys as `METHOD:PATH?QUERY#BODY_HASH`.
   - Match hierarchy: `Tier 1a: Exact (Method + Path + Query + Body Hash)` $\rightarrow$ `Tier 1b: Exact (Method + Path + Query)` fallback $\rightarrow$ `Tier 2: Path` $\rightarrow$ `Tier 3: Pattern (:id)`.
   - Guarantees 100% backward compatibility with stubs lacking a body hash.
2. **Standard W3C CORS Compliance:**
   - Eliminate illegal combination of `Access-Control-Allow-Origin: *` with `Access-Control-Allow-Credentials: true`.
   - Set credentials only when incoming `Origin` is present and non-wildcard.
3. **Bounded Concurrency in Check Runner:**
   - Use a bounded Go worker pool pattern (`chan *model.Stub`, worker goroutines, `sync.WaitGroup`, and mutex-protected result accumulator).
   - Preserves deterministic reporting order sorted by stub ID.
4. **Self-Signed TLS Transport:**
   - Add `InsecureSkipVerify: true` option to `http.Transport` inside `RecorderProxy` and `Runner` when `--insecure` (`-k`) or `DRIFTMOCK_INSECURE=true` is enabled.
5. **Zero-Downtime Hot-Reload:**
   - Wire `POST /__driftmock/reload` into `Replayer.ServeHTTP` calling `rp.Reload()`, returning JSON status and re-indexed stub count.
6. **Markdown CI Reporting:**
   - Pure markdown generation function in `internal/diff/report_markdown.go` outputting GFM tables and summary metrics, formatted for `$GITHUB_STEP_SUMMARY`.

---

## Phased Task Breakdown

### Phase 1: Engine & Protocol Foundations
- [x] **Task 1: W3C CORS Header Compliance in Proxy**
  - Fix `internal/proxy/cors.go` to adhere to W3C specification regarding credentials and origin reflection.
- [x] **Task 2: Body-Aware Request Matching in Matcher**
  - Implement body hashing and Tier 1a exact matching in `internal/matcher/`.
- [x] **Task 3: Wire Body Hash in Recorder Proxy & Storage**
  - Ensure `RecorderProxy` passes request body to matcher and stores body hash in stub metadata.

#### Checkpoint 1: Foundations Verification
- [x] Run `go test -v ./internal/matcher/... ./internal/proxy/...`
- [x] Verify distinct POST bodies match distinct stubs; verify CORS spec compliance.

---

### Phase 2: Enterprise Network & Performance
- [x] **Task 4: Self-Signed TLS Support (`--insecure` / `-k`)**
  - Add `--insecure` flag to `record` and `check`, wiring `InsecureSkipVerify` to HTTP transports.
- [x] **Task 5: Concurrent Worker Pool in Check Runner**
  - Implement bounded worker pool in `internal/diff/runner.go` with `--concurrency` flag.

#### Checkpoint 2: Network & Performance Verification
- [x] Run `go test -v -race ./internal/diff/...`
- [x] Verify `--concurrency=10` against local test mock server executes concurrently with zero data races.

---

### Phase 3: Developer Experience & CI/CD Integration
- [x] **Task 6: Live Stub Hot-Reload Endpoint (`POST /__driftmock/reload`)**
  - Add management route in `Replayer.ServeHTTP` to reload stubs from storage without restart.
- [x] **Task 7: CI Summary Markdown Report Export (`--report-file`)**
  - Implement GFM report generator in `internal/diff/` and wire `--report-file` flag to `driftmock check`.

#### Checkpoint 3: DX & Reporter Verification
- [x] Run `go test -v ./internal/cli/... ./internal/diff/...`
- [x] Verify hot-reload updates stub counts live and markdown file is generated with valid GFM tables.

---

### Phase 4: DevOps & Cloud Orchestration
- [x] **Task 8: Kubernetes Production Manifests & GitHub Actions Release Workflow**
  - Create `deploy/k8s/` (`deployment.yaml`, `service.yaml`, `configmap.yaml`, `pvc.yaml`).
  - Create `.github/workflows/release.yml` for multi-architecture binary builds (`amd64`, `arm64`).
  - Update `README.md` documentation.

#### Checkpoint 4: Final Verification
- [x] Run `go test -v -cover ./...` and `go vet ./...`
- [x] Verify all 4 areas are verified and documented.

---

## Risks and Mitigations
| Risk | Impact | Mitigation |
| :--- | :---: | :--- |
| **Race Conditions in Worker Pool** | High | Use buffered channels, waitgroups, and mutex locks; verify with `go test -race`. |
| **Backward Incompatibility with Old Stubs** | High | Implement two-tier Tier 1 matching: exact hash first, fallback to path+query. |
| **Insecure TLS in Production** | Medium | Default `--insecure` to `false`; log clear warnings when enabled. |
