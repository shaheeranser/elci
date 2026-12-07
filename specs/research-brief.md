# Research brief — what can we substitute from open source

**Audience:** the next agent session, starting cold. Read this file in full before
any tool call.
**Status:** active, one-shot mission brief. Not a milestone; it feeds every
milestone.
**Owner of the decision it produces:** the project owner (see §11). The agent
recommends; it does not adopt.

---

## 1. What this mission is

Elçi is deliberately assembled from parts that other people may already have
built better. This mission answers one question, thoroughly:

> **For each surface in this project, what existing open-source component
> could we use instead of what we have, and what is the evidence that it is
> better?**

"Better" means one of: more accurate on our task set, faster on the target
hardware (11th-gen i7, 16 GB, no GPU), less code we must maintain, or a licence
that lets us ship. It does **not** mean "popular" or "modern".

This is **not** a rewrite mandate. Most surfaces will come back "keep what we
have". A brief that recommends replacing nothing, with evidence, is a success.

The frontier here is broader than transliteration: multilingual models, Urdu
NLP, embedding/retrieval engines, OCR, structured-output libraries, natural-
language date parsing, GNOME integration. Assume a solution exists somewhere
until proven otherwise.

---

## 2. Ground truth: the surfaces, as they actually are

These are the real seams. Each row maps to code or a requirement — cite it when
you write the study. Do not invent surfaces outside this list; if you find one,
add it to the report's "surfaces missed by the brief" section.

| # | Surface | Where it lives today | Current state | Swap shape |
|---|---|---|---|---|
| 1 | **NL → structured filters (parser)** | `eval/run_tasks.py` (`build_system_prompt`, `output_schema`), future `internal/model/` | Prompt v1/v2, JSON-schema constrained, thinking disabled. Whole-task correctness **0.07–0.19** on the 57-task set across 8 models (post-OD-12, `reports/03-model-harness/score-*.md`) | Model, prompt technique, or grammar-constrained decoding |
| 2 | **Roman-Urdu ↔ Urdu-script normalisation** | `specs/04-orchestrator-core/design.md` §R11 (scoped, unimplemented) | Not built. Urdu **script** correctness 0.00–0.154 (0.15 for Qwen, **0.00 for every non-Qwen family measured**); ur-Latn 0.08–0.31 | A library/adapter used before the parser |
| 3 | **Alias table** (term → expansion, e.g. resume↔cv, tasveeren→pictures) | `specs/04-orchestrator-core/design.md` §Alias table (R5) | Config-backed design, unimplemented | A curated dictionary, or a model/embedding-based expander |
| 4 | **Date parsing** (relative → calendar bounds) | OD-06, `eval/` date rules; `specs/02-taskset/design.md` | Deterministic hand-written rules ("last week" = ISO week) | A natural-language date library, if it beats our rules on the seed set |
| 5 | **Search engine** (index, rank, filters) | `internal/engine/` five-surface interface; Kensaku adapter | Kensaku 1.0.20 sidecar, HTTP; over-fetch + post-filter compensates for grammar gaps | Any engine that satisfies the interface — see §3.1 |
| 6 | **Semantic / embedding retrieval** | Inside Kensaku (opaque to us) | Unknown quality on our corpus | Embedding model or vector layer we could host, or a different engine |
| 7 | **OCR** | Kensaku-side (claimed) | Unverified on our corpus | A different OCR stack behind the same `Capabilities.OCR` |
| 8 | **File watching / indexing** | Kensaku-side | Works, upstream | Out of scope unless it is clearly broken |
| 9 | **Structured-output / grammar decoding** | `eval/run_tasks.py` sends `response_format: json_schema` | Works on llama.cpp + Ollama; per-kind schemas | A grammar library (GBNF/Outlines/XGrammar) if it improves validity |
| 10 | **Model serving / runtime** | `eval/serve.sh`, Ollama | llama.cpp b13045, pinned context; Ollama for convenience | vLLM? llamafile? Whatever serves a 0.8–2B model best on CPU |
| 11 | **Tokenizer / script & language detection** | Implicit — we pass strings through | We assume the model sees them; may be wrong | A script/language detector that identifies en / ur / ur-Latn reliably |
| 12 | **Language detection→routing** | Future router (`specs/04` R3) | Rule layer + model | A detector that routes "is this Urdu script, Roman Urdu, or English" cheaply |
| 13 | **GNOME surface** | `specs/architecture.md` §1.6 (post-slice) | Not built | `SearchProvider2` implementations, D-Bus patterns from other GNOME search apps |
| 14 | **Desktop actions** (`gsettings` whitelist) | `eval/whitelist.json`, future `internal/core` | 4 keys, hand-listed | Prior art for safe, typed desktop automation (not free-form shell) |
| 15 | **Eval / scoring methodology** | `eval/score_tasks.py` | Our own; OD-12 just relaxed `text` matching | Off-the-shelf eval harnesses (e.g. promptfoo) that could fit better |
| 16 | **Config / daemon supervision** | `specs/04` §Config, §Sidecar supervision | Watcher-derived patterns | Not a priority; likely keep |

