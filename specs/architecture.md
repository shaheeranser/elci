# Architecture

Version: 2026-12-06 (round 1). Sources of record: ADR 0001 (research repo,
`docs/adr/0001-orchestrator-sidecar-architecture.md`), DECISIONS.md D7–D17.

## 1. What Elçi is

A thin orchestrator daemon for low-end Linux laptops (7th–12th gen Intel,
16 GB RAM, no GPU/NPU). It owns exactly the things the Kensaku engine
deliberately does not do (upstream no-list, CONTRIBUTING.md):

1. NL → structured search interpretation (English, Urdu, Roman Urdu), backed
   by a small local LLM with schema-constrained output.
2. A user-confirmed alias table ("exchange semester" → date range + folders).
3. Whitelisted desktop actions (specific `gsettings` keys) — never free-form
   shell.
4. Supervision of the local model server and the engine sidecar.
5. Benchmark/eval harness for target hardware.
6. (Later) the GNOME surface: D-Bus + `org.gnome.Shell.SearchProvider2`.

The engine (indexing, ranking, OCR) is **Kensaku's job**, running as a
sidecar. Elçi must remain replaceable-around-the-edges: every engine
interaction goes through our own interface (§3), so a forked or self-built
engine can be swapped in behind the same contract (ADR 0001 §2, D7).

## 2. Process model

```
┌────────────┐   D-Bus / CLI    ┌──────────────────────────────┐
│ GNOME shell │ ───────────────▶│ elci (Go orchestrator daemon) │
│ (later)     │                 │  - parser (LLM, constrained)  │
└────────────┘                  │  - alias table                 │
┌────────────┐                  │  - filter compiler + filter    │
│ elci CLI    │ ───────────────▶│  - action whitelist            │
└────────────┘                  └──────┬───────────────┬─────────┘
                                       │ engine iface  │ model client
                                       ▼               ▼
                          ┌──────────────────┐  ┌──────────────────┐
                          │ kensaku-daemon    │  │ llama-server      │
                          │ (sidecar, pinned  │  │ (sidecar, Qwen3.5 │
                          │  v1.0.20 tag)     │  │  / Gemma 4 GGUF)  │
                          └──────────────────┘  └──────────────────┘
```

Sidecars are supervised child processes (or pre-existing system services the
orchestrator attaches to), each with isolated data dirs
(`KENSAKU_DATA_DIR`) and sockets. Resource policy per D14: sidecar low
priority (`Nice`, `CPUWeight`, `IOSchedulingClass=idle`), model server higher
priority with pinned cores; indexing pauses while the LLM generates; soft
priorities over hard CPU quotas.

## 3. The engine interface (five surfaces)

Versioned contract between Elçi and any engine. Full spec:
`specs/01-engine-interface/design.md`. JSON schemas live beside it.

| Surface | Semantics |
|---|---|
| `Search` | structured filters → ranked results (path, type, size, mtime, score) |
| `Snippet` | path → bounded content excerpt |
| `State` | index health/freshness (`as_of`, watcher status) |
| `Lifecycle` | set roots, rescan, progress, exclusions (explicit + versioned) |
| `Capabilities` | what this engine supports (OCR? date/size filters? scripts?) |

Two implementations in round 1: **stub** (synthetic fixtures, offline tests)
and **Kensaku adapter** (HTTP/socket, first real engine). Results are
**post-filtered in Elçi** against returned metadata with over-fetch; the
**filter→grammar compiler** turns our structured filters into the engine's
query grammar, degrading gracefully (engine filter bugs are non-fatal).

## 4. Module map and dependency direction

```
cmd/elci/            CLI entry: flags, command dispatch (ask, search, serve)
internal/config/     config load/save (format: OD-02), precedence flag>env>file>default
internal/engine/     interface types (five surfaces) + versioning
internal/engine/stub/    fixture engine (offline tests; synthetic only)
internal/engine/kensaku/ Kensaku adapter: HTTP/socket, post-filter, compiler
internal/model/      LLM client: llama-server/Ollama, keep-alive, schema fallback,
                     retry/backoff, timing logs (patterns from watcher internal/backend)
internal/core/       orchestrator: intent router, alias table, action whitelist,
                     sidecar supervision (later milestone)
```

Dependency direction: `cmd → core → {engine, model, config}`. `engine` and
`model` never import `core`. No cgo. New dependencies go in §7 first.

## 5. Data and paths

- Config: `$XDG_CONFIG_HOME/elci/` (format per OD-02).
- Runtime state (sockets, pids): `$XDG_RUNTIME_DIR/elci/`.
- Eval artifacts: committed under `eval/` — synthetic fixtures only.
- Anything touching the owner's real corpus is local-only (HANDOFF register).

## 5b. Research track (parallel to the ladder)

[`specs/research-brief.md`](research-brief.md) is a self-contained mission
brief for surveying open-source components that could substitute for one of
our surfaces (parser, Urdu/multilingual handling, retrieval, OCR, structured
output, GNOME, …). It is deliberately **not** a milestone: it runs in parallel,
feeds every milestone, and produces recommendations rather than decisions. A
session either codes or researches; the brief says which one you are by
telling you to read it.

## 6. Milestone ladder

`00-scaffolding` → `01-engine-interface` → `02-taskset` → `03-model-harness` →
`04-orchestrator-core` → `05-vertical-slice`. Strictly ordered; later
milestones may reference earlier ones, never the reverse.

## 7. Dependency and license registry

| Dependency | License | Why | Milestone |
|---|---|---|---|
| Go standard library | BSD-style | everything | 00 |

Rules: stdlib first; each addition needs a one-line justification here plus a
license check (allow MIT/BSD/ISC/Apache-2.0; flag MPL-2.0; no GPL/AGPL in
Elçi's own binaries — AGENTS rule + ADR 0001 §2.8). Kensaku sidecar's
dependency posture is Kensaku's own (documented in `NOTICE.md`).

### Model licences (eval shortlist)

Model weights are not linked into Elçi's binaries, but they are still recorded
with a licence in `eval/models.json` (the round-2 shortlist). The same
allowlist applies: **Apache-2.0 / MIT / BSD / ISC are clean; custom licences
(Llama 3.2 Community, Gemma Terms, Falcon LLM License, StableLM, InternLM) are
flagged and may be *evaluated* but not bundled in a distribution without an
owner decision.** Round-2 family coverage (2026-12-07): Qwen (0.8B/2B/4B),
SmolLM2-1.7B, granite-3.1-2b, tinyllama-1.1b, OLMo-2-1B — all Apache-2.0;
gemma-3-1b, llama-3.2-1b, falcon3-1b — custom, flagged. Adding a dependency on
a transliteration/Urdu-NLP library (04 R11) follows this same rule: licence in
this table before the import.
