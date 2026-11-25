# Technical Implementation Plan: DriftMock Enterprise Perfection (v1.1.0)

## 1. Component Architecture & Dependency Graph

```text
[CLI Layer: record, replay, check, env]
       │                  │                  │
       ▼                  ▼                  ▼
[RecorderProxy]    [Replayer Server]   [Diff Runner]
       │                  │                  │
       ├──────────────────┼──────────────────┤
       ▼                  ▼                  ▼
 [Sanitizer]         [Matcher]        [Semantic Differ]
       │                  │                  │
       └──────────────────┼──────────────────┘
                          ▼
                    [File Storage]
```

### Dependency Flow
1. **Core Matching (Matcher & Keys):** Foundation for body-aware routing and CORS. Must be implemented first.
2. **Network Layer (Proxy & Runner):** Builds on matcher and storage; introduces concurrency and insecure TLS transport.
3. **Control & DX Layer (Replayer Hot-Reload & Markdown Exporter):** Extends Replayer HTTP routes and Runner report output.
4. **DevOps & Infrastructure (K8s & CI Workflows):** Packaging layer that wraps the completed binary.

---

## 2. Implementation Order & Phasing

### Phase 1: Engine Pencocokan (Body-Aware Matching & W3C CORS)
- **Files:** `internal/matcher/keys.go`, `internal/matcher/matcher.go`, `internal/proxy/cors.go`, `internal/proxy/recorder.go`
- **Dependencies:** None.
- **Risk & Mitigation:**
  - *Risk:* Existing stubs without body hashes might fail to match.
  - *Mitigation:* Implement a 4-tier matching cascade:
    1. Tier 1a: Exact (Method + Path + Query + Body Hash)
    2. Tier 1b: Exact (Method + Path + Query) [fallback for GET/HEAD or legacy stubs]
    3. Tier 2: Path-only match
    4. Tier 3: Collapsed route pattern (`/users/:id`)

### Phase 2: Performa & Jaringan (Worker Pool & Insecure TLS)
- **Files:** `internal/diff/runner.go`, `internal/proxy/recorder.go`, `internal/cli/check.go`, `internal/cli/record.go`, `internal/cli/env.go`
- **Dependencies:** Phase 1 complete.
- **Risk & Mitigation:**
  - *Risk:* Concurrent requests might cause race conditions or unstable report ordering.
  - *Mitigation:* Use bounded worker channels, mutex-protected report collector, and sort reports by StubID before returning. Test with `-race`.

### Phase 3: Developer Experience (Hot-Reload & Markdown Export)
- **Files:** `internal/proxy/replayer.go`, `internal/diff/report_markdown.go`, `internal/cli/check.go`, `internal/cli/env.go`
- **Dependencies:** Phase 2 complete.
- **Risk & Mitigation:**
  - *Risk:* Hot-reload while requests are being served could cause data race on matcher.
  - *Mitigation:* Matcher index replacement is already guarded by `sync.RWMutex` in `replayer.Reload()`.

### Phase 4: DevOps & Cloud Orchestration (K8s & CI Workflows)
- **Files:** `deploy/k8s/*.yaml`, `.github/workflows/release.yml`, `README.md`
- **Dependencies:** Phases 1–3 complete.

---

## 3. Verification Checkpoints
- **Checkpoint 1:** `go test -v -race ./internal/matcher/... ./internal/proxy/...`
- **Checkpoint 2:** `go test -v -race ./internal/diff/... ./internal/cli/...`
- **Checkpoint 3:** `go test -v -race ./... && go vet ./...`
