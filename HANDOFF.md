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

- **Active milestone**: `01-engine-interface` (see
  `specs/01-engine-interface/tasks.md`). All eleven tasks (T1–T11) are ticked:
  wire schemas, the Kensaku HTTP/MCP adapter, post-filter + over-fetch, the
  filter compiler, and the live smoke test. Two follow-ups (F1 lifecycle/
  capability probing, F2 over-fetch tuning) wait on the V3 sidecar spike.
  Milestone 00 (scaffolding) is complete.
- **Next task**: 01 is functionally complete but not yet owner-reviewed /
  committed as a milestone close. Next session: owner review of 01, then
  `02-taskset` (see `specs/02-taskset/tasks.md`). F1 unblocks when V3 lands.
- **Workdir**: published at github.com/shaheeranser/elci (`main` tracks
  `origin/main`); hooks are active in the owner's checkout via
  `git config core.hooksPath scripts/hooks`.
- **Verified vs unverified**: the Go scaffold, the eval stub pipeline, the
  engine package, and the Kensaku adapter are verified offline (build/vet/
  gofmt/test + scorer selftest). The adapter's happy path is additionally
  verified against a **live** `kensaku-cli 1.0.20 serve` on the bench
  (2026-12-06, T11 smoke test; wire shapes recorded in `testdata/`). Still
  unverified: `eval/serve.sh` + the `run_tasks.py` HTTP path against a real
  model server, and the Kensaku daemon's Unix-socket method set (V3).
- **Open decisions**: OD-01/02/03 RESOLVED (see
  `specs/00-scaffolding/design.md`). Still open: OD-04/05
  (01-engine-interface — HTTP default and 3× over-fetch are working values,
  not locked; see 01 `design.md` "Open decisions"), OD-06 (02-taskset),
  OD-07/08 (03-model-harness), OD-09/10 (04-orchestrator-core), OD-11
  (05-vertical-slice).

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
4. Work the next open task. When done: tick it in `tasks.md`, keep the build
   green, commit with a labelled message. If a session ends without the spec
   tree updated, the session did not happen (see `AGENTS.md`).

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
