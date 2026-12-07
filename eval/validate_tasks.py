#!/usr/bin/env python3
"""Validate a task file against eval/tasks.schema.json (offline, stdlib only).

Covers the JSON Schema subset tasks.schema.json actually uses: type, required,
properties, additionalProperties, enum, pattern, minLength, minItems,
uniqueItems, exclusiveMinimum, minimum, maximum, oneOf, items. Adds the two
cross-file rules a JSON Schema cannot express: ids are unique, and every
`action` task's `key` exists in whitelist.json. `--selftest` runs built-in
good/bad fixtures.
"""

import argparse
import json
import re
import sys
from pathlib import Path


def type_ok(value, tname):
    if tname == "object":
        return isinstance(value, dict)
    if tname == "array":
        return isinstance(value, list)
    if tname == "string":
        return isinstance(value, str)
    if tname == "integer":
        return isinstance(value, int) and not isinstance(value, bool)
    if tname == "number":
        return isinstance(value, (int, float)) and not isinstance(value, bool)
    if tname == "boolean":
        return isinstance(value, bool)
    if tname == "null":
        return value is None
    return True


def type_name(value):
    if isinstance(value, bool):
        return "boolean"
    if isinstance(value, int):
        return "integer"
    if isinstance(value, float):
        return "number"
    if isinstance(value, str):
        return "string"
    if isinstance(value, list):
        return "array"
    if isinstance(value, dict):
        return "object"
    if value is None:
        return "null"
    return type(value).__name__


def collect(instance, schema, path):
    errs = []
    if not isinstance(schema, dict):
        return errs
    tname = schema.get("type")
    if tname and not type_ok(instance, tname):
        return [f"{path}: expected {tname}, got {type_name(instance)}"]
    if "const" in schema and instance != schema["const"]:
        errs.append(f"{path}: {instance!r} != const {schema['const']!r}")
    if "enum" in schema and instance not in schema["enum"]:
        errs.append(f"{path}: {instance!r} not one of {schema['enum']}")
    if isinstance(instance, str):
        if "minLength" in schema and len(instance) < schema["minLength"]:
            errs.append(f"{path}: shorter than minLength {schema['minLength']}")
        if "pattern" in schema and not re.search(schema["pattern"], instance):
            errs.append(f"{path}: {instance!r} does not match {schema['pattern']!r}")
    if isinstance(instance, (int, float)) and not isinstance(instance, bool):
        if "exclusiveMinimum" in schema and not instance > schema["exclusiveMinimum"]:
            errs.append(f"{path}: {instance} not > {schema['exclusiveMinimum']}")
        if "minimum" in schema and instance < schema["minimum"]:
            errs.append(f"{path}: {instance} < {schema['minimum']}")
        if "maximum" in schema and instance > schema["maximum"]:
            errs.append(f"{path}: {instance} > {schema['maximum']}")
    if isinstance(instance, dict):
        for key in schema.get("required", []):
            if key not in instance:
                errs.append(f"{path}: missing required {key!r}")
        props = schema.get("properties", {})
        for key, value in instance.items():
            if key in props:
                errs.extend(collect(value, props[key], f"{path}.{key}"))
            elif schema.get("additionalProperties") is False:
                errs.append(f"{path}: unexpected property {key!r}")
    if isinstance(instance, list):
        if "minItems" in schema and len(instance) < schema["minItems"]:
            errs.append(f"{path}: fewer than {schema['minItems']} items")
        if schema.get("uniqueItems"):
            seen = []
            for item in instance:
                if item in seen:
                    errs.append(f"{path}: duplicate item {item!r}")
                seen.append(item)
        if "items" in schema:
            for index, item in enumerate(instance):
                errs.extend(collect(item, schema["items"], f"{path}[{index}]"))
    if "oneOf" in schema:
        matches = sum(1 for sub in schema["oneOf"] if not collect(instance, sub, path))
        if matches != 1:
            errs.append(f"{path}: matches {matches} of oneOf schemas (need exactly 1)")
    return errs


def load_jsonl(path):
    rows = []
    for lineno, line in enumerate(
        Path(path).read_text(encoding="utf-8").splitlines(), 1
    ):
        line = line.strip()
        if not line:
            continue
        try:
            rows.append((lineno, json.loads(line)))
        except json.JSONDecodeError as exc:
            raise SystemExit(f"{path}:{lineno}: invalid JSON: {exc}")
    return rows


