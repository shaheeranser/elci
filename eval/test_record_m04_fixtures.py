"""Check matches against the approved CLI baseline without starting Elçi."""

import json
from pathlib import Path
import subprocess
import unittest

from record_m04_fixtures import matches_check


FIXTURES = json.loads((Path(__file__).parent / "testdata" / "m04-cli-approved.json").read_text(encoding="utf-8"))
CASES = {case["name"]: case["check"] for case in FIXTURES["cases"]}


class ApprovedCliTest(unittest.TestCase):
    def test_readiness_checks_structure_and_empty_stderr(self):
        socket = Path("/synthetic/control.sock")
        expect = CASES["daemon-ready"]
        self.assertTrue(matches_check(subprocess.CompletedProcess([], 0, '{ "status": "ready" }\n', ""), expect, socket))
        self.assertFalse(matches_check(subprocess.CompletedProcess([], 0, '{"status":"ready"}\n', "unexpected"), expect, socket))
        self.assertFalse(matches_check(subprocess.CompletedProcess([], 0, '{"status":"wrong"}\n', ""), expect, socket))

    def test_missing_socket_pattern_matches_only_the_current_path_and_exit(self):
        socket = Path("/synthetic/fixture+42/missing.sock")
        expect = CASES["missing-daemon"]
        error = f"elci: attach to Elçi: dial unix {socket}: connect: no such file or directory\n"
        self.assertTrue(matches_check(subprocess.CompletedProcess([], 1, "", error), expect, socket))
        self.assertFalse(matches_check(subprocess.CompletedProcess([], 0, "", error), expect, socket))
        altered = error.replace("fixture+42", "fixture42")
        self.assertFalse(matches_check(subprocess.CompletedProcess([], 1, "", altered), expect, socket))
