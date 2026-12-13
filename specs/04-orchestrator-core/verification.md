# Milestone 04 verification

## Behavior tests

| Contract | Covered now | Test needed before the next implementation |
|---|---|---|
| R1/R2 config | Precedence, invalid values, 0600 permissions, and concurrent first-run overrides staying out of stored defaults. | Add contract coverage when new settings are introduced. |
| R3/R4 routing and R5 aliases | Confirmed aliases, safe search default, and refusal routes. Matched Elçi-side alias terms are reported through the control plane (`matched_aliases`) and printed by the CLI — contract-tested and live-verified with a stub parser (2026-12-13). R6 is live-verified (2026-12-13): `elci attach --alias-probe` records the double expansion — Elçi's matches plus Kensaku's trace via the CLI, the only trace-bearing surface in 1.0.20 (GET /search and the MCP tool omit it; probed the same day). | None for 04. An upstream request to expose the trace over HTTP/MCP would simplify the path (owner's call to file). |
| R7/R8 actions | Policy enforcement, consent and denial, reported command and output, and rejection of an ordinary approval frame for a protected write. Live polkit matrix complete (T11): unregistered refusal, positive challenge executing and auditing the stub runner, runner-error audit, and cancelled challenge declining without invoking the runner. | Add contract coverage when new settings or action kinds are introduced. |
| R9 control | Frame bounds and syntax, stale socket recovery, rejection of a second listener before its worker can start, preservation of non-socket files, and recorded CLI outcomes. T7 covers engine state and interpretation with stub collaborators. | Keep live parser and native sidecar checks separate. |
| R10 supervision | Test-first coverage for occupied endpoints, typed timeout and unavailable state, child exits, bounded backoff with an injected wait, and cancellation during backoff. Live recovery measured 2026-12-12: 1.04 s from SIGKILL to healthy on a fresh isolated instance. | Re-measure with a corpus-scale index; the native socket waits on V3. |
| R11/R12 normalisation | Test-first cases cover Urdu character rules, Roman-Urdu glossary and spelling, file identifiers, English and non-search controls, and the prepared-input handoff. R12 covers calendar, extension, and action conventions with saved replay. The 2026-12-12 paired live run measured R11 on the full frozen set (no aggregate lift, no English regression) and confirmed the R12 lift on full-set live 2B predictions (0.211→0.298). | Rework R11 only if a future prompt variant makes the glossary hint effective; otherwise R12 carries the acceptance weight. |
| T10 model client | Stubbed HTTP schema request, fallback, and server error behavior. | Model timing and quality require a separately authorized run. |

## Recorded CLI fixtures

The recorder runs the actual Linux binary with an isolated config and Unix
socket. The five owner-approved cases cover daemon readiness, destructive and
external refusals, clarification, and a missing socket. It captures the exact
command, status, stdout, stderr, elapsed time, binary hash, and source revision.
JSON output is checked structurally; the missing-socket error is checked with
an anchored regular expression that accounts for the temporary path.

```sh
elci_fixture_dir=$(mktemp -d)
go build -o "$elci_fixture_dir/elci" ./cmd/elci
python3 eval/record_m04_fixtures.py \
  --binary "$elci_fixture_dir/elci" \
  --revision "$(git rev-parse HEAD)" \
  --out reports/04-orchestrator-core/cli-fixtures-check.json
```

The owner approved the original five inputs and outputs on 2026-12-09.
Their stable expectations live in `eval/testdata/m04-cli-approved.json`.
The recorder checks new observations against that baseline. The raw capture
keeps its original metadata and remains a separate local report. Use a fresh
output filename for every run.

## R6 alias probe (2026-12-09)

The installed Kensaku built an isolated index of three synthetic text files
with semantic search, OCR, visual search, and updates disabled. A stub handoff
selected `bluetern` without Elçi's alias and `mintgrove` with it.
When the engine also had `mintgrove → caramelquartz`, the result added
`caramelquartz.txt` and CLI JSON exposed an `interpretation` entry with
`kind: alias` and `source: mintgrove`. The installed HTTP server returned the
same additional hit but omitted `interpretation`. This verifies expansion in
Kensaku and leaves Elçi debug integration open until a trace-bearing adapter
path is available.

Raw observations are local in
`reports/04-orchestrator-core/r6-cli-2026-12-09.json` and
`reports/04-orchestrator-core/r6-http-2026-12-09.json`.

## T11 polkit checks (2026-12-09 and 2026-12-12)

### Unregistered refusal (2026-12-09)

The actual daemon and terminal client used a stub parser and a settings
runner that would only leave a marker if invoked. The live polkit authority
reported that the Elçi action ID was unregistered. The client displayed the
protected command, then exited 1 on the authorization error. The settings
runner was never invoked.

Raw observations are local in
`reports/04-orchestrator-core/t11-unregistered-policy-2026-12-09.json`.

### Registered positive and cancelled challenges (2026-12-12)

With the owner's approval, `contrib/polkit/org.shaheeranser.elci.policy`
was installed to `/usr/share/polkit-1/actions/` and the checks were rerun
on the active GNOME Wayland session. The harness matched the 2026-12-09
probe: a stub OpenAI-compatible parser served the protected fixture
proposal (`org.elci.verification sample-setting` = `fixture-value`), the
whitelist marked that key `protected`, and a stub `gsettings` earlier on
the daemon's `PATH` wrote a marker file instead of touching real settings.
The attach client ran under a pty so the protected `/dev/tty` display
worked. A non-interactive `pkcheck` probe on a stable process subject
first confirmed the action stays gated (`auth_self`, no blanket YES rule;
the user is not in the `empower` group).

- **Positive challenge**: the owner authenticated at the GNOME dialog.
  `pkcheck` authorized the daemon process; the daemon executed the exact
  displayed command through the stub runner (marker written) and the client
  printed the command and output for audit. Attach exited 0.
- **Runner error path** (harness misconfiguration in the first attempt):
  with the stub on the attach PATH rather than the daemon PATH, the real
  `gsettings` ran and failed on the nonexistent schema. The daemon
  surfaced the command and the error output and attach exited 1 — the audit
  path also holds when the runner fails after a granted challenge.
- **Cancelled challenge**: the owner clicked Cancel at the GNOME dialog.
  The client reported `desktop action declined` and exited 1; the marker
  shows the runner was never invoked.

The behavior matrix is complete: unregistered → refuse, authorized →
execute exactly the approved command and audit it, cancelled → decline
without invoking the runner. Raw observations are local in
`reports/04-orchestrator-core/t11-registered-policy-2026-12-12.json`.

## Performance evidence

Measured on the bench (2026-12-12, local revision `5b324ff`; raw captures in
`reports/04-orchestrator-core/perf-baseline-2026-12-12.json` and
`r10-kensaku-recovery-2026-12-12.json`, local). Each sequential attach
spawns one CLI process; the missing-socket case isolates startup cost.

| Stage | Measured |
|---|---|
| Daemon cold start | 2.2 ms process spawn to socket ready. |
| CLI process startup (missing-socket attach) | p50 1.7 ms, p95 2.4 ms (n=60). |
| Warm control round trip (empty-input ping) | p50 1.8 ms, p95 3.6 ms — the daemon-side round trip beyond CLI startup is sub-millisecond. |
| Deterministic refusal (rule routing) | p50 1.8 ms, p95 2.5 ms — routing adds no measurable cost. |
| Full orchestrator path, stub parser | p50 2.3 ms, p95 3.4 ms for English, Urdu, and Roman-Urdu alike (n=60 each); language does not change transport cost. A live model dominates: the R11 runs measured task latency p50 5.6 s (0.8B) and 8.9 s (2B). |
| Concurrency | 10 parallel pings complete in 6–8 ms wall; 10 parallel stub-orchestrator requests in 8–10 ms (5 rounds each). No degradation under the small workload. |
| Sidecar recovery (R10, live) | SIGKILL of a supervised `kensaku-cli serve` child detected within one 1 s health tick; engine healthy again 1.04 s after the kill. Fresh isolated instance with semantic/OCR off; the first healthy probe came ~0.2 s after daemon start. |
| Model cold start | qwen3.5:0.8b (Q8, 1.3 GB) via Ollama 0.34.4: cold TTFT 3.64 s vs warm 0.20 s on a trivial prompt — implied load ~3.4 s. Warm task-level TTFT/latency come from the R11 run metadata. |

Thresholds remain unset pending a repeatable baseline and owner agreement.
The behavioral fixtures keep timing out of their expected results.

## Performance evidence still open

- Re-measure under the bench's real load (live model + live engine together)
  in 05, and a llama-server cold start when that path is rebuilt.
- Kensaku recovery with a corpus-scale index (this measurement used a fresh
  synthetic instance; startup cost grows with index size).