**Do not re-research**: Kensaku itself (already studied —
`~/Projects/semantic-search-and-copilot/docs/research/repos/kensaku-study.md`),
Watcher's internals (a sibling project, patterns already borrowed), the Go
stdlib choices in `specs/architecture.md` §7.

---

## 3. Research questions, clustered

Run one sub-agent per cluster (§6). Each cluster produces study notes (§8).

### 3.1 Engine & retrieval (surfaces 5, 6, 7)
- Which local-first search engines could satisfy the five-surface interface?
  Candidates to check: Recoll (Xapian), DocFetcher, Meilisearch/Typesense (for
  metadata, not file content), Tantivy-based projects, `spyglass`, `paperless-ngx`
  (document-focused), `immich` (search patterns only).
- For semantic search specifically: which embedding models run acceptably on a
  CPU-only 16 GB box, and what is their multilingual (Urdu) quality?
- OCR: Tesseract vs PaddleOCR vs RapidOCR vs Apple Vision-alikes; Urdu support
  is the deciding column.
- **Judging column:** does it beat Kensaku on *our* 57-task retrieval set, and
  at what RSS/latency on the bench?

### 3.2 Urdu, Roman-Urdu, multilingual treatment (surfaces 2, 3, 11, 12)
- Transliteration and normalisation: `indic-transliteration`, `unidecode`,
  `urduhack`, `iNLTK`, `Polyglot`, ICU transliteration, `hunspell` Urdu
  dictionaries, cli tools like `uroman` (universal romanisation — notable for
  Roman Urdu).
- Script/language detection: `lingua`, `fastText` lid, `CLD3`, `whatlang`.
- Fine-tuned models: any small (≤2B) model specifically tuned for Urdu or
  Hindi-Urdu, or for transliteration; any GGUF on HF tagged `urdu`, `ur`,
  `roman-urdu`, `hinglish`.
- Prior art: how do other Urdu/Hindi search products normalise queries?
- **Judging column:** does it lift the ur-Latn and ur blocks on the frozen seed
  set without hurting English? Measure, do not trust the model card.

### 3.3 Parser, structured output, model choice (surfaces 1, 9, 10)
- Grammar-constrained decoding: llama.cpp GBNF, Outlines, XGrammar, Guidance.
  Would a grammar give better schema-validity than `response_format` alone?
- Extraction-specific prompting and eval: any open prompt suites for
  "query → structured filters" (function-calling datasets, BFCL, JSON-mode
  benchmarks) we can borrow prompts or fixtures from.
- Small-model candidates beyond the 7 families already in `eval/models.json`:
  search HF for instruct models ≤2B with strong structured-output or
  multilingual claims; check GGUF availability.
- Serving: is there a CPU-serving stack meaningfully faster than llama.cpp for
  our size class?
- **Judging column:** schema-validity and correctness on the 57-task set at
  fixed hardware; latency p50.

### 3.4 GNOME & desktop (surfaces 13, 14)
- Existing GNOME `SearchProvider2` extensions and how they structure results,
  icons, activation.
- Safe typed-action prior art: apps that whitelist settings changes rather than
  shelling out.
- **Judging column:** does it reduce our D-Bus surface or give us a proven
  pattern we can implement in a day?

