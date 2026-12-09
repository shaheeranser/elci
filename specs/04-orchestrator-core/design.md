# Design — 04-orchestrator-core

## Config (R1/R2)

Format is JSON — OD-02, resolved 2026-12-06 (owner familiarity, stdlib
`encoding/json`, parity with the Kensaku sidecar's own JSON config).
TOML's hand-editability lost because elci writes defaults atomically and
manages the alias table through the confirmation flow: config is
machine-written first, human-read second.

Loader shape follows watcher's `internal/config`, verified upstream:

1. `Default()` returns the compiled-in settings.
2. The config file seeds values; an absent file leaves defaults
   untouched.
3. The environment (`ELCI_*`) overlays only what it sets, so a file
   value survives an unset variable and env still wins over file.
4. Flags parse last: flag > env > file > default.
5. One `Validate()` at the end reports every problem at once
   (errors.Join), naming the config file when a merged value is the
   culprit, so the operator learns which rung to fix.

`getenv` is injected so tests supply a fake environment; first run
publishes defaults atomically with a same-directory temporary file and a hard
link so concurrent first runs preserve the first published file. Subsequent
explicit saves replace the file with a same-directory rename. Config path
precedence: `--config` > `ELCI_CONFIG` > `$XDG_CONFIG_HOME/elci/config.json`.
The alias table is config, not code; entries carry a `confirmed` flag and
are proposals until the user confirms them (R5).

## Router (R3/R4)

Round-1 router: rule layer maps obvious cases (starts with
"set/enable/disable + whitelisted key" → action; "delete/rm/erase" →
refusal-destructive) and everything else goes to the LLM parser with
`kind: search_parse` constrained output. The parser output re-validates
against the schema before any use — model output is untrusted input at
the boundary (style guide).

The Go interpreter uses the configured model server base URL and optional
`model_id` (`ELCI_MODEL_ID`), with the HTTP endpoint selected by OD-07.
It requests per-kind JSON schema output, with one `json_object` fallback
after HTTP 400 under the same deadline. This client uses ordinary JSON
responses. Timing and streaming measurements stay in the 03 harness.

## Alias table (R5/R6)

Stored in config (user-confirmed), applied before the parser sees the
query. Kensaku has its own alias expansion (its `invoice → receipt`
alias cross-script-matched an Urdu filename in round 1 — a documented
behavior); Elçi's debug output records which layer expanded what, so the
double-expansion probe from the ADR review can run against real data.

## Desktop action execution (R7/R8)

The core executor reads the existing eval whitelist and checks the exact key
and value before asking for approval. It passes approved arguments directly
to `gsettings` and returns the argument vector, result output, and execution
status to the CLI. Whitelist entries can set `protected` to require the OS
authentication path. Current bundled keys use routine confirmation.
A protected action requires successful authentication and has no routine
confirmation fallback. The daemon calls `pkcheck` for the supplied Elçi
policy (`contrib/polkit/org.shaheeranser.elci.policy`), configured for
per-use authentication as the active session user. The client shows the
command and returns readiness. Credentials stay with the OS agent. Protected
actions require the policy and an active authentication agent on the host.

## Control plane (R9) — socket discipline

watcher's `listenUnix` pattern, verified upstream: bind the unix socket
with 0600 — the file mode is the access control — probe-dial an existing
path before touching it (a live listener is a hard error: two daemons
never share a path silently; a dead one is stale and removable), and
default under `$XDG_RUNTIME_DIR` with a compiled-in fallback constant
(style guide: default-bearing constants live next to their supervisor).
The foreground listener uses bounded newline-delimited JSON (OD-09).
`elci attach` pings the daemon; `elci attach "…"` sends an interpretation
request and handles any approval exchange on the same connection. The
`serve --whitelist` flag supplies the existing policy JSON. Without it,
the daemon can interpret search requests and declines desktop writes.
`elci ask` remains the milestone 05 vertical slice.

## Sidecar supervision (R10)

The Unix control plane exposes an on-demand engine probe through
`elci attach --state`. It returns the adapter's index freshness, watcher
health, and model identifier or a typed engine error. Daemon readiness
remains available during an engine failure.

The default is to attach to the configured HTTP endpoint. Foreground
supervision is opt-in through `serve --kensaku-cli <binary>
--kensaku-data-dir <absolute-path>`. On Linux this starts
`kensaku-cli serve` at an explicit loopback port with an isolated
`KENSAKU_DATA_DIR` and a soft nice priority. A new process is considered
only for a refused connection. A responding endpoint, auth failure,
timeout, or loading response leaves its owner alone. Child exits back off
from 1 to 30 seconds, and daemon shutdown cancels and reaps its child.
The native Kensaku socket remains under OD-04/V3.

## Roman-Urdu normalisation and transliteration (R11) — follow-up, scoped

**Problem this addresses.** Milestone 03 measured that the parser handles
Roman-Urdu (`ur-Latn`) worst of all three languages (correctness 0.00–0.23
across models, and it does not improve with model size the way English does).
The failure is not the model failing to *parse* — it is that `tasveeren`,
`tasveeren dikhao`, and `تصاویر` are three tokens for one concept and the model
sees them as unrelated strings. Rather than hope a bigger model absorbs this,
treat it as a preprocessing step: normalise Roman-Urdu to a canonical form (or
expand it to its Urdu/English equivalent) *before* the parser, deterministically,
in code — the same principle as D4 ("dates resolved in code, never invented by
the model").

**This is not a fresh problem.** Transliteration is a solved-shaped problem and
we should not write it from scratch. Candidate reuse, each needing a licence +
quality check before adoption (§7 registry, and the repo's dependency rule):

- **Indic / Urdu transliteration libraries** (e.g. `indic-transliteration` for
  script conversion; `unidecode`-family for romanisation) — Python, stdlib-ish
  posture, widely used; verify licence and Roman-Urdu coverage.
- **Urdu NLP toolkits** (e.g. `urduhack`, `iNLTK`) — normalisation, script
  utilities; check maintained status and licence.
- **Hunspell/wordlist-based romanisation** — the OS already ships Urdu
  dictionaries; a curated term map may beat a general library for a 57-task
  domain (the alias table in R5 is the natural home for domain terms).
- **Kensaku-side normalisation** — if the engine already normalises Urdu at
  index time, matching that normalisation is the cheapest correct answer;
  check upstream before building anything.

**Scope boundary for the session that picks this up.** This belongs to 04 (the
alias/intent-router layer), not 03, because the normalisation has to run on
live input, not on eval fixtures. But the *measurement* stays in 03's harness:
add an eval-only normaliser hook (`run_tasks.py --normalise <name>`) so the
effect on the ur-Latn block is measurable against the same 57-task set without
committing to a runtime dependency first. Acceptance: ur-Latn correctness
improves on the frozen seed set at 2B, with English unchanged (no regression
from over-normalisation).

Deliberately left open: which library, whether to normalise-to-Urdu-script or
normalise-to-a-romanised-canonical-form, and whether the term map starts as a
config alias table (R5) or a code constant. Those depend on what the licence
check and the ur-Latn quality probe show — flag, do not guess.

## Deterministic parser output (R12)

The interpreter routes first, then applies the same normalisation rules used by
the offline replay. Recognised calendar phrases use the original request and
the injected date. File-type defaults fill omitted extensions for recognisable
file classes. Confirmed config aliases can resolve returned scope labels.
Known desktop conventions such as `dark` to `prefer-dark` are canonicalised
before later whitelist enforcement.

Offline replay on 2026-12-09 used stored outputs, the frozen scorer, and the
same task rows for each before/after comparison. No scope aliases were supplied.

| Stored run | Tasks | Correct before | Correct after |
|---|---:|---:|---:|
| Qwen3.5-0.8B Q4 | 57 | 6 | 6 |
| Qwen3.5-2B | 26 | 10 | 16 |
| Qwen3.5-2B, shared control prefix | 20 | 8 | 12 |
| Qwen3-8B, shared control prefix | 20 | 8 | 15 |

Schema validity was unchanged. The corrected 2B 26-task sample has 11/17
English, 1/4 Urdu, and 4/5 Roman-Urdu correct. The figures are offline
post-processing results. OD-08 stays open and R11 input normalisation still
requires a quality check.

To replay a saved run:

```sh
go run ./eval --predictions reports/03-model-harness/predictions-qwen35-2b-v2.jsonl > /tmp/elci-normalised.jsonl
head -n 20 eval/tasks.seed.jsonl > /tmp/elci-control-tasks.jsonl
python3 eval/score_tasks.py --tasks /tmp/elci-control-tasks.jsonl \
  --predictions /tmp/elci-normalised.jsonl --whitelist eval/whitelist.json
```

Use the same task subset to score the original predictions.

## Out of scope here

D-Bus/GNOME surface (post-vertical-slice), multi-engine adapters
(interface ready, one adapter shipped), UI anything.

## Failure modes

- Corrupt or invalid config file → refuse to start, naming the file and
  every invalid field; never limp on half-parsed settings.
- Two daemons on one socket path → hard error at listen, never a silent
  overwrite.
- Backoff ceiling reached → `State` reports unhealthy and the daemon
  keeps serving typed engine-unreachable errors; it does not exit.

## Decisions

- **OD-09 — RESOLVED (owner, 2026-12-09):** per-user Unix socket with
  compact JSON objects terminated by a newline. Limits are 64 KiB per object
  and a bounded conversation lifetime. Each connection handles one request
  and its optional approval exchange.
- **OD-10 — RESOLVED (owner, 2026-12-09):** the CLI displays the exact
  proposed command and offers a single yes/no confirmation for routine writes.
  A protected write requires one OS authorization challenge in place of the
  yes/no prompt. The daemon executes only the approved command and returns
  the command and result for audit.
