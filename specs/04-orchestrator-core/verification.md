# Milestone 04 verification

## Behavior tests

| Contract | Covered now | Test needed before the next implementation |
|---|---|---|
| R1/R2 config | Precedence, invalid values, 0600 permissions, and concurrent first-run overrides staying out of stored defaults. | Add contract coverage when new settings are introduced. |
| R3/R4 routing and R5 aliases | Confirmed aliases, safe search default, and refusal routes. | For R6, use a deterministic adapter response to prove an alias matched on both sides and each match is identified. |
| R7/R8 actions | Policy enforcement, consent and denial, reported command and output, and rejection of an ordinary approval frame for a protected write. Live polkit matrix complete (T11): unregistered refusal, positive challenge executing and auditing the stub runner, runner-error audit, and cancelled challenge declining without invoking the runner. | Add contract coverage when new settings or action kinds are introduced. |
| R9 control | Frame bounds and syntax, stale socket recovery, rejection of a second listener before its worker can start, preservation of non-socket files, and recorded CLI outcomes. T7 covers engine state and interpretation with stub collaborators. | Keep live parser and native sidecar checks separate. |
| R10 supervision | Test-first coverage for occupied endpoints, typed timeout and unavailable state, child exits, bounded backoff with an injected wait, and cancellation during backoff. | Measure real Kensaku recovery when sidecar runs are authorized. |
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

## Performance evidence needed

| Stage | Workload and measurement |
|---|---|
| Local control overhead | Establish repeatable p50/p95 for warm Unix-socket request/response using ping and deterministic refusal. Measure daemon round trip and CLI process startup separately. The recorder's single elapsed time per case is an observation with both costs included. |
| Orchestrator with stubs | Freeze representative short English, Urdu, and Roman-Urdu requests, then measure routing, normalisation, and transport with a stub parser and engine. Include sequential traffic and a small concurrent workload. |
| Sidecar supervision | Record health transitions and time to recovery under a controlled failure or slow probe. Verify backoff schedules with a fake clock before measuring a real sidecar. |
| Live parser and engine | Live full-set runs exist for Qwen3.5-0.8B (2026-12-07 baseline, reproduced 2026-12-12) and Qwen3.5-2B (2026-12-12, first full-set run: raw 0.211, with R12 0.298), both through Ollama's OpenAI-compat endpoint with TTFT/latency/RSS captured. Cold-start timing is still uninstrumented; the llama-server path and a live Kensaku on the orchestrator path remain 05 bench work. |

Performance thresholds require a repeatable baseline and owner agreement.
Keep timing outside the behavioral fixtures so timing noise cannot change
their expected results.