def validate(tasks, schema, whitelist_keys=None):
    errors = []
    seen_ids = {}
    for lineno, task in tasks:
        where = f"line {lineno}"
        if isinstance(task, dict) and "id" in task:
            where = f"line {lineno} ({task['id']})"
        for err in collect(task, schema, "task"):
            errors.append(f"{where}: {err}")
        if not isinstance(task, dict):
            continue
        task_id = task.get("id")
        if isinstance(task_id, str):
            if task_id in seen_ids:
                errors.append(
                    f"{where}: duplicate id {task_id!r} (also line {seen_ids[task_id]})"
                )
            else:
                seen_ids[task_id] = lineno
        if task.get("kind") == "action" and whitelist_keys is not None:
            expect = task.get("expect")
            key = expect.get("key") if isinstance(expect, dict) else None
            if isinstance(key, str) and key not in whitelist_keys:
                errors.append(
                    f"{where}: action key {key!r} not in whitelist.json"
                )
    return errors


def selftest():
    schema = {
        "type": "object",
        "required": ["id", "kind", "expect"],
        "additionalProperties": False,
        "properties": {
            "id": {"type": "string", "pattern": "^t[0-9]{3,}$"},
            "kind": {"type": "string", "enum": ["search_parse", "action"]},
            "expect": {"type": "object"},
        },
        "oneOf": [
            {
                "properties": {
                    "kind": {"const": "search_parse"},
                    "expect": {
                        "type": "object",
                        "required": ["text"],
                        "additionalProperties": False,
                        "properties": {"text": {"type": "string"}},
                    },
                },
            },
            {
                "properties": {
                    "kind": {"const": "action"},
                    "expect": {
                        "type": "object",
                        "required": ["key", "value"],
                        "additionalProperties": False,
                        "properties": {
                            "key": {"type": "string"},
                            "value": {"type": "string"},
                        },
                    },
                },
            },
        ],
    }
    whitelist = {"org.gnome.desktop.interface color-scheme"}
    good = [
        (1, {"id": "t001", "kind": "search_parse", "expect": {"text": "pdf"}}),
        (2, {"id": "t002", "kind": "action", "expect": {
            "key": "org.gnome.desktop.interface color-scheme",
            "value": "prefer-dark"}}),
    ]
    if validate(good, schema, whitelist):
        print("selftest FAILED: good fixtures rejected")
        return 1
    bad_cases = [
        [(1, {"id": "t001", "kind": "search_parse", "expect": {}})],  # missing text
        [(1, {"id": "bad", "kind": "search_parse", "expect": {"text": "x"}})],  # id
        [(1, {"id": "t001", "kind": "action", "expect": {
            "key": "not.whitelisted", "value": "x"}})],  # whitelist
        [(1, {"id": "t001", "kind": "search_parse", "expect": {
            "text": "x", "extra": 1}})],  # additionalProperties
        [
            (1, {"id": "t001", "kind": "search_parse", "expect": {"text": "x"}}),
            (2, {"id": "t001", "kind": "search_parse", "expect": {"text": "y"}}),
        ],  # duplicate id
        [(1, {"id": "t001", "kind": "action", "expect": {"text": "x"}})],  # wrong shape
    ]
    for index, case in enumerate(bad_cases):
        if not validate(case, schema, whitelist):
            print(f"selftest FAILED: bad fixture {index} accepted")
            return 1
    print("selftest PASSED")
    return 0


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--tasks", help="task file JSONL to validate")
    parser.add_argument(
        "--schema",
        default=str(Path(__file__).with_name("tasks.schema.json")),
        help="JSON Schema (default: eval/tasks.schema.json)",
    )
    parser.add_argument(
        "--whitelist",
        default=None,
        help="whitelist.json; action keys are cross-checked against it",
    )
    parser.add_argument("--selftest", action="store_true")
    args = parser.parse_args()

    if args.selftest:
        sys.exit(selftest())
    if not args.tasks:
        parser.error("--tasks is required (or --selftest)")

    schema = json.loads(Path(args.schema).read_text(encoding="utf-8"))
    whitelist_keys = None
    if args.whitelist:
        whitelist_keys = {
            entry["key"]
            for entry in json.loads(
                Path(args.whitelist).read_text(encoding="utf-8")
            )["keys"]
        }
    tasks = load_jsonl(args.tasks)
    errors = validate(tasks, schema, whitelist_keys)
    if errors:
        print("\n".join(errors), file=sys.stderr)
        print(f"FAILED: {len(errors)} error(s) in {args.tasks}", file=sys.stderr)
        sys.exit(1)
    print(f"OK: {len(tasks)} tasks valid in {args.tasks}")


if __name__ == "__main__":
    main()