### 3.5 Adjacent prior art (cross-cutting)
- Other "local AI copilot for your files" projects (open source): what did they
  get right/wrong on parser design, alias tables, multilingual?
- Any project that solved "natural language → file search filters" and published
  an eval we could reuse.

---

## 4. Where to look, and how

Sources, in descending value:

1. **GitHub** — `/search?q=...&type=repositories`, topic pages (`topic:urdu`,
   `topic:nlp`, `topic:file-search`, `topic:transliteration`), and
   `github.com/topics/...`. Sort by stars *and* by recently-updated; a 10-year-old
   5k-star repo can be dead.
2. **Hugging Face** — model search with `license:` and `language:ur` filters;
   dataset search for Urdu/Roman-Urdu corpora; the `gguf` tag for runnable
   weights.
3. **Awesome lists** — `awesome-urdu`, `awesome-nlp`, `awesome-local-llm`,
   `awesome-gnome`. Treat as an index of leads, not evidence.
4. **Package registries** — PyPI (`urduhack`, `uroman`), crates.io, npm (for
   GNOME/JS side). Check last release date and licence there.
5. **Papers with code / arXiv** — for transliteration quality claims; read the
   abstract, cite the model, don't trust the headline number.
6. **LinkedIn / blogs** — only for practitioner signal ("what do Urdu devs use
   for romanisation?"). Never as primary evidence for a technical claim.

**Query patterns that work:**
- `urdu transliteration library`, `roman urdu normalisation`,
  `hindi urdu transliteration open source`
- `local semantic search file system open source`, `tantivy semantic search`
- `JSON schema constrained decoding llama.cpp`, `grammar guided generation`
- `gnome shell search provider example`
- `small language model structured output benchmark 2026`

**Do not** bog down in generic "best LLM" listicles. Every lead must map to a
surface in §2 or be dropped.

---

## 5. Evidence rules (non-negotiable, from AGENTS.md)

The repo's **evidence rule** applies to research output harder than to code:

- Every factual claim about a repo/model needs a **source**: a URL, a commit,
  a file path, a command you ran, or a number you measured. "The README says"
  is a source only if you cite the README line.
- Anything you could not verify goes in the study's **Unverified** section. It
  is not a failure to leave it empty-adjacent; it is a failure to guess.
- Star counts, last-push dates and licence fields: pull from the **GitHub API**
  (`/repos/{owner}/{repo}`) or the **HF API**, not from memory or search
  snippets. They drift.
- Licence: read the `LICENSE` file, not just the sidebar badge. Record the SPDX
  id and any "custom" terms verbatim. Apply the allowlist in
  `specs/architecture.md` §7: Apache-2.0/MIT/BSD/ISC clean; MPL-2.0 flag;
  GPL/AGPL excluded from Elçi's binaries; custom (Llama/Gemma/Falcon/…) flagged.

---

## 6. Sub-agents: use them, one per cluster

The sweep is wide, shallow, and parallel. That is the textbook case for
delegation. **Launch five `explore` sub-agents in one message** — one per
cluster in §3 — then synthesise yourself.

Why `explore` and not `general`: each cluster is search-and-read, bounded, and
returns a written result. You (the orchestrator) keep the synthesis, the
cross-cluster dedupe, and the final judgement.

**Orchestrator loop:**
1. Read `HANDOFF.md`, `specs/architecture.md`, this brief, then `specs/*/design.md`.
2. Spawn the five cluster agents (§6.1 prompts below) in parallel.
3. While they run, prepare the output skeleton (§8) and the ranking rubric (§8.3).
4. As results land, **dedupe across clusters** (the same library will appear in
   3.1 and 3.2) and drop anything outside §2.
5. Run one **adversarial review** pass (§6.2) on the top candidates.
6. Write the report; apply the licence gate; produce the ranking.
7. Update `HANDOFF.md` + a decisions note; **do not** resolve ODs yourself.

### 6.1 Cluster-agent prompt template

Give each agent the full brief context it needs (it starts cold):

```
You are researching one cluster of a broader survey for the Elçi project
(~/Projects/elci). Read specs/architecture.md §1–§4 and the design.md for the
milestones your cluster touches, then the cluster scope below.

CLUSTER: <name>
SURFACES: <numbers from §2>
QUESTION: <the §3 questions verbatim>

Deliver a study note per candidate, in the format of
~/Projects/semantic-search-and-copilot/docs/research/note-template.md, trimmed
to what matters for a *swap decision*: Metadata (with licence + last-push from
the API), Licence verdict (allow/flag/exclude per specs/architecture.md §7),
What it would replace in Elçi (cite the file/spec), Integration effort
(S/M/L with the seam named), Evidence (measured or cited, or "unverified"),
Adopt/Avoid, and Unverified.

Rules: every fact sourced; no guessing on licences; prefer 6–10 well-evidenced
candidates over 30 shallow ones; say "keep what we have" when nothing beats the
current component. Never clone or run code — this is desk research.
Max 12 candidates, ranked by expected value to Elçi.
```

### 6.2 Adversarial review agent (after synthesis)

One more sub-agent, **deliberately on a different model family** from you (§7),
whose only job is to attack the draft:

```
Review this research report as a sceptic. For every "adopt" recommendation:
is the licence actually compatible? Is the maintenance status actually alive?
Is the performance claim measured or assumed? Does the integration seam named
actually exist in the code? List any recommendation you would downgrade, with
the reason. Do not rewrite; just find the weak claims.
```

---

## 7. Model assignment (best output per role)

These are real model ids available to Command Code sessions. Set them with
`/model <id>` for the session, and `cmd config set feature-model:subagents
<id> --scope user` for delegated work. Verify with `cmd config list --json`
before relying on any id — the roster moves.

| Role | Model | Why |
|---|---|---|
| **Orchestrator / synthesis / final report** | `anthropic/claude-sonnet-4-6` | Best at long-horizon tool use, following a complex brief, and writing prose that does not overclaim. This is the one seat worth paying for. |
| **Cluster sweep sub-agents (5)** | `google/gemini-3.8-flash` | Cheap, fast, very large context (read many repo pages without compaction), strong at search synthesis. Ideal for wide shallow work. |
| **Deep repo / long-doc reading** | `google/gemini-3.8-flash` (or `google/gemini-4-carbon` if a cluster needs sharper judgement) | Long context beats round-trips here. |
| **Urdu / Roman-Urdu language judgement** | `google/gemini-4-argon` | Strongest multilingual reasoning in the roster; use it to sanity-check transliteration candidates against actual Urdu strings. |
| **Adversarial review** | `xai/grok-4.7` **or** `deepseek/deepseek-v4-pro` | Must be a *different family* from the writer so errors decorrelate. Do not let the same model grade its own homework. |
| **Bulk mechanical checks** (licence lookups, star counts) | `deepseek/deepseek-v4.1-flash` | Fast and cheap; these are API calls with a little parsing. |

**If you must run one model only:** `anthropic/claude-sonnet-4-6`, sub-agents on
`google/gemini-3.8-flash`, and do the adversarial pass yourself on a clean
context — but flag in the report that review was not independent.

**Why this split:** the expensive failure mode in desk research is
*confident synthesis of shallow reading*. Cheap fast models read widely; an
expensive careful model writes; a third family critiques. Parallelising wide
work is where sub-agents pay for themselves; the synthesis must stay in one head.

---

## 8. Output

### 8.1 Artifacts

Write to `reports/research/` (gitignored, like other reports):

- `reports/research/SUMMARY.md` — the deliverable (§8.2).
- `reports/research/studies/<name>.md` — one per candidate, `note-template`
  format trimmed per §6.1.
- `reports/research/candidates.json` — machine-readable: name, url, licence,
  surface, effort, verdict, evidence-strength. Lets the next session re-rank
  without re-reading prose.

Then, the durable part, committed:
- `specs/architecture.md` §7 — add any **adopted** dependency (licence + why).
- `specs/03-model-harness/design.md` (or 04 R11) — record measurement results
  if you ran a candidate against the harness.
- `HANDOFF.md` — one line: what the sweep found, what awaits the owner.
- **Do not** edit a milestone's `tasks.md` to claim adoption. Adoption is the
  owner's act (§11).

### 8.2 SUMMARY.md shape

```
# Open-source swap survey — <date>

## Verdict in one paragraph
<the single most useful sentence: what, if anything, should change>

## Ranked candidates
<table: rank | candidate | surface | licence | effort | expected gain | confidence>

## Per-surface findings
<one section per §2 surface: current state, best candidate, recommendation
 (adopt / trial / keep), evidence strength>

## Keep-what-we-have
<surfaces where nothing beat the incumbent — say why, this is a result>

## Trials worth running
<candidates that need a number before a decision: exact command to run them
 against eval/, what threshold decides>

## Surfaces missed by the brief
<things you found that §2 did not anticipate>

## Unverified
<every claim you could not check>
```

### 8.3 Ranking rubric

Score each candidate 1–5 on: **expected gain** (does it move a metric we track),
**evidence strength** (measured > cited > claimed), **integration effort**
(inverse), **licence cleanliness**, **maintenance health**. Report the vector,
not just a total — the owner may weight licence differently.

---

## 9. How to test a candidate cheaply (you have a harness)

For parser/normalisation/model candidates, the 57-task set is the referee:

```sh
# a new model
python3 eval/run_tasks.py --tasks eval/tasks.seed.jsonl \
  --target http://127.0.0.1:11434 --model <tag> --prompt v2 \
  --reference-date 2026-12-06 --whitelist eval/whitelist.json \
  --out reports/research/trial-<name>.jsonl
python3 eval/score_tasks.py --tasks eval/tasks.seed.jsonl \
  --predictions reports/research/trial-<name>.jsonl --whitelist eval/whitelist.json

# a normaliser: run once with and once without it on the ur-Latn block;
# the METRIC that matters is ur-Latn correctness with English unchanged.
```

Anything you cannot run on this box: say so, and give the exact command the
owner should run later. **Do not** present a model-card claim as a result.

**Pulled models already on the bench (do not re-download):** `qwen3.5:0.8b`,
`qwen2.5:1.5b`, `qwen3:8b`, `smollm2:1.7b`, `granite3.1-dense:2b`,
`tinyllama:1.1b`, plus `gemma4:e4b`. See `HANDOFF.md` local-only register.

---

## 10. Timebox and stopping rules

- **One session, no clones.** This is desk research; `git clone` only if a
  licence or a claim genuinely cannot be settled from the repo pages.
- Diminishing returns hit fast in a sweep. Stop a cluster when three
  consecutive candidates add nothing new to the ranking.
- **Never run a heavy eval during the owner's working hours** (~09:00–19:00
  PKT). Queue it; the 8B control run already has this rule.
