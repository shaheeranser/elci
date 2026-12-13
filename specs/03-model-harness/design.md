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

## OD-08 — RESOLVED (owner, 2026-12-13): qwen3.5-2b is the MVP parser model

Question restated by the owner: **any open-weight tiny model that clears the
gates**, no family bias. Evidence so far, full or partial runs, all prompt as
noted:

**Correctness below is post-OD-12** (the relaxed `text` metric), so these are
the comparable numbers now. Validity is the frozen schema gate. "n" is tasks
completed — a short n means the run hit a wall-clock cap, not a crash.

| model | family | licence | prompt | n | validity | correctness |
|---|---|---|---|---|---|---|
| qwen3.5-0.8b (Q4, llama-server) | Qwen | Apache-2.0 | v1 | 57 | 0.95 | 0.105 |
| qwen3.5-0.8b (Q8, Ollama) | Qwen | Apache-2.0 | v1 | 57 | 1.00 | **0.193** |
| qwen2.5-1.5b | Qwen | Apache-2.0 | v1 | 57 | 1.00 | 0.123 |
| smollm2-1.7b | SmolLM (HF) | Apache-2.0 | v2 | 38 | 0.67 | 0.140 |
| granite-3.1-2b | IBM Granite | Apache-2.0 | v2 | 35 | 0.61 | 0.175 |
| tinyllama-1.1b | TinyLlama | Apache-2.0 | v2 | 30 | 0.81 | 0.158 |
| gemma3-1b | Gemma | custom (flagged) | v2 | 15 | 1.00 | 0.133 |
| qwen3-1.7b | Qwen | Apache-2.0 | v1 | 15 | 1.00 | 0.070 |
| qwen3.5-2b | Qwen | Apache-2.0 | v2 | 26 | 1.00 | **0.175** |

Findings that shape the decision:

1. **Family breadth has not yet produced a winner.** SmolLM2-1.7B lands at
   0.14 with the worst validity so far (0.67); Granite-3.1-2B ties 2B overall
   (0.175) with weaker validity (0.61). Both are Apache-2.0 non-Qwen data
   points, and neither beats the Qwen 2B tier. That is a real result: the task
   is hard for *all* tiny models, not that Qwen is special.
   **The per-language shapes differ sharply, which is the real signal:**
   Granite has the best English (**0.258**) but **0.00 Urdu script**;
   TinyLlama — the oldest, most English-only model here — has the best
   **Roman-Urdu (0.308)** and 0.00 Urdu script. So ur-Latn and Urdu script are
   *different problems*: script handling is near-zero everywhere (no model
   helps), while Roman-Urdu tracks training-data exposure rather than model
   size. This is why the Urdu fix is scoped as normalisation (04 R11), not a
   model swap.
2. **2B is still the only tier that separates** (0.175–0.23 vs ~0.1–0.19),
   at a real CPU cost (p50 ≈ 18 s).
3. **Correctness is capped by more than the model.** Post-OD-12 the `text`
   artefact is removed, yet nothing exceeds ~0.23. What remains is field
   precision (`scope` substring, exact `ext` set, calendar date bounds) and
   the Urdu block — the latter now scoped as a code-side normalisation
   problem in 04 (R11), not a model problem.

The round-2 shortlist is deliberately wider than Qwen now (`eval/models.json`
covers Qwen, SmolLM, Granite, TinyLlama, OLMo as Apache-2.0; Gemma, Llama,
Falcon as flagged custom licences). Granite-3.1-2B is the next candidate worth
measuring for the Urdu block (it explicitly claims multilingual support); it is
pulled but not yet run.

OD-08 was **the owner's call**, with (a) a measured shortlist
across families, (b) the prompt lever and the metric artefact both removed as
confounders, and (c) the remaining gap attributed to field precision + Urdu
normalisation rather than "wrong model".

**Resolution (owner, 2026-12-13): qwen3.5-2b.** The deciding evidence is the
2026-12-12 full-set live run: raw 0.211, **0.298 through the 04 R12 output
normaliser** (en 0.355 / ur 0.231 / ur-Latn 0.231), schema validity 1.000 —
the best measured runtime configuration on the frozen set and the only tier
that responds to post-processing. The 8B control (0.400 on a 20-task sample,
originally the same pass/fail vector as the 2B) showed the residual gap is
output conventions, not model capacity, so no larger model was justified.
Revisit on 05's live bench if it disappoints; the 0.8B (0.193, insensitive
to every measured lever) stays recorded as the fast fallback.

## Measurement correction — partial-run scores in the table above (2026-12-08)

