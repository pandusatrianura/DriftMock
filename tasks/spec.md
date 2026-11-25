# Spec: DriftMock Enterprise Perfection (v1.1.0)

## Objective
Elevate DriftMock from a solid production-grade CLI (v1.0.0) into an enterprise-class, high-fidelity mock and contract testing platform by addressing 4 high-value perfection areas:
1. **High-Fidelity Request Matching:** Body-aware matching for `POST`, `PUT`, `PATCH`, and GraphQL mutations + W3C CORS compliance.
2. **High-Performance & Network Flexibility:** Concurrent worker pool for `check` (5x-10x speedup in CI) + `--insecure` (`-k`) self-signed TLS support.
3. **Developer Experience & CI Automation:** Live stub hot-reload (`POST /__driftmock/reload`) + Markdown report export (`--report-file`) for `$GITHUB_STEP_SUMMARY`.
4. **DevOps & Cloud Orchestration:** Automated multi-architecture binary release workflow (GitHub Actions) + Kubernetes manifests (`deploy/k8s/`).

---

## Tech Stack
- **Language:** Go (1.24+ / 1.26.4)
- **CLI Framework:** `github.com/spf13/cobra v1.10.2`
- **Testing:** `github.com/stretchr/testify v1.12.1`, Go standard library `net/http/httptest`
- **Logging:** Native Go `log/slog`
- **Target Platforms:** Linux (`amd64`, `arm64`), macOS (`amd64`, `arm64`), Windows (`amd64`)

---

## Commands
```bash
# Build
go build -trimpath -o bin/driftmock ./cmd/driftmock

# Test all packages with race detection & coverage
go test -v -race -cover ./...

# Lint & Vet
go vet ./...

# Replay with hot-reload and CORS fix
driftmock replay --port 8080

# Check staging with concurrency and report export
driftmock check --target https://api.staging.example.com --concurrency 10 --report-file drift-summary.md --insecure
```

---

## Project Structure
```text
deploy/k8s/
  ├── deployment.yaml           # Production K8s Deployment with /healthz probe
  ├── service.yaml              # ClusterIP Service for DriftMock
  ├── configmap.yaml            # Environment variables ConfigMap
  └── pvc.yaml                  # PersistentVolumeClaim for .drift stubs
.github/workflows/
  ├── ci.yml                    # Multi-OS test & build matrix (existing)
  └── release.yml               # Multi-arch binary builder & GitHub release asset uploader
internal/
  ├── matcher/
  │     ├── matcher.go          # Body hash exact matching & tier hierarchy
  │     └── keys.go             # Body hashing & canonical key builder
  ├── proxy/
  │     ├── cors.go             # W3C-compliant CORS headers
  │     ├── recorder.go         # --insecure TLS transport & body hash persistence
  │     └── replayer.go         # POST /__driftmock/reload handler
  ├── diff/
  │     ├── runner.go           # Concurrent worker pool & --insecure client
  │     └── report_markdown.go  # Markdown table generator for CI/CD
  └── cli/
        ├── check.go            # --concurrency, --insecure, --report-file flags
        ├── record.go           # --insecure flag
        └── env.go              # DRIFTMOCK_CONCURRENCY, DRIFTMOCK_INSECURE, DRIFTMOCK_REPORT_FILE
```

---

## Code Style & Conventions
- Pure business logic decoupled from I/O (`internal/diff`, `internal/matcher`).
- I/O boundaries behind interfaces (`storage.Store`).
- Zero external heavyweight dependencies; lean Go standard library.
- Thread-safe state modifications with `sync.RWMutex`.
- Error wrapping with `fmt.Errorf("...: %w", err)`.

```go
// Example: Safe Concurrent Worker Pool Pattern
func (r *Runner) Run(ctx context.Context) ([]*model.DiffReport, error) {
    concurrency := r.options.Concurrency
    if concurrency <= 0 {
        concurrency = 5
    }
    // bounded worker channels & waitgroups
}
```

---

## Testing Strategy
1. **Unit Tests:**
   - Body-aware matching: identical POST path with distinct JSON bodies returning correct distinct stubs.
   - CORS compliance: verifying `Access-Control-Allow-Origin: *` does NOT return `Allow-Credentials: true`.
   - Worker pool: verifying concurrency limits, thread safety, and cancellation handling.
   - Markdown reporter: checking valid GFM table structure, pass/fail badges, and diff summary.
2. **Integration / E2E Tests:**
   - Hot-reload endpoint: adding a stub to disk, calling `POST /__driftmock/reload`, confirming immediate mock match.
   - Insecure TLS: testing `check` and `record` against an `httptest.NewTLSServer` with self-signed certificate.

---

## Boundaries
- **Always do:**
  - Run `go test ./...` and `go vet ./...` before committing.
  - Maintain backward compatibility with existing stubs.
  - Keep binary size under 15MB.
- **Ask first:**
  - Adding any new external third-party Go dependencies.
  - Breaking changes to the JSON stub schema.
- **Never do:**
  - Commit secrets or skip data sanitization.
  - Disable linting or test verification.

---

## Success Criteria
1. **Body Matching:** `POST /api/orders` with body `{"item":"A"}` and `{"item":"B"}` match separate stubs deterministically.
2. **CORS:** Preflight with Origin header returns valid CORS; requests without Origin do not violate credential specifications.
3. **Concurrency:** `driftmock check` with `--concurrency=10` executes 20 stubs concurrently in < 1 second on local mock server.
4. **Insecure TLS:** `driftmock check --insecure` succeeds against HTTPS servers with self-signed certs without `x509: certificate signed by unknown authority`.
5. **Hot-Reload:** `POST /__driftmock/reload` returns `200 OK` and indexes newly added stub files without restarting proxy.
6. **Report Export:** `driftmock check --report-file summary.md` outputs valid GitHub Flavored Markdown summary table.
7. **K8s & CI:** Valid Kubernetes manifests in `deploy/k8s/` and GitHub Actions release workflow in `.github/workflows/release.yml`.
