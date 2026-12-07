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

- **Active milestone**: `01-engine-interface` — **functionally complete, not
  yet owner-reviewed**. All eleven tasks (T1–T11) are ticked in
  `specs/01-engine-interface/tasks.md`: wire schema + drift test, the Kensaku
  HTTP/MCP adapter, post-filter + over-fetch, the filter compiler, and the
  live T11 smoke test. Commits `bf73e73`, `6bdb2f7`, `9d1d338`, `7aa0c4e` are
  on `main` and on `origin/main`. Milestone 00 is complete.
- **Next task** (in order):
  1. Owner review of milestone 01 → mark it complete (owner act; the session
     does not self-approve).
  2. Then `02-taskset` (`specs/02-taskset/tasks.md`): T4 (full schema
     validation of the seed set) and T7/T8 (grow the seed set; document the
     eval-set q001–q008 mapping) are the open items; T1–T3, T5–T6 are done.
  3. **OD-06 is the next open decision** (02-taskset date grounding) — surface
     it to the owner before writing date-relative test expectations.
- **Follow-ups blocked on the V3 sidecar spike** (not "next"): 01's F1
  (real Lifecycle + Capabilities probing) and the OD-04 socket-vs-HTTP
  decision. F2 (over-fetch tuning) waits on real-corpus latency on the
  orchestrator path (04).
- **Workdir**: published at github.com/shaheeranser/elci; `main` ==
  `origin/main` at `7aa0c4e`. Hooks are active in a checkout via
  `git config core.hooksPath scripts/hooks`.
- **Verified vs unverified**: the Go scaffold, the eval stub pipeline, the
  engine package, and the Kensaku adapter are verified offline (build/vet/
  gofmt/test + scorer selftest). The adapter's happy path is additionally
  verified against a **live** `kensaku-cli 1.0.20 serve` on the bench
  (2026-12-06, T11 smoke test; wire shapes recorded in
  `internal/engine/kensaku/testdata/`). Still unverified: `eval/serve.sh` +
  the `run_tasks.py` HTTP path against a real model server, and the Kensaku
  daemon's Unix-socket method set (V3).
- **Open decisions**: OD-01/02/03 RESOLVED (`specs/00-scaffolding/design.md`).
  OD-04/05 remain open with working values only (01 `design.md`): HTTP
  transport and 3× over-fetch are implemented defaults, **not locked**. Next
  to resolve in ladder order is **OD-06** (02); then OD-07/08 (03),
  OD-09/10 (04), OD-11 (05). See the note below on what each waits for.

## How to resume (any machine, any agent)

1. `git clone https://github.com/shaheeranser/elci && cd elci`
2. Read `AGENTS.md`, then `specs/architecture.md`, then the active milestone's
   `design.md` + `tasks.md`.
3. Verify your environment:
   ```sh
   go version            # 1.22+
   go build ./... && go vet ./... && go test ./...
   python3 eval/score_tasks.py --selftest   # eval scorer fixture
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
- **OD-06** (02, date grounding) — **the next decision**; needs the owner's
  call on how "today" is anchored into parser tests before date-relative
  expectations are written.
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