Found during the research sweep (`reports/research/SUMMARY.md`). The scorer in
`eval/score_tasks.py` marks a task with **no prediction** as schema-invalid.
That is right for a full 57-task run, but a row with `n < 57` scored against
**all 57** tasks counts every unrun task as a failure. Re-scoring each recorded
predictions file on the tasks it actually contains (all-57 → subset):

| model | n (file) | validity all-57 → subset | correctness all-57 → subset | table value |
|---|---|---|---|---|
| granite-3.1-2b v2 | 35 | 0.614 → **1.000** | 0.175 → **0.286** | 0.61 / 0.175 |
| qwen3.5-2b v2 | 26 | 0.456 → **1.000** | 0.175 → **0.385** | 1.00 / 0.175 |
| smollm2-1.7b v2 | 38 | 0.667 → **1.000** | 0.140 → **0.211** | 0.67 / 0.140 |
| tinyllama-1.1b v2 | 46 | 0.807 → **1.000** | 0.158 → **0.196** | 0.81 / 0.158 |

What this shows: the table's **correctness** column for every partial row is the
all-57 figure and is understated (granite 0.175 is really 0.286, etc.). Its
**validity** column is inconsistent: granite (0.61), smollm (0.67) and
tinyllama (0.81) are the all-57 values, while qwen3.5-2b's 1.00 is the subset
value (all-57 would be 0.456). Either way the "worst validity" remark for
SmolLM/Granite (finding 1) is not supported by the files: on their own subsets
**every model here is schema-valid at 1.000**. `n=57` rows are unaffected. The
correctness ordering is preserved, so OD-08's "no family separated a winner"
conclusion stands, but the partial-run columns are unreliable.
`eval/control_large_model.sh` is fixed here to score only the tasks a sampled
control ran; a future `score_tasks.py --only-predicted` would make this
automatic for any caller.

## Control run — is the pipeline or the model the limit? (2026-12-08, measured)

The scheduled off-hours control (`eval/control_large_model.sh qwen3:8b v2`,
`ELCI_CONTROL_LIMIT=20`) on the first 20 tasks: **schema-validity 1.000,
correctness 0.400** (en 0.42 / ur 0.25 / ur-Latn 0.50). Compared with
qwen3.5-2b on the *same 20 tasks*: **validity 1.000, correctness 0.400** — the
**identical per-task pass/fail vector**. A 4× larger model does not move the
residual failures, so they are not model capacity: they are output conventions
the prompt does not state (`value:"dark"` vs `prefer-dark`; `ext` not inferred
from `text`; `scope` not aliased; `last year` emitted as a rolling −365 d
instead of the OD-06 calendar bounds). That is measured evidence for 04 R11's
thesis — fix it in code, not by swapping models — and it qualifies finding 2
("2B is still the only tier that separates"): at the 20-task prefix 2B and 8B
are indistinguishable. Per-field attribution across all recorded runs
(n=114 wrong `ur`/`ur-Latn` instances): deterministic-field misses **160**
(`modified_before` 43, `scope` 37, `modified_after` 36, `ext` 34, `limit` 4,
`size_min_mb` 6) vs `text`/transliteration misses **82**.

## OD-12 — RESOLVED (2026-12-07, owner): `text`-field matching

**Decision.** The owner directed: "make the evaluation harness less strict."
Implemented in `score_tasks.py::text_matches` as a four-way rule over
stop-word-filtered content tokens (case-folded, digits dropped, naive plural
folding):

1. exact content-token set → pass;
2. got is a **subset** of expected → pass (partial-but-correct extraction, and
   this is what admits the 4 alias/transliteration labels — `resume` now
   matches the `resume cv` label);
3. got is a Jaccard ≥ 0.5 overlap with expected → pass;
4. **full-input echo always fails**, even if it would otherwise pass. Without
   this veto, subset/containment matching rewards the model that copies the
   request (the 0.86-containment/31-of-36-echoes trap below).

The mechanic is verified in `score_tasks.py --selftest` with seven fixtures
including the echo trap and the alias label.

**Post-decision re-score of the recorded runs** (whole-task correctness,
same predictions, new metric):

| run | before | after |
|---|---|---|
| 0.8B v1 (llama-server, Q4) | 0.09 | **0.105** |
| 0.8B v1 (Ollama, Q8) | 0.14 | **0.193** |
| qwen2.5-1.5b v1 | 0.09 | **0.123** |
| qwen3.5-2b v2 (26 tasks) | — | **0.175** |

Still far below the 0.80/0.60 bars, so the relaxation does **not** rescue
OD-08: it removes a harness artefact, it does not make the tiny models
adequate. The ordering (2B > 0.8B(Q8) > 1.5B > 0.8B(Q4)) is preserved.

