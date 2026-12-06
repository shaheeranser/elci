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

## Open decisions

- **OD-07: OpenAI-compat vs native endpoints.** llama-server OpenAI-compat
  chosen for 03 (watcher's Ollama-native client remains the fallback path for
  Ollama users at product time). Revisit when 04 wires the real parser.
- **OD-08: which model is "the" parser at MVP.** Deferred to Gate 2 data;
  the 0.8B tier is the presumptive default for low-end machines.
