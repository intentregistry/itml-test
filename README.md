
# itml-test · Declarative Test Runner for ITML

Executes `tests:` sections embedded in `.itml` files (per **ITML v0.1**) and outputs **pass/fail**, **JUnit XML**, **execution traces**, and **render snapshots**.

> Works standalone and as the engine behind `intent-cli test` and `intent-exec /_exec/test`.

---

## ✨ Features (MVP)

- **Test discovery** for `.itml` with `tests:` blocks (spec §7.5).  
- **Execution** via `itml-engine` (native or WASM/WASI).  
- **Deterministic evaluation** of `given` → validate → run → `expect`.
- **Snapshots** for render output (HTML/JSON) with `--update-snapshots`.
- **Reports**: human summary + **JUnit XML** + `trace.itml.json` per spec.
- **Policy-aware** sandbox: deny-by-default capabilities.

Reference: *ITML v0.1 Spec* (tests grammar, policies, errors).

---

## 🧱 Architecture

```
cmd/itml-test/
internal/
  discover/        # glob, AST scan, collect cases
  parser/          # itml-parser WASM bindings
  engine/          # itml-engine driver (Go native or WASM)
  runner/          # orchestrates setup → run → assert
  assert/          # deep equality, matchers, error contains, schema
  snapshot/        # read/write *.snap.{html,json}
  report/          # JUnit XML + console + trace.itml.json
  policy/          # itml-policy adapter (security/privacy/energy)
pkg/
  itmltest/        # embeddable library (used by intent-cli/exec)
```

- **Language:** Go 1.23 (aligns with `intent-cli` / `intent-exec`).  
- **Parser:** `itml-parser.wasm` via `wasmexec` bindings.  
- **Engine:** `itml-engine` (native or `wasip1` via TinyGo). Select at runtime.  
- **Policy:** `itml-policy` evaluator for capability gates.

---

## 🔎 Test Model

From **ITML v0.1** (§7.5 **tests**):

```itml
tests:
  case "valid address":
    given:
      street: "Calle 1"
      city: "Madrid"
      postalCode: "28001"
      country: "ES"
    expect:
      valid: true

  case "bad postal":
    given: { postalCode: "ABC" }
    expect error contains "postalCode"
```

### Case lifecycle

1. **Load/parse** `.itml` → collect `tests.case[]`.  
2. **Provision context** (policies, layout requirements, default inputs).  
3. **Apply rules/validators** and/or **execute workflow** (depending on the artifact).  
4. **Assertions**: keys in `expect` map → equality; special forms:
   - `expect error` (bool) / `expect error contains "<substr>"`
   - `expect html` / `expect json` (snapshot subject)  
   - `expect outputs: { ... }` deep equality (order-insensitive for maps)
5. **Emit reports** (summary + JUnit + trace).

---

## 🗂️ Discovery Rules

- By default, search: 
  - `**/*.itml` including `tests/*.itml`, `intents/**/*.itml`
- A case is executable if its container artifact compiles (`intent`, `layout`, `component`, or `app`).  
- Filter with CLI flags:
  - `--match "valid|address"`: regex on case name
  - `--path "tests/**.itml"`: glob include
  - `--skip "flaky|wip"`: regex on case name

---

## 🖥️ CLI

```
itml-test run [<path-or-dir>]   [--engine native|wasm]   [--report junit --out ./reports]   [--trace]   [--snapshots] [--update-snapshots]   [--match <regex>] [--skip <regex>]   [--ci] [--quiet] [--fail-fast]

itml-test snapshot [--update] [--path <glob>]
```

- **Exit codes:** `0` success; `1` test failures; `2` configuration/parse error.  
- **Engine selection:** default `native` if available, else `wasm`.

---

## 📝 JUnit XML

`--report junit --out reports/` creates: `reports/itml-junit.xml`.

JUnit schema fields we fill:
- `<testsuite name="itml" tests="N" failures="F" time="...">`
- `<testcase classname="path/to/file.itml" name="case name" time="...">`
- `<failure message="..."><![CDATA[ rich assertion diff ]]></failure>`
- `<system-out>`: truncated trace id + summary
- `<properties>`: engine, policy mode, git sha (if available)

---

## 🧪 Snapshots (Render Testing)

When an artifact produces **renderable output** (via `render()` step or UI hints), the runner can capture:

- **HTML snapshots:** `__snapshots__/<filename>.case.snap.html`  
- **JSON snapshots (UI tree/data):** `__snapshots__/<filename>.case.snap.json`

Commands:
- `--snapshots` enables snapshot assertions (fail if missing/outdated).  
- `--update-snapshots` updates snapshots to current output.

> Use with code review. Snapshots are committed to git.

---

## 🧾 Trace Format

Each executed file produces `trace.itml.json` containing:
```json
{
  "file": "intents/address.validate.itml",
  "cases": [
    {
      "name": "valid address",
      "status": "passed",
      "duration_ms": 12,
      "engine": "native",
      "policy_mode": "secure",
      "events": [
        {"t": 0, "op": "validate", "ok": true},
        {"t": 5, "op": "workflow.step", "name": "render(profile_view)"}
      ]
    }
  ]
}
```

---

## 🔐 Security Model

- **Deny-by-default** capabilities.  
- Allow-list for `http.outbound`, `fs.read`, etc. (per policy in the ITML file).  
- Time/CPU/memory limits per test case.  
- No network by default in CI.

---

## 🧩 Integration

### With `intent-cli`

```
intent test [path]   --report junit --out ./reports   --trace --snapshots
```
The CLI invokes `itml-test` library or subprocess. Options are mapped 1:1.

### With `intent-exec` (API)

```
POST /_exec/test
{ "path": "tests/", "report": "junit", "out": "reports/", "snapshots": true }
→ 200 OK { id, summary, junit_url, trace_url }
```

---

## 📦 Build & Dev

```
make build           # go build ./cmd/itml-test
make test            # go test ./...
make lint            # golangci-lint run
make wasm-deps       # build parser/engine WASM
```

### Env

```
ITML_ENGINE=native|wasm
ITML_POLICY=strict|permissive   # defaults strict
ITML_MAX_TIMEOUT_MS=10000
```

---

## 🧰 Example Project Layout

```
project.app.itml
intents/
  address/validate.itml
tests/
  address.validate.test.itml
__snapshots__/
  address.validate.test."valid address".snap.json
```

---

## 📄 License

Apache-2.0 (suggested)
