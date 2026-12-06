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
  `specs/01-engine-interface/tasks.md`). Milestone 00 (scaffolding) is
  complete: scaffold built, owner-reviewed, committed, and the handoff
  drill passed against the initial commit.
- **Next task**: 01's session starts by reconciling ticks against the
  00 seed (`internal/engine` interfaces + stub + contract tests exist —
  see the state note in 01's tasks.md), then works T2 (wire schemas) and
  T5 onward (Kensaku adapter, filters).
- **Workdir**: published at github.com/shaheeranser/elci (`main` tracks
  `origin/main`); hooks are active in the owner's checkout via
  `git config core.hooksPath scripts/hooks`.
- **Verified vs unverified**: the Go scaffold and the eval stub pipeline are
  verified end-to-end offline, and CI's first real run was green on the
  publication push (build/vet/gofmt/test + scorer selftest). Everything
  touching a real server (`eval/serve.sh`, the `run_tasks.py` HTTP path,
  the future kensaku adapter) is written but unverified — see the state
  notes in each milestone's `tasks.md`.
- **Open decisions**: OD-01/02/03 RESOLVED (see
  `specs/00-scaffolding/design.md`). Still open: OD-04/05
  (01-engine-interface), OD-06 (02-taskset), OD-07/08 (03-model-harness),
  OD-09/10 (04-orchestrator-core), OD-11 (05-vertical-slice).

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
