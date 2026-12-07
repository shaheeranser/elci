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

- **Active milestone**: `03-model-harness` — **T1–T9 all done (2026-12-07)**;
  awaiting owner review of OD-07/08. T1–T7 (pinned registry, `serve.sh`, task
  runner, constrained-output path, stub proof, report generator, token
  capture) landed in a prior session; this session **corrected two real
  bugs** and ran the first real model. The T4 constrained-output schema
  required a `kind` field the scorer rejects (every real output would score
  invalid) — now per-kind, verified 57/57 valid. The runner now streams
  (real TTFT), sends `--model` for generic OpenAI-compat servers, and
  disables Qwen3.5's thinking mode (else `content` is empty). The scorer now
  aggregates latency/TTFT/RSS and gates all Gate-2 metrics (previously only
  validity + correctness). **T8 result**: qwen3.5:0.8b (Q8_0) → schema
  validity 1.000 PASS, correctness en 0.161 / ur 0.154 / ur-Latn 0.077 all
  FAIL, warm TTFT p95 2.39 s PASS. **T9**: ur *validity* is 100%, so T9's
  trigger does not fire; low Urdu correctness is semantic + script leakage
  (data, per design). Full record: `reports/03-model-harness/REPORT.md`
  (gitignored — local). The dedicated `llama-server` path was downloaded and
  its flags verified but no GGUF finished downloading in-session, so it
  remains unrun (honest unverified).
- **Completed milestones** (owner-reviewed): `00-scaffolding`;
  `01-engine-interface` and `02-taskset`, both **approved 2026-12-07**. 02's
  task list (T1–T8) is fully ticked: OD-06 resolved (calendar bounds, both
  bounds, per-task anchor), `eval/validate_tasks.py` added and CI-wired,
  q001–q008 mapping documented, and the seed grown 23→**57** (en 31 / ur 13 /
  ur-Latn 13; search_parse 39 / action 9 / refusal 9).
- **Next task**: owner review of 03 (OD-07/08 decided from the Gate-2 data
  now recorded in `specs/03-model-harness/design.md`). All 03 tasks are ticked;
  the gate-2 numbers pass schema-validity + warm TTFT but fail interpretation
  correctness on 0.8B — that is the input to OD-08, the owner's call. If the
  owner wants the *dedicated* `llama-server` path exercised, that needs a local
  Q4_K_M GGUF (`unsloth/Qwen3.5-0.8B-GGUF`) — the Ollama `qwen3.5:0.8b` tag is
  Q8_0 and was what this session actually ran.
- **Follow-ups blocked on the V3 sidecar spike** (not "next"): 01's F1
  (real Lifecycle + Capabilities probing) and the OD-04 socket-vs-HTTP
  decision. F2 (over-fetch tuning) waits on real-corpus latency on the
  orchestrator path (04).
- **Workdir**: published at github.com/shaheeranser/elci; `main` is **in sync
  with `origin/main`** (milestones 01/02 completion pushed 2026-12-07). Hooks
  are active in a checkout via `git config core.hooksPath scripts/hooks`.
- **Verified vs unverified**: the Go scaffold, the eval stub pipeline, the
  engine package, and the Kensaku adapter are verified offline (build/vet/
  gofmt/test + scorer selftest + validator selftest; a satisfied-prediction
  run scores 1.000 and clears both Gate-2 gates). The adapter's happy path is
  additionally verified against a **live** `kensaku-cli 1.0.20 serve` on the
  bench (2026-12-06, T11 smoke test; wire shapes recorded in
  `internal/engine/kensaku/testdata/`). `run_tasks.py`'s HTTP path is now
  verified live (57-task qwen3.5:0.8b run through Ollama's OpenAI-compat
  endpoint, streaming + schema + TTFT + tokens). **Still unverified**:
  `eval/serve.sh`'s full start path against a real GGUF (its flags were
  checked against llama.cpp b13045 `--help` and the binary was fetched, but
  no GGUF completed downloading in-session), and the Kensaku daemon's
  Unix-socket method set (V3).
- **Open decisions**: OD-01/02/03 RESOLVED (`specs/00-scaffolding/design.md`).
  OD-06 RESOLVED (2026-12-07, owner): calendar boundaries, both bounds,
  per-task `reference_date` with `--reference-date` fallback — recorded in
  `specs/02-taskset/design.md` and implemented in `eval/`. OD-04/05 remain open
  with working values only (01 `design.md`): HTTP transport and 3× over-fetch
  are implemented defaults, **not locked**. **OD-07/08** (03) now have their
  Gate-2 evidence but remain OWNER-OPEN (2026-12-07 session did not resolve
  them); then OD-09/10 (04), OD-11 (05). See the note below on what each
  waits for.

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
- **OD-07/08** (03, endpoint style + MVP model) — **evidence landed
  2026-12-07, still OWNER-OPEN**. First Gate-2 data (`design.md` §Gate-2,
  `reports/03-model-harness/REPORT.md`): 0.8B clears schema-validity (1.000)
  and warm TTFT (p95 2.39 s) but fails interpretation correctness badly (en
  0.16 / ur 0.15 / ur-Latn 0.08). OD-07's working default (llama-server
  OpenAI-compat) is proven via Ollama's compat endpoint; OD-08 must weigh
  prompt iteration on 0.8B vs promoting 2B.
- **OD-09/10** (04, control-plane framing + action confirmation UX) — decided
  when the control plane is written.
- **OD-11** (05, output formatting) — decided with the GNOME surface's needs.

## Local-only register — never in this repo

| Item | Location | Why |
|---|---|---|
| Eval corpus (copy of owner's documents; **contains real ID scans**) | `~/Projects/semantic-search-corpus` (primary bench) | Private data — never commit, push, or publish |
| Kensaku data dirs | `~/.local/share/kensaku` (owner's), `~/.local/share/kensaku-eval-data` (pinned eval instance) | User data |
| Model weights (GGUFs) | `$XDG_DATA_HOME`-style local paths; never in git | Size + license bookkeeping |
| Downloaded `llama-server` CPU build + scratch GGUF (2026-12-07) | session scratchpad dir, not the repo | Binaries/weights, license + size |
| `qwen3.5:0.8b` (Q8_0) in Ollama | Ollama's own store (`/usr/share/ollama/.ollama`) | Root-owned model store; weights |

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
