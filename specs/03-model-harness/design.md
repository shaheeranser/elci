# Design — 03-model-harness

## Prompt shape (initial, to be iterated against the task set)

System prompt carries: the output JSON schema (three shapes keyed by `kind`),
today's date (deterministic date grounding — kickoff rule D4: dates resolved
in code, never invented by the model), and the action whitelist (subset: only
keys+value types, no prose). The user message is the task `input` verbatim.
Prompt length is a prefill cost — target ≤ 1200 tokens; measure, don't guess
(prefill is the bottleneck on this hardware, kickoff finding).

## Constrained output

llama-server accepts `response_format: {"type":"json_schema","schema":…}` —
verified against llama.cpp server README (models-and-runtime.md §3). Fallback
hierarchy on 400: retry with `format:"json"` (loose) then record invalid —
mirroring watcher's `errSchemaUnsupported` degradation. Gemma 4 caveats
carried from research: array-typed tool schemas can crash its Jinja template
(llama.cpp #21433) and shared-KV breaks `--cache-reuse` — so the harness
schema avoids array-typed nullable fields for Gemma runs.

## Determinism

temperature 0 (watcher precedent), fixed seed where supported. Runs are
reproducible only to the extent the runtime allows; the harness records the
server binary/version string with every run.

## Gate-2 thresholds (FROZEN 2026-12-06, per research-repo DECISIONS Gate 2)

Mirrored into `eval/thresholds.gate2.json`:

- schema-validity ≥ 90% of outputs per model×quant
- interpretation correctness ≥ 80% en, ≥ 60% ur + ur-Latn
  (below 60% on Urdu → documented fallback: Urdu queries route to
  deterministic parsing only)
- warm TTFT ≤ 2.5 s; cold start ≤ 15 s (resident server; cold = process
  start → first token)
- RSS (model + server) ≤ 2.5 GB

These freeze now; editing after the first real run requires an owner
decision recorded here (R9).

## Server helper

`eval/serve.sh` wraps llama-server: `--host 127.0.0.1 --port <port>
--models-dir` unused (single model), keep-model-loaded (no idle unload),
`--cache-prompt` (default on), health-wait loop until 200 (503 = loading).
RAM-guard: refuses to start a model whose size exceeds a configured budget
fraction of free memory (16 GB machines share RAM with everything else).

## Failure modes

- Server 503 beyond the wait budget → run aborted with the health log.
- Schema mismatch storm (>50% invalid in the first 20 tasks) → harness
  aborts early with a prompt-shape diagnostic (cheap signal that the prompt
  or schema is wrong, before burning the full set).
- Urdu garbling at the tokenizer level (suspected weak spot) → record raw
  output; do not "fix" it inside the harness — that is data, not a bug.

## Thinking models (finding, 2026-12-07)

Qwen3.5 is a *thinking* model. Against a live `qwen3.5:0.8b`, an unmodified
request spends the entire `max_tokens` budget emitting `reasoning` and returns
empty `content` (verified on both the native and OpenAI-compat endpoints).
The harness therefore disables thinking on every request
(`reasoning_effort:"none"` + `chat_template_kwargs.enable_thinking:false`),
which the design already required ("prompt design must keep it non-thinking").
Servers that do not understand the field ignore it.

## Gate-2 first-run data (2026-12-07, evidence for OD-07/08)

Full record: `reports/03-model-harness/REPORT.md`. Two 57-task runs; the
authoritative one is the design's target path — `llama-server` (llama.cpp
b13045) with `Qwen3.5-0.8B-Q4_K_M.gguf` (the pinned repo/quant). An Ollama
(Q8_0, OpenAI-compat) run cross-checks it.

**Run A — `llama-server`, Q4_K_M (authoritative):**

- schema-validity **0.947** (PASS ≥ 0.90); the 3 invalid are truncation of
  over-long `ext` lists, recorded per R5.
- correctness **en 0.097, ur 0.154, ur-Latn 0.000** (all FAIL).
- warm TTFT p95 **0.53 s** (PASS); latency p50/p95 2848 / 8640 ms.
- RSS **1310 MB** (PASS ≤ 2.5 GB) **after pinning `-c 4096`** — see below.
- server build `b13045-330e9e899`, `n_ctx` 4096, Q4_K - Medium.

**Run B — Ollama, Q8_0 (cross-check):** validity 1.000, correctness en 0.161 /
ur 0.154 / ur-Latn 0.077, TTFT p95 2.39 s. Same conclusion at a higher quant,
so the correctness failure is not a quantisation artefact.

Common findings:

