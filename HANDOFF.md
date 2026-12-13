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

- **Active milestone**: `04-orchestrator-core` (started 2026-12-09).
  Config load/save (T1), deterministic routing (T2), and parser output
  normalisation (T8) are implemented and exercised offline. Confirmed config
  aliases expand before parsing (T3 partial); Kensaku-side expansion
  diagnostics still need the adapter probe. The runtime model client (T10) is
  wired and verified with stubbed HTTP responses. Foreground serve and attach
  use bounded NDJSON (T5). The CLI presents routine approvals and the daemon
  checks protected authorization through polkit. T11's live polkit matrix is
  complete (2026-12-12): with the policy registered on the active GNOME
  session, a granted challenge executes and audits the exact approved
  command and a cancelled challenge declines without invoking the runner
  (the 2026-12-09 unregistered-policy refusal closed the third case).
  Approval conversations are tested with a stub authenticator
  and runner. Sidecar state, opt-in restart supervision, and stub-engine
  integration (T6/T7) are verified offline. Live Kensaku recovery remains
  unverified.
- **Milestone 04 verification** (2026-12-09): added behavior tests for
  concurrent first-run config, the protected approval boundary, and a
  pre-existing non-socket file. The owner approved all five recorded CLI
  outcomes on 2026-12-09. The regression baseline is
  `eval/testdata/m04-cli-approved.json` and the original capture is in
  `reports/04-orchestrator-core/cli-fixtures-2026-12-09.json` (local).
  See [04 verification](specs/04-orchestrator-core/verification.md) for
  outstanding coverage and performance workloads. Write tests before new
  production code and use owner-approved behavior to define expectations.
- **03-model-harness carryover** — **T1–T9 all done (2026-12-07)**;
  awaiting the owner’s OD-08 decision. T1–T7 (pinned registry, `serve.sh`, task
  runner, constrained-output path, stub proof, report generator, token
  capture) landed in a prior session; that session corrected two
  bugs and ran the first real model. The T4 constrained-output schema
  required a `kind` field the scorer rejects (every real output would score
  invalid) — now per-kind, verified 57/57 valid. The runner now streams
  (real TTFT), sends `--model` for generic OpenAI-compat servers, and
  disables Qwen3.5's thinking mode (else `content` is empty). The scorer now
  aggregates latency/TTFT/RSS and gates all Gate-2 metrics (previously only
  validity + correctness). **T8 result (authoritative = `llama-server`
  b13045 + pinned Q4_K_M GGUF)**: schema validity 0.947 PASS, correctness en
  0.097 / ur 0.154 / ur-Latn 0.000 FAIL, warm TTFT p95 0.53 s PASS, RSS 1310 MB
  PASS. An Ollama Q8_0 cross-check reproduces the correctness failure, so it is
  not a quant artefact. **Also fixed**: `serve.sh` never pinned `-c`, so
  llama-server allocated a 262144-token KV cache at 4470 MB RSS — now `-c 4096`,
  ~1.3 GB (R10). **T9**: ur *validity* is 100% on both runs, so T9's trigger
  does not fire; low Urdu correctness is semantic + script leakage (data, per
  design). Full record: `reports/03-model-harness/REPORT.md` (gitignored —
  local; both predictions + score files beside it).
