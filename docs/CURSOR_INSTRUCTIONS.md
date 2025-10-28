
# CURSOR INSTRUCTIONS — Implement `itml-test` (Runner)

You are a senior Go engineer working in a monorepo with `intent-cli`, `intent-exec`, `itml-parser`, `itml-engine`, and `itml-policy`.

## Goals
- Build a deterministic **ITML test runner** that discovers and executes `tests:` blocks and exports **JUnit XML**, **trace**, and **render snapshots**.
- Provide both a CLI and an embeddable `pkg/itmltest` library.

## Acceptance
- All items in **CHECKPOINTS.md** pass locally and in CI.
- The runner works against the examples in `/examples` and a synthetic fixture set.

---

## Repo Scaffolding (create now)

```
itml-test/
  cmd/itml-test/main.go
  pkg/itmltest/runner.go
  internal/discover/discover.go
  internal/parser/parser.go
  internal/engine/engine.go
  internal/assert/assert.go
  internal/snapshot/snapshot.go
  internal/report/junit.go
  internal/report/trace.go
  internal/policy/policy.go
  internal/util/{fs.go,path.go,clock.go,logger.go}
  examples/...
  Makefile
  go.mod
```

---

## Implementation Steps

1) **Module init**
   - `go mod init github.com/yourorg/itml-test`
   - Add deps: `github.com/spf13/cobra`, `github.com/bmatcuk/doublestar/v4` (globs), `github.com/pmezard/go-difflib/difflib`.

2) **CLI**
   - Root `itml-test` with `run` and `snapshot` subcommands.
   - Flags: `--engine`, `--report`, `--out`, `--trace`, `--snapshots`, `--update-snapshots`, `--match`, `--skip`, `--ci`, `--quiet`, `--fail-fast`.

3) **Parser adapter**
   - Load `itml-parser.wasm` once (singleton).  
   - Expose: `Parse(file string) (AST, Cases[], error)` and normalize positions (file,line,col).

4) **Engine adapter**
   - Strategy: `native` → call `itml-engine` Go package.  
   - Fallback: `wasm` → run `itml-engine.wasm` in wasip1 with resource limits.  
   - API: `RunCase(ctx, ast, case)` → `Result{outputs, html?, json?, error?, events[]}`.

5) **Policy**
   - Evaluate policy blocks (security/privacy/energy).  
   - Build capability allow-list. Block network by default unless explicitly allowed.

6) **Assertions**
   - Implement equality, `error contains`, subset match, regex match.  
   - Pretty diffs for JSON with stable key ordering.

7) **Snapshots**
   - Hash normalized HTML/JSON to avoid flakiness.  
   - On `--snapshots`, compare current vs file; `--update-snapshots` writes.

8) **Reporting**
   - Human summary with colored output.
   - JUnit XML writer (aggregate in one file).  
   - `trace.itml.json` per source file (append cases).

9) **Discovery**
   - Walk target path(s), parse once per file, collect cases.  
   - Filters: path glob, `--match/--skip` on case name.

10) **Concurrency**
    - Run cases in parallel with worker pool size = `GOMAXPROCS`.  
    - Enforce per-case timeouts.

11) **CI**
    - GitHub Actions: `go build`, `go test`, `golangci-lint`, cache.  
    - Upload `reports/itml-junit.xml` as artifact.

12) **Examples & Fixtures**
    - Include 6–10 canonical examples mapping to spec (validations, workflows, render).

---

## Non‑Goals (MVP)
- Golden master for binary traces (stringified JSON is enough).  
- Cross-process sandboxing beyond engine/wasm limits.

---

## Quality Bar
- Deterministic outputs (timestamps normalized).  
- No network without explicit policy.  
- ≤ 30s total on CI default matrix.  
- Logs gated behind `--verbose`.

Good luck — ship it! 🚀
