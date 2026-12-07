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

## Open decisions

- **OD-07: OpenAI-compat vs native endpoints.** Still OPEN, but now
  well-evidenced: the OpenAI-compat `/v1/chat/completions` path was exercised
  end-to-end on **both** a dedicated `llama-server` (b13045, authoritative
  run) and Ollama. JSON-schema `response_format`, streaming, usage, and the
  OpenAI-compat 400→`json_object` fallback all behave. The native/Ollama-format
  path was tested only as a probe. Not resolved here — that is the owner's.
- **OD-08: which model is "the" parser at MVP.** Still OPEN — and now has
  evidence at two quantisations: the 0.8B tier clears schema-validity, warm
  TTFT, RSS and cold-ish start, but **fails interpretation correctness by a
  wide margin** on both Q4_K_M and Q8_0 (so not a quant artefact). The owner's
  choice is between (a) iterating prompt/schema on 0.8B, (b) promoting the 2B
  tier to presumptive default, or (c) requiring ≥2B for the MVP parser with
  0.8B as a degraded mode. This session supplies the data; it does not decide.