- **Follow-up in this session (OD-07/08 iteration, 2026-12-07):**
  - **OD-07 RESOLVED (owner): OpenAI-compatible `/v1/chat/completions` is the
    endpoint style.** Correction recorded: Watcher used Ollama-native
    `/api/chat`, not OpenAI style — Elçi diverges by choice, not precedent.
  - **OD-08 narrowed, still OPEN.** Owner: any open-weight tiny model that
    clears the gates (no family bias). Round-2 registry expanded to 7 families
    (`eval/models.json`): Qwen, SmolLM, Granite, TinyLlama, OLMo (Apache-2.0) +
    Gemma, Llama, Falcon (custom, flagged). Measured post-OD-12: 0.8B(Q8)
    0.193, qwen3.5-2b 0.175, granite-3.1-2b 0.175, tinyllama-1.1b 0.158,
    smollm2-1.7b 0.14, gemma3-1b 0.133, qwen2.5-1.5b 0.123, 0.8B(Q4) 0.105,
    qwen3-1.7b 0.07. Family breadth did not produce a winner. The per-language
    shapes are the signal: Granite best English (0.258) but 0.00 Urdu script;
    TinyLlama best Roman-Urdu (0.308) also 0.00 Urdu script. Urdu *script* is
    near-zero for every model → representation problem; Roman-Urdu tracks
    training exposure, not size.
  - **OD-12 RESOLVED (owner): "make the harness less strict."** Implemented as
    `score_tasks.py::text_matches` — exact OR subset OR Jaccard≥0.5 over
    stop-word-filtered tokens, with a hard full-input-echo veto. Re-scored all
    runs; the metric artefact is gone but nothing exceeds ~0.23, so it did not
    rescue OD-08. Residual 02 follow-up: 4 labels (t002/013/016/042) still
    encode alias/transliteration expansion — tolerated now, should be fixed in
    02 (accept either form or move to the alias milestone).
  - **04 R11 scoped (follow-up):** Roman-Urdu/transliteration normalisation in
    code before the parser, reusing an existing library (licence check first),
    measured via the 03 harness. This is the real Urdu fix — the data shows it
    is a tokenisation/normalisation problem, not a model-size one.
  - **04 R11 measured (2026-12-12, off-hours authorized):** paired full-set
    live runs (57 tasks, prompt v1, reference 2026-12-06, Ollama 0.34.4)
    on Qwen3.5-0.8B (Q8) and the re-pulled Qwen3.5-2B, arms identical except
    `--prepared-inputs`. Greedy decoding reproduced the recorded 0.8B
    baseline exactly. R11 input normalisation: **no aggregate lift, no
    English regression** — it changed exactly the 3 targeted tasks' parsed
    outputs (0.8B) and fixed the t013/t042 text fields, but no task flipped;
    the 2B echoes the input and ignores the glossary. R12 output
    normalisation replayed over the same live predictions: **0.8B unchanged
    (0.193), 2B 0.211→0.298** (en .258→.355, ur/ur-Latn .154→.231) — the
    operative Roman-Urdu lever is deterministic post-processing, not input
    hints. Full record:
    `reports/04-orchestrator-core/r11-paired-run-2026-12-12.json` (local).
  - **04 T11 complete (2026-12-12):** live polkit matrix closed on the
    active GNOME session — unregistered refusal (12-09), positive
    challenge executing and auditing the exact approved command, the
    runner-error audit path, and cancelled challenge declining without
    invoking the runner (12-12).
  - **Off-hours control scheduled** (`cron` one-shot, 02:17 PKT): the
    `eval/control_large_model.sh` run of qwen3:8b + prompt v2, to prove whether
    the ~0.1 floor is model capability or a pipeline/prompt defect.
- **Completed milestones** (owner-reviewed): `00-scaffolding`;
  `01-engine-interface` and `02-taskset`, both **approved 2026-12-07**. 02's
  task list (T1–T8) is fully ticked: OD-06 resolved (calendar bounds, both
  bounds, per-task anchor), `eval/validate_tasks.py` added and CI-wired,
  q001–q008 mapping documented, and the seed grown 23→**57** (en 31 / ur 13 /
  ur-Latn 13; search_parse 39 / action 9 / refusal 9).
- **Remaining 04 work**: T3 is the only unticked task, and only its
  Kensaku-side half remains. The 2026-12-09 R6 probe verified double
  expansion with synthetic files; Kensaku CLI JSON exposes the alias trace
  while HTTP omits it. **Orchestrator-side reporting landed 2026-12-13,
  test-first**: interpret responses carry `matched_aliases` and the CLI
  prints an `Aliases:` line, live-verified with a stub parser while the
  approved fixture baseline still passes. R6's Kensaku-side attribution
  rides into the V3 sidecar spike alongside OD-04. Everything else in 04 is
  measured and verified (2026-12-12): the R11/R12 paired live run, the T11
  polkit matrix, the performance baselines with live Kensaku recovery, and
  the handoff drill (recorded in tasks.md). T12's fixtures are
  owner-approved and checked against the committed baseline. OD-09 is
  resolved as bounded NDJSON over a per-user Unix socket. OD-08 remains
  open. OD-10 is resolved as routine confirmation and OS authentication for
  protected writes. The public clone URL will not reproduce the current tree
  until the owner pushes.
- **04 output replay (2026-12-09)**: on the same 20 saved tasks, Qwen3.5-2B
  rose from 8 to 12 correct and Qwen3-8B rose from 8 to 15. On its 26 completed
  tasks, Qwen3.5-2B rose from 10 to 16. The full 57-task Qwen3.5-0.8B Q4 run
  held at 6. No models were launched. See `specs/04-orchestrator-core/design.md`.
- **Research mission (can run in parallel with any milestone):** a
  self-contained brief in [`specs/research-brief.md`](specs/research-brief.md)
  for a session whose job is to survey what open source could substitute for a
  component (parser, Urdu/multilingual treatment, retrieval, OCR, GNOME,
  structured output, …). It names the surfaces from our code, the sub-agent
  split, model assignments per role, evidence rules, and the output format.
  This is the "borrow what others built" track, deliberately separate from
  milestone work. Start a session with "implement specs/research-brief.md".
