# Tasks — 01-engine-interface

**State note (2026-12-06, audit):** NOTHING in this milestone is implemented
— no `internal/engine/` code exists on disk. Earlier session ticks on T1–T8
were an error and have been reverted; all tasks are open. The design and the
requirements are real and approved; the Go work starts here.

- [ ] T1 (R1): `internal/engine/engine.go` — five interfaces, typed errors,
      `interface_version` constant.
- [ ] T2 (R1): JSON schemas for the wire types
      (`specs/01-engine-interface/schema/engine.schema.json`) + a schema-vs-
      struct contract test.
- [ ] T3 (R7,R8): `internal/engine/stub` — fixture engine (committed synthetic
      JSON fixtures), deterministic ranking, filter-honoring post-filter,
      OverBudget simulation.
- [ ] T4 (R7,R8): stub tests — happy paths, unknown path, timeout, capability
      degradation.
- [ ] T5 (R9,R11): `internal/engine/kensaku` — HTTP adapter skeleton: bearer
      token from config/env, `Search` + `Snippet` + `State`, typed error
      mapping (401/503/timeout), stage-named wrapping.
- [ ] T6 (R10): post-filter + over-fetch in the adapter path (factor
      configurable, default 3; fail-open with `unfiltered` flag).
- [ ] T7 (R13): `internal/engine/filters.go` — structured filter type +
      compiler interface with no-op text passthrough and compiler tests.
- [ ] T8 (R4,R12): `State` mapping test using a captured Kensaku `state --json`
      fixture (as_of/watcher fields — recorded 2026-12-06 in the research
      repo's kensaku-study.md).
- [ ] T9 (R5): `Lifecycle` typed-unsupported stub behind a build tag or
      capability gate (after V3 proves the socket method set).
- [ ] T10 (R6): `Capabilities` — real probing against a live sidecar (needs
      V3); unit-test with fixture responses meanwhile.
- [ ] T11: adapter smoke test against a live `kensaku serve` on the bench
      (documented command in tasks; requires the bench, not CI).
