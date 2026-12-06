# Design — 00-scaffolding

Read this before the tasks. Rationale for the choices made here, and the open
decisions left open on purpose.

## Layout rationale

Go-idiomatic layout (`cmd/`, `internal/`) implements the plan's module map:
`cmd/elci` is the CLI; `internal/engine` holds the five-surface contract plus
stub and Kensaku adapters; `internal/model` holds the LLM client;
`internal/config` configuration. Dependency direction `cmd → core → {engine,
model, config}` is enforced by review in this milestone (a lint rule is
future work).

## Decisions taken (with sources)

- **Stdlib-only in this milestone** (R2): the CLI framework and config format
  are open decisions below; depending on them before they are decided would
  resolve the ODs silently. `internal/config` therefore ships env-var-only
  loading this round.
- **Python for eval tooling** (scorer): matches the research repo's scorer
  (`score_kensaku.py`) so results stay comparable; Python is already the
  agreed tooling language for harnesses (kickoff decision, message 7).
- **Name**: Elçi / ASCII `elci` — owner decision 2026-12-06, vetting trail in
  the plan of record and research-repo DECISIONS D17.

## Failure modes

- Hooks not activated (`core.hooksPath` unset) → commit hygiene unenforced;
  the handoff drill includes activating them.
- A fresh machine without Go → the verify-setup block in HANDOFF fails loudly;
  that is correct behavior (Go is the only hard toolchain requirement).

## Open decisions

All three resolved by the owner on 2026-12-06 (kickoff session), recorded
here per specs/agent-practices.md §3:

- **OD-01: CLI framework — RESOLVED: stdlib `flag` + verbs-map dispatch.**
  The product surface is the GNOME/D-Bus one later; the CLI stays a small
  dev/ops entry (ask, search, serve, version), so cobra's wins — generated
  help, shell completion, flag inheritance — do not pay for this repo's
  first external dependency. watcher's dispatch pattern
  (`cmd/watcher/main.go`, verified upstream) is the family precedent.
  Reopen if the CLI ever becomes a user-facing, repetitive-use surface.
- **OD-02: config format — RESOLVED: JSON** (stdlib `encoding/json`;
  owner familiarity; parity with Kensaku's own JSON config). TOML's
  hand-editability lost: config is machine-written (atomic defaults) and
  the alias table is confirmation-flow-managed. The first config file
  lands in 04-orchestrator-core; 00–03 stay env-var-only.
- **OD-03: module path — RESOLVED: `github.com/shaheeranser/elci`**
  (ASCII form per README; matches the clone URL in HANDOFF.md).