- **Research sweep RUN (2026-12-08) — result: swap almost nothing.** Full
  deliverable: `reports/research/SUMMARY.md` + 38 notes in
  `reports/research/studies/` + `reports/research/candidates.json` (all
  gitignored, like other reports). 5 clusters, 35 candidates. **Keep**: Kensaku
  engine/OCR/retrieval (Recoll is GPL + 404 on GitHub, DocFetcher stale/JVM,
  Anytype non-OSI), llama.cpp serving (vLLM CPU ~7× slower), and
  `response_format: json_schema` (llama-server already compiles it to GBNF via
  `common/json-schema-to-grammar.cpp` — no Outlines/XGrammar needed).
  **Adopt (recommendations, not decisions)**: a deterministic output normaliser
  in 04 (enum coercion, `ext` defaults, `scope` alias, calendar date bounds —
  this is the real lever, see below) and 04 R11's pure-Go curated alias table +
  ported Urdu char-map (no transliteration library fits: all one-way, GPL, cgo,
  or Brahmic-only; no language detector has an `ur-Latn` class).
  **Awaiting owner**: nothing to adopt as a dependency yet; three trials are
  queued in SUMMARY §"Trials worth running" (normaliser lift, MiniCPM5-2B,
  Roman-Urdu tool-caller). `godbus/dbus` v5 is the recommended GNOME-surface
  transport (BSD-2, native SearchProvider2 export, no GJS shim) — post-slice.
