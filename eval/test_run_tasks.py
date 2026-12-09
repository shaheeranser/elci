"""Exercise the prepared-input path without contacting a model server."""

from contextlib import redirect_stdout
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import run_tasks


class PreparedInputTest(unittest.TestCase):
    def test_prepared_input_reaches_parser_without_changing_expected_label(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            tasks, prepared, out = (root / name for name in ("tasks.jsonl", "prepared.jsonl", "out.jsonl"))
            task = {
                "id": "t001", "kind": "search_parse", "lang": "ur-Latn",
                "input": "tasveerain dikhao", "expect": {"text": "pictures"},
            }
            tasks.write_text(json.dumps(task) + "\n", encoding="utf-8")
            prepared.write_text(json.dumps({"id": "t001", "input": "tasveeren dikhao"}) + "\n", encoding="utf-8")
            args = [
                "run_tasks.py", "--tasks", str(tasks), "--prepared-inputs", str(prepared),
                "--target", "http://model.invalid", "--out", str(out),
            ]
            with (
                patch("sys.argv", args),
                patch.object(run_tasks, "server_info", return_value={}),
                patch.object(run_tasks, "http_predict", return_value={"parsed": {"text": "pictures"}}) as predict,
                redirect_stdout(io.StringIO()),
            ):
                run_tasks.main()
            sent_task = predict.call_args.args[0]
            self.assertEqual(sent_task["input"], "tasveeren dikhao")
            self.assertEqual(sent_task["expect"], task["expect"])
            self.assertEqual(json.loads(tasks.read_text(encoding="utf-8")), task)
