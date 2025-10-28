## ITML Test Runner - Project Status

Last updated: 28-10-2025

### Overview
This repository provides a Go-based ITML test runner with a CLI and an embeddable library (`pkg/itmltest`). It discovers `.itml` files, parses tests, executes them, validates assertions, manages snapshots, and generates reports (JUnit XML and trace files).

### Implemented Features
- **CLI (Cobra)**: `run` and `snapshot` flows via `cmd/itml-test` with flags for engine, reports, traces, snapshots, filters, timeouts, and CI mode.
- **Discovery**: Glob-based discovery supporting single files and directories (e.g., `examples/`). Uses `doublestar` and handles default patterns.
- **Parser**: MVP ITML parser that extracts `tests:` → `case`, `given`, `expect`, including indentation-aware blocks and special forms like `expect error contains ...`.
- **Execution Engine (MVP)**:
  - Native engine that simulates intent execution, policy, events, and produces outputs.
  - HTML/JSON render generation; returns expected `html`/`json` when provided to enable deterministic testing.
- **Assertions**: Deep validation of outputs including equality, subset, contains, regex, error checks, and specialized `html`/`json` comparisons with normalization.
- **Snapshots**:
  - Creation, validation, and update of HTML/JSON snapshots.
  - Normalization removes timestamps and dynamic attributes.
  - Stores metadata alongside snapshots.
- **Reporting**:
  - JUnit XML writer (single suite) with properties for engine/policy and per-test failures.
  - Per-file `trace.itml.json` with events and metadata.
- **Concurrency**: Worker-based execution (bounded by `GOMAXPROCS`) with fail-fast and filters (`--match`, `--skip`).
- **Policy (MVP)**: Deny-by-default with basic capability parsing; per-test execution context with time/memory defaults.

### Current Behavior (verified)
- Runs single files: `./bin/itml-test run test.itml --verbose`.
- Runs directories: `./bin/itml-test run examples/ --verbose`.
- Generates JUnit: `--report junit --out reports/`.
- Generates traces: `--trace` → `reports/*.trace.itml.json`.
- Snapshot flow:
  - First run with `--snapshots` fails if missing.
  - `--snapshots --update-snapshots` writes snapshots to `reports/`.
  - Subsequent runs validate snapshots (HTML and JSON normalized).

### Project Structure
- `cmd/itml-test`: CLI entrypoint.
- `pkg/itmltest`: Embeddable runner orchestrating execution and reporting.
- `internal/types`: Shared types to avoid circular dependencies.
- `internal/discover`: File discovery and case extraction.
- `internal/parser`: MVP ITML parser.
- `internal/engine`: MVP execution engine and render generation.
- `internal/assert`: Assertion matchers and comparison utilities.
- `internal/snapshot`: Snapshot manager and normalization.
- `internal/report`: JUnit and trace report generation.

### Known Gaps / Next Work
- Real engine integration (replace MVP/mocks with actual intent execution pipeline).
- WASM/WASI support for `itml-parser.wasm` and `itml-engine.wasm` with sandboxing and limits.
- Expanded policy model (capabilities, time/memory/network/file limits) configurable per test and globally.
- Comprehensive unit/integration tests across packages.
- CI pipeline (lint, build, example runs, artifact upload for reports).
- Richer console reporter (summary tables, colors, flake detection, retries).
- Enhanced discovery (config files, exclude globs, multi-root workspaces).

### Usage Examples
```bash
# Build
make build

# Run a single file
./bin/itml-test run test.itml --verbose

# Run a directory and write JUnit
./bin/itml-test run examples/ --report junit --out reports/

# Generate traces
./bin/itml-test run test.itml --trace --out reports/

# Snapshot workflow
./bin/itml-test run examples/user.profile.itml --snapshots --update-snapshots
./bin/itml-test run examples/user.profile.itml --snapshots
```

### Status Summary
- Core pipeline (discover → parse → execute → assert → report) is implemented and working.
- Snapshots, traces, and JUnit reporting are implemented and verified.
- Engine and policy are MVP-grade; production-grade execution and WASM integration are planned.