**Still outstanding from the analysis below:** the 4 non-derivable labels
(t002/t013/t016/t042) are *tolerated* now, not fixed — the 02 task set should
accept either form or move them to the alias milestone. That is a 02 follow-up,
not a 03 blocker.

---
*Pre-decision analysis retained below for the record.*

## OD-12 — analysis (2026-12-07)

**Why it exists.** `score_tasks.py` compares `search_parse.text` with exact
keyword-set equality (`norm_words`, sorted tokens, case-folded). That is the
single strictest gate in the harness, and it is doing more than "did the model
get the gist" — it is asking the model to reproduce a free-form keyword string
exactly. Because `text` is folded into *whole-task* correctness (a task with
one `text` mismatch is wrong even if every filter is right), this gate alone
caps `search_parse` correctness regardless of model quality.

**Measured on real runs** (search_parse tasks that were schema-valid; this
isolates the `text` field's own pass rate):

| run | n | exact | Jaccard≥0.50 | Jaccard≥0.67 | containment | contain + echo-veto | echoes |
|---|---|---|---|---|---|---|---|
| 0.8B v1 (llama-server) | 36 | 0.03 | 0.31 | 0.08 | 0.86 | 0.06 | 31 |
| 0.8B v1 (Ollama) | 39 | 0.13 | 0.36 | 0.21 | 0.74 | 0.21 | 21 |
| qwen2.5-1.5b v1 | 39 | 0.18 | 0.44 | 0.26 | 0.82 | 0.28 | 23 |
| qwen3.5-2b v2 | 19 | 0.42 | 0.74 | 0.42 | 0.53 | 0.53 | 0 |

The table shows three traps, not just one:

1. **Exact is too strict.** The 2B model's failed cases are things like
   `want 'exchange semester documents' → got 'documents'` and
   `want 'resume cv' → got 'resume'`. `documents` is not a *wrong* answer; it
   is a less complete one. Exact match scores both 0.
2. **Containment alone is worse — it is gamed by the echo bug.** 0.8B scores
   **0.86** containment while echoing the full request in **31/36** tasks: a
   sentence trivially "contains" every expected token. Any containment metric
   must carry an explicit full-input-echo veto, which drops it to 0.06–0.28.
3. **Jaccard is the honest middle.** It penalises the echo (many extra tokens)
   and rewards partial extraction, and moves monotonically with model quality
   (0.31 → 0.44 → 0.74), which makes it usable as a Gate metric.

**The label problem underneath it (the real decision).** Exact match also
penalises *correct* behaviour: 4 of 39 labels contain words that are **not in
the input** and can only be produced by an alias table / translation that the
milestone-03 parser does not have —

- `t002` "show me my resume" → label `resume cv` (needs the resume↔cv alias)
- `t016` "meri cv dikhao" → label `cv resume` (alias, reversed)
- `t013`, `t042` "…tasveeren…" → label `tasveeren pictures` (transliteration
  expansion)

The remaining 35 labels are derivable from the input's content words. So
roughly a tenth of `text` labels are unachievable in 03 by construction, and
the `notes` for those tasks say so — but the *scorer* does not model it. This
is arguably a task-set defect (02's milestone), surfaced here: either those
labels should accept either form, or they belong to the alias-table milestone
where the expansion actually happens. That cross-milestone question is why
OD-12 cannot be settled by just picking a string metric.

**Options for the owner:**

- **(a) Jaccard ≥ ~0.5 on content words, stop-word-filtered** — recommended
  for the Gate number: robust, echo-resistant, monotone with quality. Cost: a
  tolerance threshold to justify against the frozen Gate-2 set.
- **(b) Containment + echo veto** — closer to "did it extract the right
  concepts", but the veto is doing the real work and is brittle at the margin.
- **(c) Keep exact, but fix the 4 non-derivable labels** (accept either form,
  or move them to the alias milestone) — smallest change, but leaves the gate
  punishing partial-but-correct extraction of multi-word labels.
- **(d) Sampled human spot-check** on a fixed subset — gold standard, but not
  automatable, so it cannot gate a run.

A defensible combination is **(c) + (a)**: fix the unachievable labels in the
02 task set, and score the rest with a stop-word-filtered Jaccard threshold.
Per agent-practices §3 the session does not pick this; it gates the final
Gate-2 read and therefore OD-08. Note the frozen threshold file
(`thresholds.gate2.json`) says nothing about `text` matching, so choosing a
metric is not "editing a frozen threshold" — but it does change what
"correctness ≥ 0.80" means, so it should be recorded as a decision, dated.