- The dominant miss is `search_parse.text` echoing the whole request instead of
  extracted terms; a format-tolerant re-score does not move it (semantic).
- **Urdu is worse than English, ur-Latn worst** (Devanagari leakage,
  transliteration drift, script garbage). T9's trigger does not fire: it is
  gated on ur *validity* < 50%, and ur validity is 100%.

**R10 bug found and fixed:** `serve.sh` did not pin `-c`, so `llama-server`
used the model's trained context (262144) and allocated its KV cache —
**4470 MB RSS** for a 532 MB model, failing the budget for no benefit (the
prompt is < 400 tokens). Pinning `-c 4096` (now the default, `ELCI_SERVER_CTX`
to override) gives ~1.3 GB. The design's "pinned context" was not implemented;
it is now.

## Prompt iteration — v1 vs v2 (2026-12-07)

`run_tasks.py --prompt v1|v2` makes prompt shape a measured variable (design's
"to be iterated against the task set"). v2 adds an explicit "extract keywords,
never copy the whole request" rule plus three worked examples.

Evidence (15-task subset, so directly comparable): on English, v2 **fixes the
echo failure** — 0.8B went from copying the whole request into `text` to
extracting keywords in 10/10 English search tasks. What v2 does **not** fix:
Urdu-script queries still echo the input, and field precision (`scope`
substring, `ext` exactness, date bounds) stays poor. So prompt shape was a
first-order problem for English and is a second-order one for Urdu.

## OD-07 — RESOLVED (2026-12-07, owner)

**OpenAI-compatible `/v1/chat/completions` is the endpoint style.** The owner
chose it explicitly. Recorded correction: Watcher did **not** use OpenAI style
— its backend posts to Ollama-native `/api/chat`
(`~/Projects/watcher/cli/internal/backend/ollama.go:129`). Elçi diverges from
Watcher here by choice, not by precedent, and the design line that called
Ollama-native the "fallback path for Ollama users" is superseded: Ollama is
reached through its OpenAI-compat endpoint (`/v1/chat/completions`) with
`--model`. The runner's 400-fallback is now OpenAI `json_object`, not the
Ollama-native `format` field.

## OD-08 — OPEN, narrowed (2026-12-07)

Question restated by the owner: **any open-weight tiny model that clears the
gates**, no family bias. Evidence so far, full or partial runs, all prompt as
noted:

| model | prompt | n | validity | correctness |
|---|---|---|---|---|
| qwen3.5-0.8b (Q4, llama-server) | v1 | 57 | 0.95 | **0.09** |
| qwen3.5-0.8b (Q8, Ollama) | v1 | 57 | 1.00 | 0.14 |
| qwen2.5-1.5b | v1 | 57 | 1.00 | 0.09 |
| gemma3-1b | v2 | 15 | 1.00 | 0.13 |
| qwen3-1.7b | v1 | 15 | 1.00 | 0.07 |
| qwen3.5-2b | v2 | 26 | 1.00 | **0.23** |

Two findings change the shape of the decision:

1. **There is no dense model family at 1.5B that does better than 0.8B** for
   this task; gemma3-1b and qwen3-1.7b land at 0.07–0.13. The first tier that
   clearly separates is **2B** (0.23 on the subset, and its English outputs
   are qualitatively right), at a real latency cost on CPU (p50 ≈ 18 s here —
   above the warm-TTFT budget for a *full* run, though the run was
   interrupted). A mid-size candidate worth adding is a 1.5–1.7B model tuned
   for extraction/multilingual (e.g. a Gemma-3-1B or Qwen3-1.7B *instruct*
   variant) — none measured yet.
2. **The scorer's `text` gate is over-strict and understates every model.** It
   demands exact keyword-set equality; a subset-overlap re-score moves 0.8B
   from 0.09 to 0.23. But a naive relaxation also rewards the echo bug, so the
   metric needs a deliberate definition (see OD-12) before any number here is
   read as final.

OD-08 is therefore **still the owner's call**, now with (a) a corrected
shortlist (mid-tier ≈ 2B, not 1.5B), (b) the prompt lever measured, and (c) the
caveat that correctness numbers are provisional until OD-12 is settled.

## OD-12 — OPEN (2026-12-07): `text`-field matching definition

How should `search_parse.text` be scored? Exact keyword-set equality (current)
is too strict; subset/token-overlap is too loose (rewards echoing the request).
Options for the owner: (a) token-Jaccard ≥ threshold, (b) required-keyword
containment plus a "no full-input echo" veto, (c) human spot-check on a fixed
sample. This is a threshold-methodology decision, so per agent-practices §3 the
session does not pick it. It gates any final OD-08 read.
