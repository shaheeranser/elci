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
writes defaults atomically (temp file + rename). Config path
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

## Alias table (R5/R6)

Stored in config (user-confirmed), applied before the parser sees the
query. Kensaku has its own alias expansion (its `invoice → receipt`
alias cross-script-matched an Urdu filename in round 1 — a documented
behavior); Elçi's debug output records which layer expanded what, so the
double-expansion probe from the ADR review can run against real data.

## Control plane (R9) — socket discipline

watcher's `listenUnix` pattern, verified upstream: bind the unix socket
with 0600 — the file mode is the access control — probe-dial an existing
path before touching it (a live listener is a hard error: two daemons
never share a path silently; a dead one is stale and removable), and
default under `$XDG_RUNTIME_DIR` with a compiled-in fallback constant
(style guide: default-bearing constants live next to their supervisor).
Message framing stays OD-09.

## Sidecar supervision (R10)

Round-1 scope: engine health probe on demand (`State`), restart with
exponential backoff bounded by base and max (watcher's webhook shape:
base 1 s, max 30 s). A request timeout is not retried — timeouts are
reported; only genuine transient failures consume the attempt budget
(watcher rule). If a system Kensaku exists, attach, don't spawn. Model
server: same policy, different priority (D14).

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

## Open decisions

- **OD-09: control-plane transport.** Unix socket (watcher precedent, D13
  transport preference) assumed; confirm framing (newline-delimited JSON
  vs length-prefixed) when written.
- **OD-10: confirmation UX for actions.** CLI prompt in round 1; the GNOME
  surface will need a dialog contract later.
