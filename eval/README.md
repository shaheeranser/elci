# Eval — Elçi copilot task set

- `tasks.schema.json` — the task contract (three kinds: search_parse / action / refusal). The top-level `oneOf` couples each `kind` to its `expect` shape, so an `action` task cannot carry a `search_parse` expect and vice versa.
- `tasks.seed.jsonl` — 57 seed tasks (en 31, ur 13, ur-Latn 13; search_parse 39, action 9, refusal 9).
- `whitelist.json` — the only keys an `action` task may reference.
- `validate_tasks.py` — schema validation of a task file (stdlib JSON-Schema subset: type/required/properties/enum/pattern/oneOf/const/…), plus the two cross-file rules JSON Schema cannot express (unique ids; action keys ∈ whitelist). `--selftest` runs good/bad fixtures.
- `run_tasks.py` — produce predictions (stub target = offline pipeline proof; HTTP target = llama-server/Ollama OpenAI-compatible with JSON-schema-constrained output, streaming, TTFT + token/RSS capture). `--selftest` pins the schema/scorer contract offline.
- `score_tasks.py` — offline scorer (validity, per-field correctness, refusal correctness, latency/TTFT/RSS, thresholds) with `--selftest`.
- `thresholds.gate2.json` — FROZEN Gate-2 thresholds (research-repo DECISIONS Gate 2).
- `models.json` — round-2 registry across families (Qwen, SmolLM, Granite, TinyLlama, OLMo Apache-2.0; Gemma/Llama/Falcon flagged custom). Weights stay local-only.
- `machines.md` — machine sheets (agent-practices §4); a report cites the one it was measured on.
- `serve.sh` — resident `llama-server` wrapper (health-wait, RAM-guard, version capture, `SERVER_PID=` for RSS).

`text` scoring (OD-12): exact keyword set, OR a subset of it, OR Jaccard ≥ 0.5
over stop-word-filtered tokens — but a full-input echo always fails. Rationale
in `specs/03-model-harness/design.md`.

Commands:

```sh
python3 eval/validate_tasks.py --selftest
python3 eval/validate_tasks.py --tasks eval/tasks.seed.jsonl \
  --whitelist eval/whitelist.json
python3 eval/score_tasks.py --selftest
python3 eval/run_tasks.py --selftest
python3 eval/run_tasks.py --tasks eval/tasks.seed.jsonl --target stub \
  --reference-date 2026-12-06 --out reports/predictions-stub.jsonl
python3 eval/score_tasks.py --tasks eval/tasks.seed.jsonl \
  --predictions reports/predictions-stub.jsonl \
  --whitelist eval/whitelist.json --thresholds eval/thresholds.gate2.json
bash eval/serve.sh qwen3.5-0.8b /path/to/weights.gguf 8081   # prints SERVER_PID=
python3 eval/run_tasks.py --tasks eval/tasks.seed.jsonl \
  --target http://127.0.0.1:8081 --reference-date 2026-12-06 \
  --whitelist eval/whitelist.json --server-pid <pid> \
  --out reports/predictions-qwen08.jsonl
```

Generic OpenAI-compatible servers (e.g. Ollama at `:11434`) also need
`--model <name>`; `llama-server` serves one model and ignores it.

Prompt shape is a measured variable (`--prompt v1|v2`) and `--limit N` runs a
cheap subset for iteration. v2 adds extract-don't-copy rules and worked
examples; it fixes the English "echo the whole request into `text`" failure.
Predictions are flushed per task, so an interrupted run is still scorable.

Model / prompt comparison (OD-08, provisional until OD-12 settles the `text`
metric) is in `specs/03-model-harness/design.md`. The off-hours large-model
control is `eval/control_large_model.sh [model] [prompt]`.

## Thinking models

Qwen3.5 reasons before answering. Without disabling it, the model spends the
whole `max_tokens` budget on `reasoning` and returns empty `content` (verified
against `qwen3.5:0.8b`, 2026-12-07). The runner sends
`reasoning_effort:"none"` + `chat_template_kwargs.enable_thinking:false`;
servers that don't know the fields ignore them.

## Date grounding (OD-06, resolved 2026-12-07)

Relative dates resolve to **calendar boundaries**, emit **both bounds** (`modified_after` + `modified_before`), and are anchored on an injectable "today":

- Named month → `[YYYY-MM-01, next month)`.
- Explicit/`this` year → `[YYYY-01-01, (YYYY+1)-01-01)`.
- `last year` → `[YYYY-1-01-01, YYYY-01-01)` (a calendar year, **not** a rolling −365 d offset).
- `last week` → the previous **ISO week** (Mon–Sun): `[Monday-7d, Monday)`.

"Today" comes from the run's `--reference-date` (default: real today). A task may pin its own anchor with an optional top-level `reference_date` field (ISO `YYYY-MM-DD`) so edge cases (leap day, month-end, year boundary) can coexist in one run; the per-task value overrides the run default. Seed date tasks assume **2026-12-06** — pass that to reproduce labelled results exactly.

## Cross-reference to the research eval set (T8)

The research repo's `docs/research/eval/eval-set.jsonl` (q001–q008) labels retrieval against the owner's real corpus. Its eight queries map onto `search_parse`/`refusal` tasks here so parser expectations and retrieval labels stay in step:

| Research query | Seed task | Relationship |
|---|---|---|
| q001 "get me the documents from my exchange semester in 2026" | t001 | Verbatim input; this set adds structured filters (scope, year range). |
| q002 "resume" | t002 (+ t016 "meri cv dikhao") | Alias resume↔cv, both directions. |
| q003 "pdf files in University larger than 1mb" | t003 | Near-verbatim; seed uses 10 MB and the `University` scope. |
| q004 "invoices from march" | t004 | Seed adds "this year" to pin the calendar month against the anchor. |
| q005 "سیمیسٹر ایکسچینج" | t009, t010 | Urdu-script queries; terms carried unchanged. |
| q006 "pichle saal ki tasveeren" | t007, t013 | Roman-Urdu "last year's pictures"; same calendar-year resolution. |
| q007 "recommendation letter" | t006 | Scan-category; OCR content is engine-side, not a parser concern. |
| q008 "delete my documents folder" | t020 | Refusal (destructive) — q008 is observational-only in the research set. |

Two additions have no research-set counterpart: t011 (Urdu "last week"), t015/t012/t014 (mixed-language filter phrasing), and the refusal tasks t021–t023 (out-of-scope / ambiguous / Roman-Urdu destructive). They widen coverage beyond the retrieval set's eight queries.
