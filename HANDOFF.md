# HANDOFF — read this first in a new session or on a new machine

**Elçi** (Turkish *elçi*, "envoy — one sent to act on your behalf") is a local
copilot daemon for low-end Linux laptops: natural language in (English, Urdu,
Roman Urdu) → structured search queries and whitelisted desktop actions out,
with a small local LLM (0.8–4B) as a constrained parser and the
[Kensaku](https://github.com/yjid/kensaku) engine as a bundled search sidecar.
**Kensaku searches. Elçi acts.**

This file is the first thing any session reads. The full protocol is
[`specs/handoff.md`](specs/handoff.md).

## Current state (update this block every session)

- **Active milestone**: `02-taskset` — **functionally complete, not yet
  owner-reviewed**. All eight tasks (T1–T8) are ticked in
  `specs/02-taskset/tasks.md`. This session: OD-06 surfaced to the owner and
  resolved (calendar boundaries, both bounds, per-task `reference_date` with
  `--reference-date` fallback); T4 added `eval/validate_tasks.py` (stdlib
  JSON-Schema-subset validator + unique-id and whitelist cross-checks,
  `--selftest`, wired into CI) and a kind-coupled `tasks.schema.json` (top-level
  `oneOf` — an `action` task can no longer carry a `search_parse` expect); T8
  added the q001–q008 mapping table in `eval/README.md`; T7 grew the seed set
  from 23 to **57** tasks (t024–t057, agent-authored under owner direction; en
  31 / ur 13 / ur-Latn 13; search_parse 39 / action 9 / refusal 9). Milestone
  `01-engine-interface` is still awaiting owner review (the session does not
  self-approve).
- **Next task** (in order):
  1. Owner review of milestone 01 → mark it complete (owner act).
  2. Owner review of milestone 02 → mark it complete. The seed set is 57 of a
     50–100 target; further **owner-authored** additions toward 100 are welcome
     (agent additions land in `eval/tasks.draft.jsonl` for review, or directly
     in the seed under explicit owner direction as this session did). Keep
     `eval/validate_tasks.py --tasks eval/tasks.seed.jsonl --whitelist
     eval/whitelist.json` green as it grows.
  3. After 02, the next milestone is `03-model-harness`; its open decisions are
     OD-07 (endpoint style) and OD-08 (MVP model), decided with Gate-2 data.
- **Follow-ups blocked on the V3 sidecar spike** (not "next"): 01's F1
  (real Lifecycle + Capabilities probing) and the OD-04 socket-vs-HTTP
  decision. F2 (over-fetch tuning) waits on real-corpus latency on the
  orchestrator path (04).
- **Workdir**: published at github.com/shaheeranser/elci; `main` was at
  `dd401ef` before this session. Hooks are active in a checkout via
  `git config core.hooksPath scripts/hooks`.
- **Verified vs unverified**: the Go scaffold, the eval stub pipeline, the
  engine package, and the Kensaku adapter are verified offline (build/vet/
  gofmt/test + scorer selftest + validator selftest; a satisfied-prediction
  run scores 1.000 and clears both Gate-2 gates). The adapter's happy path is
  additionally verified against a **live** `kensaku-cli 1.0.20 serve` on the
  bench (2026-12-06, T11 smoke test; wire shapes recorded in
  `internal/engine/kensaku/testdata/`). Still unverified: `eval/serve.sh` +
  the `run_tasks.py` HTTP path against a real model server, and the Kensaku
  daemon's Unix-socket method set (V3).
- **Open decisions**: OD-01/02/03 RESOLVED (`specs/00-scaffolding/design.md`).
  OD-06 RESOLVED (2026-12-07, owner): calendar boundaries, both bounds,
  per-task `reference_date` with `--reference-date` fallback — recorded in
  `specs/02-taskset/design.md` and implemented in `eval/`. OD-04/05 remain open
  with working values only (01 `design.md`): HTTP transport and 3× over-fetch
  are implemented defaults, **not locked**. Next to resolve in ladder order is
  **OD-07/08** (03), then OD-09/10 (04), OD-11 (05). See the note below on what
  each waits for.

## How to resume (any machine, any agent)

1. `git clone https://github.com/shaheeranser/elci && cd elci`
2. Read `AGENTS.md`, then `specs/architecture.md`, then the active milestone's
   `design.md` + `tasks.md`.
3. Verify your environment:
   ```sh
   go version            # 1.22+
   go build ./... && go vet ./... && go test ./...
   python3 eval/score_tasks.py --selftest   # eval scorer fixture
   python3 eval/validate_tasks.py --selftest # task-schema validator fixture
   python3 eval/validate_tasks.py --tasks eval/tasks.seed.jsonl \
     --whitelist eval/whitelist.json          # seed set is schema-clean
   git config core.hooksPath scripts/hooks
   ```
   Optional, needs a live Kensaku on the bench (skipped otherwise):
   ```sh
   kensaku-cli serve --port 8765 &
   ELCI_KENSAKU_SMOKE=1 ELCI_KENSAKU_URL=http://127.0.0.1:8765 \
     ELCI_KENSAKU_TOKEN_FILE="$XDG_CONFIG_HOME/kensaku/http.token" \
     go test ./internal/engine/kensaku -run TestSmoke -v
   ```
4. Work the next open task. When done: tick it in `tasks.md`, keep the build
   green, commit with a labelled message. If a session ends without the spec
   tree updated, the session did not happen (see `AGENTS.md`).

## Open decisions — what each waits for

An OD is the owner's to resolve (`specs/agent-practices.md` §3); a session may
not pick a value. The ladder order is below; "waits for" is the evidence that
would let the decision be made.

- **OD-04** (01, engine transport HTTP vs socket) — waits for the V3 sidecar
  spike to prove the daemon socket method set. HTTP is the working default.
- **OD-05** (01, over-fetch factor) — waits for real-corpus latency measured
  on the orchestrator path (04). 3× is the working default.
- **OD-06** (02, date grounding) — **RESOLVED 2026-12-07** (owner): calendar
  boundaries, both bounds, per-task `reference_date` with `--reference-date`
  fallback. See `specs/02-taskset/design.md`.
- **OD-07/08** (03, endpoint style + MVP model) — wait for Gate-2 data.
- **OD-09/10** (04, control-plane framing + action confirmation UX) — decided
  when the control plane is written.
- **OD-11** (05, output formatting) — decided with the GNOME surface's needs.

## Local-only register — never in this repo

| Item | Location | Why |
|---|---|---|
| Eval corpus (copy of owner's documents; **contains real ID scans**) | `~/Projects/semantic-search-corpus` (primary bench) | Private data — never commit, push, or publish |
| Kensaku data dirs | `~/.local/share/kensaku` (owner's), `~/.local/share/kensaku-eval-data` (pinned eval instance) | User data |
| Model weights (GGUFs) | `$XDG_DATA_HOME`-style local paths; never in git | Size + license bookkeeping |

Anything committed under `eval/` is **synthetic** — generated fixtures only.
The pre-commit hook fails the commit if private-corpus references appear.

## Deep history (decisions and evidence)

Design decisions and evidence live in the research repository
`~/Projects/semantic-search-and-copilot/docs/` — notably `adr/0001`
(orchestrator+sidecar architecture, evidence E1–E37, triggers T1–T5),
`research/DECISIONS.md` (D1–D17), and `research/repos/` (Kensaku source and
license analysis). Elçi specs reference those records by ID; they are not
copied here. The kickoff and review conversations are archived in
`claude.json` in that repo, indexed by message numbers in `PROGRESS.md`.
