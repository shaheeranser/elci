# Requirements — 03-model-harness

The bridge between the task set (02) and real models. Produces predictions
JSONL that `eval/score_tasks.py` can score.

## Runner

- **R1**: THE SYSTEM SHALL provide `eval/run_tasks.py`: given a task file, a
  target (llama-server OpenAI-compatible base URL, or `stub`), and a reference
  date, it SHALL produce `predictions-<model>-<runid>.jsonl` with one
  prediction per task (echoing task id) — no scoring inside the runner.
- **R2**: WHEN the target is `stub`, THE SYSTEM SHALL emit deterministic
  mock predictions (pass-through of task `expect` fields, with a fixed
  error-injection rate for negative tests) so the pipeline is verifiable
  without a model.
- **R3**: WHEN a real model is targeted, every request SHALL use
  JSON-schema-constrained output (llama-server `response_format`
  `json_schema`, or grammar fallback) — free-form prompting alone is not a
  valid run (kickoff constraint: constrained output, D4).
- **R4**: THE SYSTEM SHALL record per-task latency (request wall time) and
  aggregate token counts when the server reports usage.
- **R5**: WHEN the server returns schema-invalid or failed JSON, the runner
  SHALL record the raw output verbatim in the prediction (for post-mortem)
  and count it as invalid — never retry beyond the configured attempt budget
  (default 2, mirroring watcher's linear backoff pattern).

## Model registry

- **R6**: THE SYSTEM SHALL pin the round-2 model set in
  `eval/models.json`: name, repo, quant, size, license, and the serving
  command — first entries: Qwen3.5-0.8B (535 MB Q4_K_M), Qwen3.5-2B
  (1.29 GB), Gemma 4 E2B (3.15 GB); E4B optional (RAM).
- **R7**: Weights SHALL be referenced by local path from config/args; the
  repo never stores weights (HANDOFF local-only register).

## Metrics / Gate 2

- **R8**: THE SYSTEM SHALL report, per model: schema-validity %, per-kind
  correctness (en / ur / ur-Latn), p50/p95 request latency, TTFT if
  available, and (when the server exposes it) RSS of the server process —
  against the frozen thresholds in `eval/thresholds.gate2.json`.
- **R9**: Thresholds SHALL NOT be edited after the first real model run
  without an owner decision recorded in this milestone's design.md.

## Server lifecycle

- **R10**: THE SYSTEM SHALL document (and provide a helper for) starting a
  resident llama-server with keep-alive semantics and a pinned context, and
  health-checking `GET /health` (503 = loading → wait, per llama.cpp
  behavior recorded in models-and-runtime.md).
