
# CHECKPOINTS.md — itml-test Runner

Use this list to verify the implementation is feature‑complete and production‑ready.

## A. Parsing & Discovery
- [ ] Parses ITML v0.1 and extracts `tests.case[]` (spec §7.5).
- [ ] Discovers files via default globs `**/*.itml` and accepts `--path` overrides.
- [ ] Supports `--match` and `--skip` filters on case names.
- [ ] Gracefully handles parse errors with spec‑style diagnostics (code, message, location).

## B. Engine & Policy
- [ ] Runs on **native** engine; falls back to **wasm** with `--engine wasm`.
- [ ] Enforces **deny-by-default** capabilities; network disabled unless allowed.
- [ ] Applies per‑case timeouts and memory limits.
- [ ] Emits ordered `events[]` for each case (validate, workflow steps, render).

## C. Assertions
- [ ] Equality for primitives, lists, and maps (order‑insensitive for maps).
- [ ] `expect error` and `expect error contains "<substr>"` implemented.
- [ ] Subset/regex matchers available for flexible `expect` blocks.
- [ ] JSON diffs are stable and human‑readable.

## D. Snapshots
- [ ] `--snapshots` validates HTML/JSON snapshots.
- [ ] `--update-snapshots` writes/updates `__snapshots__/*.snap.{html,json}`.
- [ ] Normalization avoids flaky diffs (strip dynamic IDs/timestamps/nonce).

## E. Reporting
- [ ] Console summary with totals and per‑file breakdown.
- [ ] **JUnit XML** generated at `reports/itml-junit.xml` with suite/case timings.
- [ ] `trace.itml.json` emitted per source with events and outcomes.
- [ ] Non‑zero exit on failures; distinct exit code for config/parse errors.

## F. CLI & DX
- [ ] Flags: `--engine`, `--report`, `--out`, `--trace`, `--snapshots`, `--update-snapshots`, `--match`, `--skip`, `--ci`, `--quiet`, `--fail-fast`.
- [ ] `--ci` implies: no network, fail on missing snapshots, quiet logs.
- [ ] Helpful `--help` with examples; version prints commit SHA.

## G. Integration
- [ ] Library `pkg/itmltest` exposes `Run(ctx, opts) (Summary, error)` for callers.
- [ ] `intent-cli test` maps to `itml-test` seamlessly (same flags).
- [ ] `intent-exec /_exec/test` uses the library and returns URLs to reports.

## H. CI & Quality
- [ ] GitHub Actions job builds, lints, tests; uploads artifacts in `reports/`.
- [ ] Examples/fixtures cover: validation only, workflow with `if/else`, render snapshots, and failure cases.
- [ ] Runtime within budget on CI (≤30s, default matrix).

## I. Docs
- [ ] `README.md` includes architecture, CLI, outputs and examples.
- [ ] `CURSOR_INSTRUCTIONS.md` describes step‑by‑step implementation.
- [ ] This `CHECKPOINTS.md` is up‑to‑date and referenced from README.
