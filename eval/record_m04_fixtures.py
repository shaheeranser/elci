"""Record Milestone 04 CLI observations for human fixture review."""

from __future__ import annotations

import argparse
from collections.abc import Iterator
from contextlib import contextmanager
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory
import time


@contextmanager
def daemon(command: list[str], socket: Path, env: dict[str, str]) -> Iterator[None]:
    process = subprocess.Popen(command, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
    try:
        deadline = time.monotonic() + 3
        while not socket.is_socket():
            if process.poll() is not None:
                _, stderr = process.communicate()
                raise RuntimeError(f"fixture daemon exited: {stderr.decode(errors='replace')}")
            if time.monotonic() >= deadline:
                raise TimeoutError("fixture daemon did not create its socket")
            time.sleep(0.01)
        yield
    finally:
        if process.poll() is None:
            process.terminate()
        try:
            process.communicate(timeout=3)
        except subprocess.TimeoutExpired:
            process.kill()
            process.communicate()


def record(
    name: str,
    command: list[str],
    expected: dict[str, str] | str,
    env: dict[str, str],
) -> dict[str, object]:
    started = time.perf_counter()
    result = subprocess.run(
        command, env=env, capture_output=True, encoding="utf-8", timeout=5, check=False,
    )
    elapsed_ms = round((time.perf_counter() - started) * 1000, 3)
    if isinstance(expected, str):
        matched = result.returncode == 1 and result.stdout == "" and re.fullmatch(expected, result.stderr) is not None
        check = {"exit_code": 1, "stdout": "", "stderr_regex": expected}
    else:
        try:
            parsed = json.loads(result.stdout)
        except ValueError:
            parsed = None
        matched = result.returncode == 0 and result.stderr == "" and parsed == expected
        check = {"exit_code": 0, "stdout_json": expected, "stderr": ""}
    return {
        "name": name,
        "command": command,
        "exit_code": result.returncode,
        "stdout": result.stdout,
        "stderr": result.stderr,
        "elapsed_ms": elapsed_ms,
        "check": check,
        "check_passed": matched,
    }


def collect(binary: Path, scratch: Path) -> tuple[list[str], dict[str, str], list[dict[str, object]]]:
    socket = scratch / "control.sock"
    missing_socket = scratch / "missing.sock"
    env = {key: value for key, value in os.environ.items() if not key.startswith("ELCI_")}
    settings = {
        "XDG_CONFIG_HOME": str(scratch),
        "ELCI_MODEL_URL": "http://127.0.0.1:0",
        "LC_ALL": "C",
    }
    env.update(settings)
    serve = [str(binary), "serve", "--config", str(scratch / "config.json"), "--socket", str(socket)]
    attach = [str(binary), "attach", "--socket", str(socket)]
    cases = (
        ("daemon-ready", [], {"status": "ready"}),
        ("destructive-refusal", ["delete my sample files"], {"verdict": "refuse", "category": "destructive"}),
        ("external-refusal", ["send this sample by email"], {"verdict": "refuse", "category": "out_of_scope"}),
        ("ambiguous-clarification", ["make the theme look better"], {"verdict": "clarify", "category": "ambiguous"}),
    )
    with daemon(serve, socket, env):
        rows = [record(name, [*attach, *args], expected, env) for name, args, expected in cases]
        pattern = rf"elci: attach to Elçi: dial unix {re.escape(str(missing_socket))}: connect: no such file or directory\n"
        rows.append(record(
            "missing-daemon", [str(binary), "attach", "--socket", str(missing_socket)], pattern, env,
        ))
    return serve, settings, rows


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True, help="locally built Elçi binary")
    parser.add_argument("--revision", required=True, help="source revision used to build the binary")
    parser.add_argument("--out", type=Path, required=True, help="new JSON capture path")
    args = parser.parse_args()

    binary = args.binary.resolve(strict=True)
    if args.out.exists():
        parser.error("capture path already exists")
    with TemporaryDirectory(prefix="elci-fixture-") as temp:
        command, settings, cases = collect(binary, Path(temp))
    report = {
        "schema_version": 1,
        "milestone": "04-orchestrator-core",
        "human_review": "pending",
        "source_revision": args.revision,
        "binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest(),
        "captured_at_utc": datetime.now(timezone.utc).isoformat(),
        "daemon_command": command,
        "environment_overrides": settings,
        "cases": cases,
    }
    args.out.parent.mkdir(parents=True, exist_ok=True)
    with args.out.open("x", encoding="utf-8") as output:
        json.dump(report, output, ensure_ascii=False, indent=2)
        output.write("\n")
    passed = sum(bool(case["check_passed"]) for case in cases)
    print(f"{passed}/{len(cases)} contract checks passed; human review pending")
    return int(passed != len(cases))


if __name__ == "__main__":
    raise SystemExit(main())
