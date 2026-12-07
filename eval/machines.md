# Eval machines

Machine-specific facts for benchmark runs. Code and specs never hardcode
these (agent-practices §4); a run's report cites the sheet entry it was
measured on, and the report is invalid without that citation.

## `bench-01` — the owner's primary bench (target hardware class)

- **Class**: 7th–12th gen Intel low-end laptop, no discrete GPU/NPU — the
  hardware the project is designed for (architecture §1).
- **CPU**: 11th Gen Intel Core i7-1185G7 @ 3.00 GHz — 4 cores / 8 threads
  (2 threads per core), max 4.8 GHz.
- **RAM**: 16 GB total (16,076,832 kB). Available RAM varies with desktop load;
  the serve.sh RAM-guard reads `MemAvailable` at launch, not `MemTotal`.
- **GPU**: Intel TigerLake-LP GT2 Iris Xe (integrated only; CPU inference).
- **OS / kernel**: Fedora Linux 44 (Workstation), kernel 7.3.6.
- **Runtime for 03 runs**: Ollama 0.34.4 (`/api/chat` native `format` schema),
  and the pinned llama.cpp CPU build from upstream releases when
  `llama-server` is present (recorded per run in the predictions header).

### Notes for interpreting Gate-2 numbers

- Warm TTFT and latency are measured with the server already resident; cold
  start (process start → first token) is a separate, one-per-run measure.
- RSS is captured from `/proc/<server-pid>/status` (`VmRSS`). With a
  pre-existing daemon (Ollama) the PID is the daemon, whose RSS includes its
  own overhead; a dedicated `llama-server` PID is the cleaner reading.
- Anything touching the owner's real corpus is local-only (HANDOFF register);
  committed eval runs use the synthetic seed set only.
