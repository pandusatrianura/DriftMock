# DriftMock Perfection Task Checklist (v1.1.0)

## Phase 1: Engine Pencocokan (Body Matching & CORS)
- [ ] Task 1.1: Implement Body Hashing & Exact Key Generation
  - Acceptance: `BuildExactKey` includes deterministic body hash when body is present (`METHOD:PATH?QUERY#HASH`).
  - Verify: `go test -v ./internal/matcher -run TestBuildExactKey`
  - Files: `internal/matcher/keys.go`, `internal/matcher/keys_test.go`

- [ ] Task 1.2: Upgrade Matcher with 4-Tier Matching Hierarchy
  - Acceptance: Matcher matches Tier 1a (with body hash), falls back to Tier 1b (without body hash) if body is empty or legacy stub.
  - Verify: `go test -v ./internal/matcher -run TestMatcher_BodyMatching`
  - Files: `internal/matcher/matcher.go`, `internal/matcher/matcher_test.go`

- [ ] Task 1.3: Update Proxy Recorder to Store Request Body Hash
  - Acceptance: Recorder computes body hash on incoming POST/PUT/PATCH and persists it in stub request metadata.
  - Verify: `go test -v ./internal/proxy -run TestRecorder`
  - Files: `internal/proxy/recorder.go`, `internal/proxy/recorder_test.go`

- [ ] Task 1.4: Fix CORS Header W3C Credentials Compliance
  - Acceptance: `Access-Control-Allow-Credentials: true` is only set when Origin header is present and non-wildcard.
  - Verify: `go test -v ./internal/proxy -run TestHandleCORS`
  - Files: `internal/proxy/cors.go`, `internal/proxy/cors_test.go`

## Phase 2: Performa & Jaringan (Worker Pool & Insecure TLS)
- [ ] Task 2.1: Implement Concurrent Worker Pool in Diff Runner
  - Acceptance: `diff.Runner` runs stub checks concurrently bounded by `Concurrency` option; reports are sorted deterministically.
  - Verify: `go test -v -race ./internal/diff -run TestRunner_Concurrency`
  - Files: `internal/diff/runner.go`, `internal/diff/runner_test.go`

- [ ] Task 2.2: Add `--insecure` (`-k`) TLS Support to Recorder and Runner
  - Acceptance: Insecure TLS client transport successfully bypasses self-signed certificate validation when enabled.
  - Verify: `go test -v ./internal/diff ./internal/proxy -run TestInsecureTLS`
  - Files: `internal/diff/runner.go`, `internal/proxy/recorder.go`

- [ ] Task 2.3: Wire CLI Flags & Environment Variables
  - Acceptance: `--concurrency` / `-c` and `--insecure` / `-k` flags and `DRIFTMOCK_CONCURRENCY` / `DRIFTMOCK_INSECURE` env vars work across `check` and `record`.
  - Verify: `go test -v ./internal/cli -run TestEnv`
  - Files: `internal/cli/check.go`, `internal/cli/record.go`, `internal/cli/env.go`, `internal/cli/env_test.go`

## Phase 3: Developer Experience (Hot-Reload & Markdown Export)
- [ ] Task 3.1: Add `POST /__driftmock/reload` Management Endpoint
  - Acceptance: Replayer handles `POST /__driftmock/reload`, re-reads stubs from storage, updates matcher, and returns JSON count.
  - Verify: `go test -v ./internal/proxy -run TestReplayer_ReloadEndpoint`
  - Files: `internal/proxy/replayer.go`, `internal/proxy/replayer_test.go`

- [ ] Task 3.2: Implement GFM Markdown Summary Report Exporter
  - Acceptance: Generates GitHub-flavored markdown report table with summary metrics and collapsible diffs.
  - Verify: `go test -v ./internal/diff -run TestMarkdownReport`
  - Files: `internal/diff/report_markdown.go`, `internal/diff/report_markdown_test.go`

- [ ] Task 3.3: Wire `--report-file` Flag to `driftmock check`
  - Acceptance: Running `driftmock check --report-file report.md` writes the GFM report to the specified file.
  - Verify: `go test -v ./internal/cli -run TestCheckReportFile`
  - Files: `internal/cli/check.go`, `internal/cli/env.go`, `internal/cli/env_test.go`

## Phase 4: DevOps & Cloud Distribution
- [ ] Task 4.1: Create Kubernetes Deployment Manifests
  - Acceptance: Manifests in `deploy/k8s/` (`deployment.yaml`, `service.yaml`, `configmap.yaml`, `pvc.yaml`) pass schema validation.
  - Verify: File verification & linting.
  - Files: `deploy/k8s/deployment.yaml`, `deploy/k8s/service.yaml`, `deploy/k8s/configmap.yaml`, `deploy/k8s/pvc.yaml`

- [ ] Task 4.2: Create Multi-Platform GitHub Release Workflow
  - Acceptance: `.github/workflows/release.yml` triggers on tag push and builds Linux, macOS, and Windows multi-architecture binaries.
  - Verify: Workflow syntax verification.
  - Files: `.github/workflows/release.yml`

- [ ] Task 4.3: Update README.md & Documentation
  - Acceptance: `README.md` documents new flags, hot-reload API, and K8s manifests.
  - Verify: Documentation links and examples verified.
  - Files: `README.md`

## Phase 5: Verification & Delivery
- [ ] Task 5.1: Run Full Test Suite with Race Detector
  - Acceptance: `go test -v -race ./...` and `go vet ./...` pass with 100% success.
  - Verify: `go test -v -race ./... && go vet ./...`
  - Files: All

- [ ] Task 5.2: Git Commit & Push to Remote
  - Acceptance: Changes committed with conventional commit and pushed to `main`.
  - Verify: `git status` clean and remote up to date.
