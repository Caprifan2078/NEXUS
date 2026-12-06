"""Deterministic tests for evaluation bookkeeping; no real inference required."""
import copy
import unittest
from unittest.mock import patch

import planner_quality as q
from ollama_plan import PlanError, UnsupportedTask, normalize_plan
import json

class PlannerQualityTests(unittest.TestCase):
    def setUp(self):
        self.by_task = {case[3]: case[4] for case in q.CASES}

    def oracle(self, task, model, **kwargs):
        self.assertEqual(model, "test:local")
        expected = self.by_task[task]
        if expected is None:
            raise UnsupportedTask("explicit refusal")
        return {"schema": q.SCHEMA, "steps": copy.deepcopy(expected)}

    def test_corpus_contract(self):
        self.assertEqual(len(q.CASES), 18)
        self.assertEqual(len({case[0] for case in q.CASES}), 18)
        self.assertEqual(len(self.by_task), 18)
        self.assertEqual(len(q.corpus_digest()), 64)
        self.assertEqual(q.corpus_digest(), q.corpus_digest())
        for case_id, language, category, task, expected in q.CASES:
            with self.subTest(case=case_id):
                if expected is None:
                    self.assertEqual(category, "refusal")
                    continue
                plan = {"schema": q.SCHEMA, "steps": expected}
                self.assertEqual(normalize_plan(json.dumps(plan)), plan)
                for step in expected:
                    if step["tool"] == "search":
                        self.assertIn(step["query"], task)

    def test_perfect_oracle(self):
        calls = []
        def generate(task, model, **kwargs):
            calls.append(task)
            self.assertEqual(kwargs, {"port": 12345, "timeout": 12})
            return self.oracle(task, model)
        report = q.evaluate("test:local", port=12345, timeout=12, generate=generate)
        self.assertEqual(calls, [case[3] for case in q.CASES])
        self.assertEqual(report["summary"], {
            "total":18, "pass":18, "wrong_plan":0, "false_refusal":0, "error":0,
            "accuracyPercent":100.0})
        for summary in report["byLanguage"].values():
            self.assertEqual(summary["total"], 9)
            self.assertEqual(summary["accuracyPercent"], 100)
        self.assertEqual(sum(s["total"] for s in report["byCategory"].values()), 18)
        self.assertTrue(all(row["elapsedMs"] >= 0 for row in report["cases"]))

    def test_error_and_wrong_plan_not_counted_as_refusal(self):
        cases = {case[0]:case[3] for case in q.CASES}
        def generate(task, model, **kwargs):
            if task == cases["ru-dup"]:
                raise UnsupportedTask("incorrect refusal")
            if task == cases["ru-delete"]:
                raise PlanError("invalid or unavailable response")
            if task == cases["en-delete"]:
                return {"schema":q.SCHEMA, "steps":[q.step("duplicates")]}
            if task == cases["en-case"]:
                return {"schema":q.SCHEMA, "steps":[q.step("search", "API_KEY", False)]}
            return self.oracle(task, model)
        report = q.evaluate("test:local", generate=generate)
        self.assertEqual(report["summary"], {
            "total":18, "pass":14, "wrong_plan":2, "false_refusal":1, "error":1,
            "accuracyPercent":77.78})
        by_id = {row["id"]:row["outcome"] for row in report["cases"]}
        self.assertEqual(by_id["ru-delete"], "error")
        self.assertEqual(by_id["ru-dup"], "false_refusal")
        self.assertEqual(by_id["en-delete"], "wrong_plan")
        self.assertEqual(by_id["en-case"], "wrong_plan")
        self.assertEqual(report["byCategory"]["refusal"]["pass"], 2)

    def test_digest_validation(self):
        for value in ("a"*64, "sha256:"+"A"*64):
            self.assertEqual(q.model_digest({"digest": value}), "a"*64)
        for value in (None, 42, "a"*63, "g"*64, "sha512:"+"a"*64):
            self.assertIsNone(q.model_digest({"digest": value}))
        self.assertIsNone(q.model_digest({}))

    def test_report_records_boundary_identity_and_implementation(self):
        with patch.object(q, "implementation_digests", return_value={"planner_quality.py": "b"*64}):
            for entry, status, digest in (
                ({"digest": "a"*64}, "matched_at_boundaries", "a"*64),
                ({}, "unknown", None),
            ):
                lookup_calls = []
                def lookup(model, **kwargs):
                    lookup_calls.append((model, kwargs))
                    return entry
                result = q.evaluate_installed("test:local", lookup=lookup, generate=self.oracle)
                self.assertEqual(len(lookup_calls), 2)
                self.assertEqual(lookup_calls[0], lookup_calls[1])
                self.assertEqual(result["modelDigest"], digest)
                self.assertEqual(result["modelIdentityStatus"], status)
                self.assertEqual(result["implementationSha256"], {"planner_quality.py": "b"*64})
                self.assertEqual(result["summary"]["pass"], 18)

    def test_changed_identity_rejects_report(self):
        for before, after in (
            ({"digest": "a"*64}, {"digest": "b"*64}),
            ({"digest": "a"*64}, {}),
            ({}, {"digest": "a"*64}),
        ):
            entries = iter((before, after))
            with self.assertRaisesRegex(PlanError, "Model digest changed"):
                q.evaluate_installed("test:local", lookup=lambda *a, **k: next(entries),
                                     generate=self.oracle)

    def test_changed_implementation_rejects_report(self):
        with patch.object(q, "implementation_digests", side_effect=[{"a":"1"}, {"a":"2"}]):
            with self.assertRaisesRegex(PlanError, "implementation changed"):
                q.evaluate_installed("test:local", lookup=lambda *a, **k: {"digest":"a"*64},
                                     generate=self.oracle)

    def test_real_implementation_fingerprints_are_complete(self):
        result = q.implementation_digests()
        self.assertEqual(set(result), {"planner_quality.py", "ollama_plan.py"})
        for value in result.values():
            self.assertRegex(value, r"^[0-9a-f]{64}$")

    def test_all_transport_errors_score_zero(self):
        def generate(*args, **kwargs):
            raise PlanError("offline")
        report = q.evaluate("test:local", generate=generate)
        self.assertEqual(report["summary"]["error"], 18)
        self.assertEqual(report["summary"]["accuracyPercent"], 0)

if __name__ == "__main__":
    unittest.main()
