# Tasks — 01-engine-interface

**State note (2026-12-06, milestone-01 session):** The base from 00 was
reconciled against disk, then T2 and T5–T11 landed. All offline tests pass
(`go build/vet/gofmt/test ./...`, scorer selftest). The Kensaku adapter was
built to wire shapes **captured from a live `kensaku-cli` 1.0.20 `serve`** on
the bench (2026-12-06) — see `design.md` "Wire findings" — and T11's live
smoke test passed against that daemon. Two items stay open on purpose: T9/T10
return typed-unsupported/static values until the V3 sidecar spike proves the
daemon socket method set (no socket protocol spec exists upstream).

- [x] T1 (R1): `internal/engine/engine.go` — five interfaces, typed errors,
      `InterfaceVersion` constant. *(seeded by 00; verified — five surfaces,
      typed `Error` with multi-unwrap, JSON tags added this session so the
      wire types can be schema-checked.)*
- [x] T2 (R1): JSON schemas for the wire types
      (`specs/01-engine-interface/schema/engine.schema.json`, seven `$defs`) +
      `internal/engine/schema_test.go`: marshalled structs checked against the
      schema (key set, required keys, types, RFC 3339 dates) in both drift
      directions. *(2026-12-06)*
- [x] T3 (R7,R8): `internal/engine/stub` — fixture engine (committed synthetic
      JSON fixtures), deterministic ranking, filter-honoring, OverBudget
      simulation. *(seeded by 00; verified.)*
- [x] T4 (R7,R8): stub tests — happy paths, unknown path, timeout, capability
      degradation. *(timeout: added `TestDeadlineIsTypedTimeout` — the stub now
      routes context errors through `engine.ContextError`, so a fired deadline
      is typed `ErrTimeout` with the stage named; capability degradation:
      added `TestCapabilitiesDriveDegradation`. 2026-12-06.)*
- [x] T5 (R9,R11): `internal/engine/kensaku` — HTTP adapter: bearer token from
      config/env/token-file, `Search` + `Snippet` + `State`, typed error
      mapping (401→AuthFailed, 503/5xx→Unreachable, timeout→Timeout,
      refused→Unreachable) with stage-named wrapping. *(2026-12-06; built to
      live-captured wire; `Snippet` via MCP `read_snippet`.)*
- [x] T6 (R10): post-filter + over-fetch — `engine.PostFilter` /
      `engine.OverFetch` (factor configurable, default 3), fail-open with the
      `Unfiltered` flag; the adapter over-fetches limit×factor and post-filters.
      Tested: `TestSearchOverFetchesAndPostFilters`, `TestPostFilter*`.
      *(2026-12-06 — this is the correctness path, not the grammar, because
      `/search` was observed to ignore `ext`/`modified_after`.)*
- [x] T7 (R13): `internal/engine/filters.go` — structured `Filters` (JSON
      tags) + `Compiler` interface with `PassthroughCompiler` (no-op text
      passthrough, trimmed) and tests. *(2026-12-06)*
- [x] T8 (R4,R12): `State` mapping test using a captured Kensaku fixture.
      *(2026-12-06: captured `kensaku-cli state --json` **and** `GET /health`
      on the bench. Correction to the task's premise: the state command has
      neither `as_of` nor `watcher_ok`, only `last_reconcile` — those live in
      `/health`, which is what `State` maps. `testdata/state.json` +
      `testdata/health.json` are the committed fixtures; a test pins the
      discrepancy so it is revisited if upstream adds the fields. The nominal
      "research repo kensaku-study.md" capture did not exist — only documented
      field names — so this session captured the real ones.)*
- [x] T9 (R5): `Lifecycle` typed-unsupported stub. *(2026-12-06: all four
      methods return `ErrUnsupported` with the stage named; real lifecycle
      waits on V3 per design. Gate is the typed error, not a build tag —
      callers branch via `errors.Is`.)*
- [x] T10 (R6): `Capabilities`. *(2026-12-06: static and network-free by
      design — a caller consults capabilities even when the engine is down.
      Honest `false` for OCR, `true` for date/size (post-filter honours them),
      empty scripts. Fixture-based until V3 enables real probing.)*
- [x] T11: adapter smoke test against a live `kensaku-cli serve` on the bench.
      *(env-gated `TestSmoke*` in `smoke_test.go`; run 2026-12-06 against
      `http://127.0.0.1:8765` with `$XDG_CONFIG_HOME/kensaku/http.token` —
      State, Search (3 results, top PDF), and Snippet (256 B, truncated) all
      passed. Command in the file header; skipped in CI by the env gate.)*

## Follow-ups (new, dated 2026-12-06)

- [ ] F1: when V3 lands (socket method set + protocol), replace the
      `Lifecycle` stubs with real calls and wire `Capabilities` to real
      probing. Blocks on the sidecar spike (OD-04 trigger).
- [ ] F2: tune OD-05 (over-fetch factor) with real-corpus latency once the
      adapter is on the orchestrator path (04). Do not change 3× before data.

## Completion

- **Owner review 2026-12-07:** milestone 01 approved and marked complete.
  Follow-ups F1 (real Lifecycle/Capabilities) and F2 (over-fetch tuning) stay
  open on purpose — they block on the V3 sidecar spike and on 04's
  orchestrator path respectively, not on milestone closure.