- If a cluster finds nothing, that is a finding — write it and move on.

---

## 11. What you may and may not decide

**May:** recommend, rank, flag, propose trials, write study notes, record
measurements, add a dependency *to a report*.
**May not:** adopt a dependency into `specs/architecture.md` §7, change a task
set, resolve an OD, edit a frozen threshold, or ship a licence-flagged
component into the build. Those are the owner's (`specs/agent-practices.md` §3).

The one exception: if a candidate is clearly Apache-2.0/MIT and clearly better
*and* you measured it, you may prepare the exact diff and leave it as a
recommendation — but say "proposed", not "done".

---

## 12. Definition of done

- Every surface in §2 has a finding: adopt / trial / keep, with evidence
  strength stated.
- `reports/research/` holds the summary, the per-candidate studies, and the
  JSON.
- The top 3 recommendations have either a measurement or an honest "unmeasured,
  here is the command".
- Licence verdict recorded for every candidate you recommend.
- `HANDOFF.md` updated; nothing committed that claims a decision the owner did
  not make.
- The Unverified sections are populated wherever you inferred.

---

## 13. Anti-goals

- Not a "top 10 libraries" listicle. Every line maps to a surface.
- Not a benchmark of every model. You are looking for a *swap*, not a ranking.
- Not a rewrite of Elçi. The default answer is "keep what we have".
- Not a popularity contest. Stars are a maintenance proxy, not a quality signal.
- Not a licence risk. A flagged licence is a flag even if it is the best tool.
