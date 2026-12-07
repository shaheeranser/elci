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

Full record: `reports/03-model-harness/REPORT.md`. `qwen3.5:0.8b` (Q8_0 — the
Ollama tag's quant, not the Q4_K_M in `eval/models.json`),
57 tasks, via Ollama's OpenAI-compat endpoint:

- schema-validity **1.000** (PASS ≥ 0.90) — constrained output and prompt
  shape are sound; every output parsed to its kind's schema.
- correctness **en 0.161, ur 0.154, ur-Latn 0.077** (all FAIL). The dominant
  miss is `search_parse.text` echoing the whole request instead of extracted
  terms; a format-tolerant re-score does not move it (misses are semantic).
- warm TTFT p95 **2.39 s** (PASS ≤ 2.5 s, near the limit); latency p50/p95
  4742 / 9179 ms.
- RSS **inconclusive**: the recorded PID was the Ollama daemon (32 MB), not the
  model process — the RSS gate needs a dedicated `llama-server` PID.
- Urdu is worse than English within the all-valid outputs: Devanagari leakage
  and transliteration drift. This is interpretation failure, not a schema
  failure, so T9's *validity* trigger does not fire.

## Open decisions

- **OD-07: OpenAI-compat vs native endpoints.** Still OPEN. llama-server
  OpenAI-compat is the working default (design above). The 2026-12-07 run used
  Ollama's OpenAI-compat endpoint and proved the path; the dedicated
  `llama-server` binary was downloaded and its flags verified, but no GGUF
  finished downloading on the bench in-session, so the *llama-server* startup
  path remains unrun. Not resolved here.
- **OD-08: which model is "the" parser at MVP.** Still OPEN — and now has its
  first evidence: the 0.8B tier clears schema-validity and warm-TTFT but
  **fails interpretation correctness by a wide margin**. The owner's choice is
  between (a) iterating prompt/schema on 0.8B, (b) promoting the 2B tier to
  presumptive default, or (c) requiring ≥2B for the MVP parser with 0.8B as a
  degraded mode. This session supplies the data; it does not decide.
