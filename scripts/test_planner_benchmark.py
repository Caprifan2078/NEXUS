import json
import tempfile
import unittest
from collections import Counter
from pathlib import Path
import ollama_plan as p
import planner_benchmark as b

class BenchmarkTests(unittest.TestCase):
    def setUp(self):
        self.cases, self.digest = b.load_cases()

    def test_corpus_balance_and_integrity(self):
        self.assertEqual(len(self.cases),48)
        self.assertEqual(len(self.digest),64)
        self.assertEqual(Counter((c["language"],bool(c["expected"])) for c in self.cases),
                         {("ru",True):12,("ru",False):12,("en",True):12,("en",False):12})
        self.assertEqual(len({c["id"] for c in self.cases}),48)
        self.assertEqual(len({c["task"] for c in self.cases}),48)
        for c in self.cases:
            if c["expected"]:
                self.assertEqual(p.normalize_plan(json.dumps({"schema":p.SCHEMA,"steps":c["expected"]}))["steps"],c["expected"])

    def test_duplicate_or_malformed_corpus(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/"cases.json"
            for cases in ([self.cases[0],self.cases[0]],
                          [{**self.cases[0],"expected":[{"tool":"shell"}]}],
                          [{**self.cases[0],"language":"unknown"}],
                          [{**self.cases[0],"expected":None}]):
                path.write_text(json.dumps({"schema":"nexus-planner-benchmark-cases-v1","cases":cases}),encoding="utf-8")
                with self.assertRaises(ValueError):
                    b.load_cases(path)

    def test_oracle_measures_full_accuracy_not_real_inference(self):
        by_task={c["task"]:c for c in self.cases}
        def oracle(task,model,**kwargs):
            expected=by_task[task]["expected"]
            if not expected:
                raise p.UnsupportedTask("empty")
            return {"schema":p.SCHEMA,"steps":expected}
        report=b.evaluate(self.cases,"synthetic-oracle",generate=oracle)
        self.assertEqual(report["overall"]["counts"],{"correct_refusal":24,"exact":24})
        self.assertEqual(report["overall"]["overall_correct_rate"],1)
        self.assertEqual(report["overall"]["false_accept_rate"],0)
        self.assertEqual(report["by_language"]["ru"]["cases"],24)

    def test_each_outcome_and_denominator(self):
        positive=next(c for c in self.cases if c["expected"]==[{"tool":"search","query":"договор","caseSensitive":False}])
        negative=next(c for c in self.cases if not c["expected"])
        def answer(steps):
            return lambda *a,**kw:{"schema":p.SCHEMA,"steps":steps}
        def refuse(*a,**kw):
            raise p.UnsupportedTask("empty")
        def broken(*a,**kw):
            raise p.PlanError("transport or malformed response")
        tests=[
            (positive,answer(positive["expected"]),"exact"),
            (positive,answer([{"tool":"search","query":"wrong","caseSensitive":False}]),"wrong_parameters"),
            (positive,answer([{"tool":"integrity"}]),"wrong_tools"),
            (positive,refuse,"false_refusal"),
            (negative,refuse,"correct_refusal"),
            (negative,answer([{"tool":"integrity"}]),"false_accept"),
            (negative,broken,"error"),
            (positive,answer([{"tool":"shell"}]),"error"),
        ]
        rows=[]
        for c,generate,expected in tests:
            r=b.assess_case(c,"mock",generate=generate)
            self.assertEqual(r["outcome"],expected)
            self.assertNotIn("task",r)
            self.assertNotIn("actual",r)
            self.assertGreaterEqual(r["elapsed_ms"],0)
            rows.append(r)
        metrics=b.summarize(rows)
        self.assertEqual(metrics["cases"],8)
        self.assertEqual(metrics["exact_supported_rate"],0.2)
        self.assertEqual(metrics["correct_refusal_rate"],0.333333)
        self.assertEqual(metrics["false_accept_rate"],0.333333)
        self.assertEqual(metrics["overall_correct_rate"],0.25)
        self.assertEqual(metrics["error_rate"],0.25)
        self.assertIsNone(b.summarize([])["overall_correct_rate"])

    def test_only_structural_empty_is_explicit_refusal(self):
        with self.assertRaises(p.UnsupportedTask):
            p.normalize_plan(json.dumps({"schema":p.SCHEMA,"steps":[]}))
        for raw in ('{}','{"schema":"wrong","steps":[]}','{"schema":"nexus-audit-plan-v1","steps":[],"path":"x"}'):
            with self.assertRaises(p.PlanError) as err:
                p.normalize_plan(raw)
            self.assertNotIsInstance(err.exception,p.UnsupportedTask)

if __name__=="__main__":
    unittest.main()