- **Research sweep also found two 03 measurement defects (measured):**
  (a) partial-run rows in the OD-08 table were scored against all 57 tasks, so
  the **correctness** column is understated (granite 0.175→**0.286**,
  qwen3.5-2b 0.175→**0.385**, smollm 0.140→**0.211**; every partial-run
  model is subset-validity 1.000) — recorded in `specs/03-model-harness/design.md`;
  `eval/control_large_model.sh` fixed to score only the tasks it ran. (b) The
  off-hours **8B control ran** (`qwen3:8b`, 20-task sample): validity 1.000 /
  correctness **0.400**, the **identical per-task pass/fail vector** as
  qwen3.5-2B on the same 20 tasks. So the residual failures are output
  conventions the prompt does not state, *not* model capacity — measured
  support for 04 R11 (fix in code, don't swap models), and it qualifies OD-08
  finding 2 ("2B is the only tier that separates"). Per-field attribution
  across all runs: 160 deterministic-field misses vs 82 text ones.
  **OD-08 itself remains OWNER-OPEN** (evidence narrowed, not resolved).
- **Follow-ups blocked on the V3 sidecar spike** (not "next"): 01's F1
  (real Lifecycle + Capabilities probing) and the OD-04 socket-vs-HTTP
  decision. F2 (over-fetch tuning) waits on real-corpus latency on the
  orchestrator path (04).
- **Workdir**: milestone 04 work is local. Before 04 began, local `main` had
  12 commits beyond its stored `origin/main` reference.
- **Verified vs unverified**: the Go scaffold, the eval stub pipeline, the
  engine package, and the Kensaku adapter are verified offline (build/vet/
  gofmt/test + scorer selftest + validator selftest; a satisfied-prediction
  run scores 1.000 and clears both Gate-2 gates). The adapter's happy path is
  additionally verified against a **live** `kensaku-cli 1.0.20 serve` on the
  bench (2026-12-06, T11 smoke test; wire shapes recorded in
  `internal/engine/kensaku/testdata/`). `run_tasks.py`'s HTTP path is now
  verified live (57-task qwen3.5:0.8b run through Ollama's OpenAI-compat
  endpoint, streaming + schema + TTFT + tokens). `eval/serve.sh` is now
  verified end-to-end against llama.cpp **b13045** + the pinned Q4_K_M GGUF
  (health-wait 200, `n_ctx` 4096, RSS ~1.3 GB, full run scored). Cold-start
  timing is measured (2026-12-12: daemon 2.2 ms; qwen3.5:0.8b Q8 model load
  ~3.4 s via cold-vs-warm TTFT; see 04 verification). Live Kensaku recovery
  under supervision is measured (1.04 s after SIGKILL). **Still unverified**:
  the Kensaku daemon's Unix-socket method set (V3).
- **Open decisions**: OD-01/02/03 RESOLVED (`specs/00-scaffolding/design.md`).
  OD-06 RESOLVED (2026-12-07, owner): calendar boundaries, both bounds,
  per-task `reference_date` with `--reference-date` fallback — recorded in
  `specs/02-taskset/design.md` and implemented in `eval/`. OD-04/05 remain open
  with working values only (01 `design.md`): HTTP transport and 3× over-fetch
  are implemented defaults, **not locked**. **OD-07** is resolved. **OD-08**
  remains OWNER-OPEN, as does OD-11 (05). See the note below on what each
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
- **OD-07** (03, endpoint style) — **RESOLVED 2026-12-07 (owner):
  OpenAI-compatible `/v1/chat/completions`.** Watcher used Ollama-native
  `/api/chat`; Elçi diverges by choice. See `design.md`.
- **OD-08** (03, MVP model) — **OPEN, narrowed 2026-12-07; evidence added
  2026-12-08.** Any open-weight tiny model, no family bias; shortlist covers 7
  families (`eval/models.json`). Post-OD-12: 0.8B(Q8) 0.193, qwen3.5-2b 0.175,
  granite-3.1-2b 0.175, tinyllama-1.1b 0.158, smollm2-1.7b 0.14, gemma3-1b
  0.133, qwen2.5-1.5b 0.123, 0.8B(Q4) 0.105, qwen3-1.7b 0.07 — no family
  separated a winner. **2026-12-08 correction**: those partial-run figures were
  scored against all 57 tasks; on their own subsets granite is 0.286, qwen3.5-2b
  0.385 and every partial-run model is validity 1.000 (see `design.md`). Urdu
  script is 0.00 for every model; Roman-Urdu varies (TinyLlama best). The
  **off-hours 8B control ran** (`qwen3:8b`, 20-task sample): validity 1.000,
  correctness 0.400 — the same pass/fail vector as qwen3.5-2B, so the remaining
  gap is output conventions the prompt does not state, not model capacity.
  The offline 04 replay measured a lift, and the 2B and 8B models now
  differ on the shared prefix (12/20 and 15/20). **2026-12-12 full-set live
  evidence**: Qwen3.5-2B ran all 57 tasks for the first time — raw 0.211
  (en 0.258 / ur 0.154 / ur-Latn 0.154, validity 1.000), 0.298 with the R12
  output normaliser (en 0.355). The 0.8B reproduced its recorded 0.193 and
  is insensitive to both normalisers. A full-set model decision still
  needs the owner.
- **OD-12** (03, `text`-field metric) — **RESOLVED 2026-12-07 (owner): make
  the harness less strict.** `text_matches` = exact OR subset OR Jaccard≥0.5
  over stop-word-filtered tokens, with a full-input-echo veto. Metric artefact
  removed; did not rescue OD-08. See `design.md`.
- **04 R11** (Roman-Urdu normalisation) — **scoped follow-up, not an OD.**
  Code-side transliteration before the parser, reusing a library; measured via
  the 03 harness. The real Urdu lever.
- **OD-09** (04) resolved as bounded NDJSON over a per-user Unix socket.
- **OD-10** (04) resolved as routine confirmation and OS authentication for
  protected writes.
- **OD-11** (05, output formatting) — decided with the GNOME surface's needs.

## Local-only register — never in this repo

| Item | Location | Why |
|---|---|---|
| Eval corpus (copy of owner's documents; **contains real ID scans**) | `~/Projects/semantic-search-corpus` (primary bench) | Private data — never commit, push, or publish |
| Kensaku data dirs | `~/.local/share/kensaku` (owner's), `~/.local/share/kensaku-eval-data` (pinned eval instance) | User data |
| Model weights (GGUFs) | `$XDG_DATA_HOME`-style local paths; never in git | Size + license bookkeeping |
| Downloaded `llama-server` CPU build + scratch GGUF (2026-12-07) | session scratchpad dir, not the repo | Binaries/weights, license + size |
| Models present in Ollama (2026-12-07) — do **not** re-download: `qwen3.5:0.8b` (Q8), `smollm2:1.7b`, `granite3.1-dense:2b`, `tinyllama:1.1b`; plus pre-existing `qwen2.5:1.5b`, `qwen3:8b`, `gemma4:e4b`, `qwen2.5-coder:0.5b` | Ollama's own store (`/usr/share/ollama/.ollama`) | Root-owned model store; weights. The sweep models are kept deliberately for the 04 R11 transliteration work and re-runs. |
| Removed after the OD-08 sweep: `qwen3:1.7b`, `gemma3:1b`. `qwen3.5:2b` was removed but **re-pulled 2026-12-12** for the R11 paired live run and is present again | Ollama's own store | Freed space at the time; results already recorded in `specs/03-model-harness/design.md`. The 2B re-pull is sanctioned by this register's re-pull note. |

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
