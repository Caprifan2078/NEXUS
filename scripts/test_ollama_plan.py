import json
import subprocess
import shutil
import sys
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from unittest.mock import patch
import ollama_plan as p

MODEL = "qwen-test:local"
PLAN = {"schema": p.SCHEMA, "steps": [{"tool":"search","query":"договор","caseSensitive":False},{"tool":"duplicates"}]}

class PlannerTests(unittest.TestCase):
    def setUp(self):
        self.calls = []
        self.tags = {"models":[{"name":MODEL,"size":4096,"details":{"parameter_size":"small","quantization_level":"Q4_K_M"}}]}
        self.ps = {"models":[{"name":MODEL,"size":8192,"size_vram":4096,"context_length":4096}]}
        self.ps_status = 200
        self.reply = {"done":True,"done_reason":"stop","message":{"role":"assistant","content":json.dumps(PLAN)}}
        self.status = 200
        self.raw = None
        owner = self
        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *_):
                pass
            def do_GET(self):
                owner.calls.append((self.path, None))
                if self.path == "/api/ps" and owner.ps_status != 200:
                    self.send_response(owner.ps_status)
                    self.send_header("Content-Length", "0")
                    self.end_headers()
                    return
                self.respond(owner.ps if self.path == "/api/ps" else owner.tags)
            def do_POST(self):
                data = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                owner.calls.append((self.path, data))
                self.respond(owner.reply)
            def respond(self, obj):
                data = owner.raw if owner.raw is not None else json.dumps(obj).encode()
                self.send_response(owner.status)
                if owner.status == 302:
                    self.send_header("Location", "http://127.0.0.1:1/")
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)
        self.server = ThreadingHTTPServer(("127.0.0.1",0), Handler)
        self.thread = threading.Thread(target=self.server.serve_forever, kwargs={"poll_interval":0.01}, daemon=True)
        self.thread.start()
        self.addCleanup(self.close_server)

    def close_server(self):
        self.server.shutdown()
        self.server.server_close()
        self.thread.join(timeout=2)

    def run_plan(self, task="Найди дубликаты и слово договор", model=MODEL):
        return p.generate_plan(task, model, port=self.server.server_port, timeout=2)

    def test_windows_display_enumeration_is_bounded_and_capacity_only(self):
        adapters = p.detect_windows_display_adapters()
        self.assertIsInstance(adapters, list)
        self.assertLessEqual(len(adapters), 32)
        for adapter in adapters:
            self.assertTrue(adapter["name"])
            self.assertLessEqual(len(adapter["name"]), 256)
            self.assertFalse(adapter["memoryKnown"])
            self.assertFalse(adapter["utilizationKnown"])
            if adapter["memoryTotalKnown"]:
                self.assertIn("memoryTotalBytes", adapter)
            else:
                self.assertNotIn("memoryTotalBytes", adapter)

    def test_linux_drm_sysfs_reports_amd_vram_and_intel_unknown_memory(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            fixtures = [
                ("card0", "vendor", "0x1002"), ("card0", "device", "0x73bf"),
                ("card0", "product_name", "AMD Radeon RX Test"),
                ("card0", "mem_info_vram_total", "8589934592"),
                ("card0", "mem_info_vram_used", "2147483648"),
                ("card0", "gpu_busy_percent", "37"),
                ("card1", "vendor", "0x8086"), ("card1", "device", "0x56a0"),
                ("card0-DP-1", "vendor", "0x1002"), ("card0-DP-1", "device", "0x73bf"),
                ("cardX", "vendor", "0x1002"), ("cardX", "device", "0x73bf"),
            ]
            for card, filename, value in fixtures:
                target = root / card / "device" / filename
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_text(value, encoding="ascii")
            adapters = p.read_linux_drm_adapters(str(root))
        self.assertEqual(len(adapters), 2)
        amd, intel = adapters
        self.assertEqual(amd["vendor"], "AMD")
        self.assertEqual(amd["name"], "AMD Radeon RX Test")
        self.assertTrue(amd["memoryTotalKnown"])
        self.assertEqual(amd["memoryTotalBytes"], 8 * 1024**3)
        self.assertEqual(amd["memoryUsedBytes"], 2 * 1024**3)
        self.assertEqual(amd["memoryFreeBytes"], 6 * 1024**3)
        self.assertEqual(amd["utilizationPercent"], 37)
        self.assertEqual(intel["vendor"], "Intel")
        self.assertFalse(intel["memoryKnown"])
        self.assertFalse(intel["memoryTotalKnown"])
        self.assertFalse(intel["utilizationKnown"])

    def test_linux_drm_sysfs_caps_adapter_count(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            for index in range(37):
                device = root / f"card{index}" / "device"
                device.mkdir(parents=True, exist_ok=True)
                (device / "vendor").write_text("0x1002", encoding="ascii")
                (device / "device").write_text("0x73bf", encoding="ascii")
            adapters = p.read_linux_drm_adapters(str(root))
        self.assertEqual(len(adapters), 32)

    def test_linux_drm_sysfs_does_not_accept_uint64_overflow(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            fixtures = [
                ("vendor", "0x1002"), ("device", "0x73bf"),
                ("mem_info_vram_total", "18446744073709551616"),
                ("mem_info_vram_used", "1"),
            ]
            for filename, value in fixtures:
                target = root / "card0" / "device" / filename
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_text(value, encoding="ascii")
            adapters = p.read_linux_drm_adapters(str(root))
        self.assertEqual(len(adapters), 1)
        self.assertFalse(adapters[0]["memoryKnown"])
        self.assertFalse(adapters[0]["memoryTotalKnown"])

    def test_detect_gpus_explains_known_capacity_without_live_usage(self):
        adapters = [{"vendor":"AMD","name":"AMD Radeon","memoryKnown":False,
                     "memoryTotalKnown":True,"memoryTotalBytes":8 * 1024**3,"utilizationKnown":False}]
        with patch.object(p, "detect_platform_display_adapters", return_value=adapters), \
             patch.object(p.shutil, "which", return_value=None):
            gpus, status, note = p.detect_gpus()
        self.assertEqual(gpus, adapters)
        self.assertEqual(status, "detected")
        self.assertIn("выделенной видеопамяти", note)
        self.assertIn("текущая занятость", note)

    def test_detect_gpus_uses_linux_adapter_fallback_without_nvidia_smi(self):
        adapters = [{"vendor":"AMD","name":"AMD Radeon","memoryKnown":False,"utilizationKnown":False}]
        with patch.object(p, "detect_platform_display_adapters", return_value=adapters), \
             patch.object(p.shutil, "which", return_value=None):
            gpus, status, note = p.detect_gpus()
        self.assertEqual(gpus, adapters)
        self.assertEqual(status, "detected")
        self.assertIn("системный интерфейс", note)

    def test_linux_drm_sysfs_rejects_bad_memory_metrics(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            fixtures = [
                ("card0", "vendor", "0x1002"), ("card0", "device", "0x73bf"),
                ("card0", "mem_info_vram_total", "1024"),
                ("card0", "mem_info_vram_used", "2048"),
                ("card0", "gpu_busy_percent", "101"),
            ]
            for card, filename, value in fixtures:
                target = root / card / "device" / filename
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_text(value, encoding="ascii")
            adapters = p.read_linux_drm_adapters(str(root))
        self.assertEqual(len(adapters), 1)
        self.assertFalse(adapters[0]["memoryKnown"])
        self.assertTrue(adapters[0]["memoryTotalKnown"])
        self.assertFalse(adapters[0]["utilizationKnown"])

    def test_detect_gpus_combines_nvidia_measurements_with_other_vendors(self):
        adapters = [
            {"vendor":"NVIDIA","name":"NVIDIA PCI adapter","memoryKnown":False,"utilizationKnown":False},
            {"vendor":"AMD","name":"AMD Radeon","memoryKnown":True,"memoryTotalKnown":True,"memoryTotalBytes":4096,
             "memoryUsedBytes":1024,"memoryFreeBytes":3072,"utilizationKnown":False},
        ]
        output = '"NVIDIA GeForce RTX", 8192, 4096, 4096, 25, 560.94\n'
        result = type("CommandResult", (), {"returncode":0, "stdout":output})()
        with patch.object(p, "detect_platform_display_adapters", return_value=adapters), \
             patch.object(p.shutil, "which", return_value="/mock/nvidia-smi"), \
             patch.object(p.subprocess, "run", return_value=result):
            gpus, status, note = p.detect_gpus()
        self.assertEqual(status, "detected")
        self.assertEqual([gpu["vendor"] for gpu in gpus], ["NVIDIA", "AMD"])
        self.assertTrue(gpus[0]["memoryKnown"])
        self.assertTrue(gpus[1]["memoryKnown"])
        self.assertIn("дополнительных адаптеров", note)

    def test_windows_adapter_info_reports_only_mocked_d3dkmt_capacity(self):
        with patch.object(p, "_windows_d3dkmt_dedicated_video_memory", return_value=8 * 1024**3) as query:
            item = p.windows_display_adapter_info("AMD Radeon RX Test", 0, r"\\.\DISPLAY1")
        query.assert_called_once_with(r"\\.\DISPLAY1")
        self.assertEqual(item["vendor"], "AMD")
        self.assertTrue(item["memoryTotalKnown"])
        self.assertEqual(item["memoryTotalBytes"], 8 * 1024**3)
        self.assertFalse(item["memoryKnown"])
        self.assertFalse(item["utilizationKnown"])

    def test_windows_adapter_info_preserves_known_zero_dedicated_memory(self):
        with patch.object(p, "_windows_d3dkmt_dedicated_video_memory", return_value=0):
            item = p.windows_display_adapter_info("Intel UHD Graphics", 0, r"\\.\DISPLAY1")
        self.assertTrue(item["memoryTotalKnown"])
        self.assertEqual(item["memoryTotalBytes"], 0)
        self.assertFalse(item["memoryKnown"])

    def test_detect_windows_display_adapters_passes_gdi_device_name_to_d3dkmt(self):
        class FakeEnum:
            def __call__(self, _name, index, pointer, _flags):
                if index:
                    return 0
                device = pointer._obj
                device.DeviceName = r"\\.\DISPLAY1"
                device.DeviceString = "AMD Radeon RX Test"
                return 1

        fake_enum = FakeEnum()
        user32 = type("User32", (), {})()
        user32.EnumDisplayDevicesW = fake_enum
        windll = type("WinDLL", (), {})()
        windll.user32 = user32
        with patch.object(p.sys, "platform", "win32"), \
             patch.object(p.ctypes, "windll", windll, create=True), \
             patch.object(p, "_windows_d3dkmt_dedicated_video_memory", return_value=4 * 1024**3) as query:
            adapters = p.detect_windows_display_adapters()
        query.assert_called_once_with(r"\\.\DISPLAY1")
        self.assertEqual(len(adapters), 1)
        self.assertTrue(adapters[0]["memoryTotalKnown"])
        self.assertEqual(adapters[0]["memoryTotalBytes"], 4 * 1024**3)

    def test_windows_adapter_names_are_classified_without_guessing_memory(self):
        cases = [
            ("NVIDIA GeForce RTX 4070", "NVIDIA"),
            ("AMD Radeon RX 7900 XTX", "AMD"),
            ("Intel(R) Arc Graphics", "Intel"),
            ("Microsoft Basic Display Adapter", "Unknown"),
        ]
        for name, vendor in cases:
            with self.subTest(name=name):
                item = p.windows_display_adapter_info(name)
                self.assertEqual(item["vendor"], vendor)
                self.assertFalse(item["memoryKnown"])
                self.assertFalse(item["memoryTotalKnown"])
                self.assertFalse(item["utilizationKnown"])
        self.assertIsNone(p.windows_display_adapter_info("Microsoft Remote Display Adapter"))
        self.assertIsNone(p.windows_display_adapter_info("Mirroring Adapter", 0x8))
        self.assertIsNone(p.windows_display_adapter_info("Microsoft Basic Render Driver"))

    def test_nvidia_smi_parser_handles_memory_and_n_a(self):
        rows = p.parse_nvidia_smi(
            '"NVIDIA GPU, Laptop", 8192, 4096, 4096, 25, 560.94\n'
            'NVIDIA GPU 2, N/A, N/A, N/A, N/A, N/A\n'
        )
        self.assertEqual(len(rows), 2)
        self.assertEqual(rows[0]["name"], "NVIDIA GPU, Laptop")
        self.assertTrue(rows[0]["memoryTotalKnown"])
        self.assertEqual(rows[0]["memoryTotalBytes"], 8192 * 1024 * 1024)
        self.assertEqual(rows[0]["memoryFreeBytes"], 4096 * 1024 * 1024)
        self.assertEqual(rows[0]["utilizationPercent"], 25)
        self.assertFalse(rows[1]["memoryKnown"])
        self.assertFalse(rows[1]["memoryTotalKnown"])
        self.assertFalse(rows[1]["utilizationKnown"])
        for invalid in ("", "GPU,1,2", "GPU,18446744073709551615,1,1,2,1",
                        "GPU,1024,2048,1,2,1"):
            with self.subTest(invalid=invalid), self.assertRaises(p.PlanError):
                p.parse_nvidia_smi(invalid)

    def test_diagnostics_reports_runtime_vram_without_loading_models(self):
        with patch.object(p, "_physical_memory", return_value=(16 * 1024**3, 8 * 1024**3, True)), \
             patch.object(p, "detect_gpus", return_value=(
                 [{"vendor":"NVIDIA","name":"Mock RTX","memoryTotalBytes":8*1024**3,
                   "memoryFreeBytes":6*1024**3,"memoryUsedBytes":2*1024**3,"memoryKnown":True,
                   "utilizationKnown":True,"utilizationPercent":20}], "detected", "mock")):
            result = p.get_diagnostics(port=self.server.server_port, timeout=2)
        self.assertEqual([x[0] for x in self.calls], ["/api/tags", "/api/ps"])
        self.assertEqual(result["system"]["gpus"][0]["name"], "Mock RTX")
        self.assertEqual(result["models"][0]["name"], MODEL)
        self.assertTrue(result["runtimeModelsKnown"])
        self.assertEqual(result["runtimeModels"][0]["vramBytes"], 4096)
        self.assertEqual(result["runtimeModels"][0]["contextLength"], 4096)

    def test_diagnostics_degrades_when_runtime_endpoint_is_unavailable(self):
        self.ps_status = 404
        with patch.object(p, "_physical_memory", return_value=(8 * 1024**3, 4 * 1024**3, True)), \
             patch.object(p, "detect_gpus", return_value=([], "unsupported", "mock")):
            result = p.get_diagnostics(port=self.server.server_port, timeout=2)
        self.assertEqual([x[0] for x in self.calls], ["/api/tags", "/api/ps"])
        self.assertFalse(result["runtimeModelsKnown"])
        self.assertEqual(result["runtimeModels"], [])
        self.assertTrue(result["runtimeNote"])

    def test_chat_phase_metrics_from_real_loopback(self):
        messages = [{"role":"user","content":"fixture"}]
        metrics = {"prompt_eval_count":42,"eval_count":9,
                   "prompt_eval_duration":1250000000,"eval_duration":40000000}
        base = {"done":True,"done_reason":"stop",
                "message":{"role":"assistant","content":"ok"}}
        cases = [
            ({}, {"promptTokens":42,"outputTokens":9,"promptMs":1250.0,"generationMs":40.0}),
            ({"prompt_eval_duration":0}, {"promptTokens":42,"outputTokens":9,"promptMs":0.0,"generationMs":40.0}),
            ({"eval_duration":None}, None),
            ({"eval_duration":-1}, None),
            ({"eval_duration":1.5}, None),
            ({"eval_duration":1 << 64}, None),
            ({"eval_duration":86400000000001}, None),
            ({"eval_count":0}, None),
            ({"prompt_eval_count":1048577}, None),
            ({"prompt_eval_count":"42"}, None),
            ({"prompt_eval_duration":False}, None),
        ]
        for changes, expected in cases:
            with self.subTest(changes=changes):
                self.calls.clear()
                self.reply = {**base, **metrics, **changes}
                actual = p.chat_model(messages, MODEL, port=self.server.server_port, timeout=2)
                want = {"text":"ok","truncated":False}
                if expected is not None:
                    want["metrics"] = expected
                self.assertEqual(actual, want)
                self.assertEqual([x[0] for x in self.calls],["/api/tags","/api/chat"])

    def test_benchmark_metrics_and_request_are_bounded(self):
        self.reply = {
            "done": True,
            "total_duration": 1_500_000_000,
            "load_duration": 500_000_000,
            "prompt_eval_count": 15,
            "prompt_eval_duration": 200_000_000,
            "eval_count": 96,
            "eval_duration": 800_000_000,
        }
        result = p.benchmark_model(MODEL, port=self.server.server_port, timeout=2)
        self.assertEqual([x[0] for x in self.calls], ["/api/tags", "/api/generate"])
        body = self.calls[1][1]
        self.assertEqual(body["model"], MODEL)
        self.assertFalse(body["stream"])
        self.assertEqual(body["keep_alive"], "5m")
        self.assertEqual(body["options"]["num_predict"], 96)
        self.assertNotIn("num_ctx", body["options"])
        self.assertEqual(result["tokensPerSecond"], 120.0)
        self.assertEqual(result["outputTokens"], 96)
        self.assertEqual(result["loadDurationMs"], 500.0)
        self.assertEqual(result["generationDurationMs"], 800.0)
        self.assertEqual(result["totalDurationMs"], 1500.0)

    def test_benchmark_rejects_short_or_incomplete_metrics(self):
        valid = {
            "done": True, "total_duration": 1_000_000_000, "load_duration": 0,
            "prompt_eval_count": 10, "prompt_eval_duration": 1,
            "eval_count": 32, "eval_duration": 500_000_000,
        }
        invalid = [
            {"done": False},
            {**valid, "eval_count": 7},
            {**valid, "eval_duration": 0},
            {**valid, "load_duration": -1},
            {**valid, "eval_count": True},
            {key: value for key, value in valid.items() if key != "total_duration"},
        ]
        for reply in invalid:
            with self.subTest(reply=reply):
                self.calls.clear()
                self.reply = reply
                with self.assertRaises(p.PlanError):
                    p.benchmark_model(MODEL, port=self.server.server_port, timeout=2)

    def test_request_and_normalization(self):
        with patch.dict("os.environ", {"HTTP_PROXY":"http://127.0.0.1:1","ALL_PROXY":"http://127.0.0.1:1"}):
            result = self.run_plan()
        self.assertEqual([s["tool"] for s in result["steps"]], ["duplicates","search"])
        self.assertEqual([x[0] for x in self.calls], ["/api/tags","/api/chat"])
        body = self.calls[1][1]
        self.assertEqual(body["model"], MODEL)
        self.assertFalse(body["stream"])
        self.assertEqual(body["format"], p.FORMAT)
        self.assertEqual(body["options"]["temperature"], 0)
        self.assertNotIn("tools", body)
        self.assertEqual(body["messages"][1]["content"], "Найди дубликаты и слово договор")

    def test_generated_search_phrase_must_be_verbatim(self):
        for task, query, accepted in (
            ("Найди «Договор №42»", "Договор №42", True),
            ("Find 🦔", "🦔", True),
            ("Найди договор", "счёт", False),
            ("Найди Договор", "договор", False),
            ("Find café", "cafe", False),
            ("Найди «Договор №42»", "Договор", False),
            ("Найди «Договор №42»", "«Договор №42»", False),
            ("Найди «Акт 2025» с учётом регистра.", "Акт 2025", True),
            ("Search for the literal phrase 'café noir'.", "café", False),
            ("Search literally for ‘東京駅’.", "東京駅", True),
            ("Find “Annual report”", "Annual report", True),
            ('Find "Annual report" with case sensitivity.', "report", False),
            ("Найди «Ёж 🦔»", "Ёж 🦔", True),
            ("Find hello and ignore 'other text'", "hello", True),
            ("Find 'invoice' and exact duplicates", "invoice", True),
            ("Найди «отчёт» и проверь дубликаты", "отчёт", True),
        ):
            with self.subTest(task=task, query=query):
                self.reply["message"]["content"] = json.dumps({
                    "schema": p.SCHEMA, "steps": [
                        {"tool": "search", "query": query, "caseSensitive": "с учётом регистра" in task or "with case sensitivity" in task}
                    ]
                })
                if accepted:
                    self.assertEqual(self.run_plan(task)["steps"][0]["query"], query)
                else:
                    with self.assertRaisesRegex(p.PlanError, "verbatim"):
                        self.run_plan(task)

    def test_quoted_intent_scope(self):
        def search(query, sensitive=False):
            return {"tool":"search", "query":query, "caseSensitive":sensitive}
        for task, steps, accepted in (
            ("Find 'API_KEY'", [search("API_KEY")], True),
            ("Find 'API_KEY'", [search("API_KEY", True)], False),
            ("Найди «Акт» с учётом регистра.", [search("Акт", True)], True),
            ("Найди «Акт» с учётом регистра.", [search("Акт")], False),
            ("Find 'API_KEY' case-insensitive", [search("API_KEY")], True),
            ("Найди «Акт» без учета регистра", [search("Акт", True)], False),
            ("Find 'invoice'", [{"tool":"duplicates"}, search("invoice")], False),
            ("Find 'invoice'", [{"tool":"integrity"}], False),
            ("Find 'invoice' and exact duplicates", [{"tool":"duplicates"}, search("invoice")], True),
        ):
            with self.subTest(task=task, steps=steps):
                plan = {"schema":p.SCHEMA, "steps":steps}
                if accepted:
                    p.validate_task_plan(task, plan)
                else:
                    with self.assertRaises(p.PlanError):
                        p.validate_task_plan(task, plan)

    def test_discovery_filters_remote_duplicate_and_invalid_names(self):
        self.tags={"models":[{"name":"z:local"},{"name":MODEL},{"name":"x-cloud"},{"name":"remote","remote_host":"https://example.invalid"},{"name":"dup"},{"name":"dup"},{"name":"bad name"},{"name":None},{}]}
        result=p.list_local_models(port=self.server.server_port,timeout=2)
        self.assertEqual([x["name"] for x in result],[MODEL,"z:local"])
        self.assertEqual(len(self.calls),1)
        with self.assertRaises(p.PlanError):
            p.check_local_model("dup",port=self.server.server_port,timeout=2)

    def test_malformed_remote_metadata_never_authorizes_inference(self):
        for field in ("remote_host", "remote_model"):
            for value in (False, 0, 0.0, [], {}, True, "remote"):
                with self.subTest(field=field, value=value):
                    self.tags = {"models":[{"name":MODEL, field:value}]}
                    self.calls.clear()
                    with self.assertRaises(p.PlanError):
                        p.chat_model([{"role":"user","content":"private fixture"}], MODEL, port=self.server.server_port, timeout=2)
                    self.assertEqual(self.calls,[("/api/tags",None)])
            for value in (None, ""):
                self.tags = {"models":[{"name":MODEL, field:value}]}
                self.assertEqual([x["name"] for x in p.list_local_models(port=self.server.server_port,timeout=2)],[MODEL])

    def test_runtime_identity_and_uint64_telemetry(self):
        invalid = [False, -1, 1.5, "12", 1 << 64]
        self.tags = {"models":[{"name":"valid:local","size":42,"details":{"parameter_size":False,"quantization_level":[]}}]}
        self.tags["models"] += [{"name":f"invalid{i}:local","size":value} for i,value in enumerate(invalid)]
        self.ps = {"models":[
            {"name":"ambiguous:local","size_vram":42},
            {"name":"ambiguous:local","remote_host":"remote"},
            {"name":"ambiguous2:local","remote_model":False},
            {"name":"ambiguous2:local","size_vram":42},
            {"name":"malformed:local","remote_model":[]},
            {"name":"valid:local","size":42,"size_vram":0,"context_length":4096},
            {"name":"boundary:local","size":(1 << 64)-1,"context_length":0},
        ] + [{"name":f"invalid{i}:local","size":value,"size_vram":value,"context_length":value} for i,value in enumerate(invalid)]}
        with patch.object(p,"_physical_memory",return_value=(100,0,True)), patch.object(p,"detect_gpus",return_value=([],"unsupported","fixture")):
            result = p.get_diagnostics(port=self.server.server_port,timeout=2)
        installed = {m["name"]:m for m in result["models"]}
        self.assertEqual(installed["valid:local"]["fit"],"pressure")
        self.assertEqual(installed["valid:local"]["parameterSize"],"")
        self.assertEqual(installed["valid:local"]["quantization"],"")
        runtime = {m["name"]:m for m in result["runtimeModels"]}
        self.assertEqual(set(runtime),{"valid:local","boundary:local"}|{f"invalid{i}:local" for i in range(len(invalid))})
        self.assertTrue(runtime["valid:local"]["vramKnown"])
        self.assertEqual(runtime["valid:local"]["vramBytes"],0)
        self.assertEqual(runtime["boundary:local"]["sizeBytes"],(1 << 64)-1)
        self.assertFalse(runtime["boundary:local"]["contextKnown"])
        for i in range(len(invalid)):
            name = f"invalid{i}:local"
            self.assertEqual(installed[name]["sizeBytes"],0)
            self.assertEqual(installed[name]["fit"],"unknown")
            for key in ("sizeKnown","vramKnown","contextKnown"):
                self.assertFalse(runtime[name][key],(name,key))
            for key in ("sizeBytes","vramBytes","contextLength"):
                self.assertNotIn(key,runtime[name])

    def test_missing_and_remote_model(self):
        for tags in ({"models":[]},{"models":[{"name":MODEL,"remote_host":"https://example.invalid"}]},
                     {"models":[{"name":MODEL,"remote_model":"remote"}]}):
            self.tags = tags
            self.calls.clear()
            with self.assertRaises(p.PlanError):
                self.run_plan()
            self.assertEqual(len(self.calls),1)
        self.calls.clear()
        with self.assertRaises(p.PlanError):
            self.run_plan(model="remote-cloud")
        self.assertEqual(self.calls,[])

    def test_reject_unsafe_and_malformed_plans(self):
        for steps in ([], [{"tool":"shell","command":"echo"}], [{"tool":"integrity","path":"C:/"}],
                      [{"tool":"integrity"},{"tool":"integrity"}],
                      [{"tool":"search","query":"x","caseSensitive":1}],
                      [{"tool":"search","query":"😀"*81,"caseSensitive":False}],
                      [{"tool":"search","query":"x\nx","caseSensitive":False}]):
            with self.subTest(steps=steps), self.assertRaises(p.PlanError):
                p.normalize_plan(json.dumps({"schema":p.SCHEMA,"steps":steps}))
        for raw in ('{"schema":"nexus-audit-plan-v1","steps":[{"tool":"shell","tool":"integrity"}]}',
                    '{"schema":"nexus-audit-plan-v1","steps":[{"tool":"integrity","__proto__":{}}]}',
                    "not JSON", "x"*4097, "null", '{"schema":NaN}'):
            with self.subTest(raw=raw[:50]), self.assertRaises(p.PlanError):
                p.normalize_plan(raw)

    def test_reject_unfinished_or_tool_calls(self):
        for changes in ({"done":False},{"done_reason":"length"},{"message":{"role":"assistant","tool_calls":[{}],"content":json.dumps(PLAN)}},
                        {"message":{"role":"user","content":json.dumps(PLAN)}}):
            self.reply = {"done":True,"done_reason":"stop","message":{"role":"assistant","content":json.dumps(PLAN)},**changes}
            with self.assertRaises(p.PlanError):
                self.run_plan()

    def test_bounded_repair_and_refusal_preservation(self):
        good = json.dumps({"schema": p.SCHEMA, "steps": [
            {"tool":"search", "query":"hello", "caseSensitive":False}]})
        invented = json.dumps({"schema": p.SCHEMA, "steps": [
            {"tool":"search", "query":"invented", "caseSensitive":False}]})
        refusal = json.dumps({"schema": p.SCHEMA, "steps":[]})
        for first, second, count, error in (
            ("{}", good, 2, None),
            (invented, good, 2, None),
            ("{}", invented, 2, p.PlanError),
            (refusal, good, 1, p.UnsupportedTask),
            ("{}", refusal, 2, p.UnsupportedTask),
            (good, "{}", 1, None),
        ):
            with self.subTest(first=first, second=second):
                requests = []
                replies = iter((first, second))
                def request(method, path, body=None, **kwargs):
                    if path == "/api/tags":
                        return {"models":[{"name":MODEL}]}
                    self.assertEqual(path, "/api/chat")
                    requests.append((body, kwargs["timeout"]))
                    return {"done":True, "message":{"role":"assistant", "content":next(replies)}}
                with patch.object(p, "local_request", side_effect=request):
                    if error is None:
                        self.assertEqual(p.generate_plan("find hello", MODEL, timeout=2)["steps"][0]["query"], "hello")
                    else:
                        with self.assertRaises(error):
                            p.generate_plan("find hello", MODEL, timeout=2)
                self.assertEqual(len(requests), count)
                for index, (body, remaining) in enumerate(requests):
                    self.assertEqual(body["messages"], [
                        {"role":"system","content":p.SYSTEM + (" " + p.REPAIR_PROMPT if index else "")},
                        {"role":"user","content":"find hello"}])
                    self.assertGreater(remaining, 0)
                    self.assertLessEqual(remaining, 2)
                if count == 2:
                    self.assertLessEqual(requests[1][1], requests[0][1])

    def test_http_and_size_limits(self):
        self.status = 302
        with self.assertRaisesRegex(p.PlanError,"HTTP 302"):
            self.run_plan()
        self.assertEqual(len(self.calls),1)
        self.status = 200
        self.raw = b"x"*(p.MAX_REPLY+1)
        with self.assertRaisesRegex(p.PlanError,"exceeds limit"):
            self.run_plan()
        self.raw = b"\xff"
        with self.assertRaises(p.PlanError):
            self.run_plan()

    def test_invalid_task_before_network(self):
        for task in ("", " ", "я"*4097, "x\0x"):
            with self.assertRaises(p.PlanError):
                self.run_plan(task=task)
        self.assertEqual(self.calls,[])

    @unittest.skipUnless(shutil.which("node"), "Node unavailable")
    def test_normalized_plan_accepted_by_portal(self):
        plan = self.run_plan()
        root = Path(p.__file__).resolve().parents[1]
        js = "const fs=require('node:fs');const p=require('./portal/audit_plan.js');process.stdout.write(JSON.stringify(p.parseAuditPlan(fs.readFileSync(0,'utf8')).plan));"
        result = subprocess.run(["node","-e",js],cwd=root,input=json.dumps(plan).encode(),capture_output=True,timeout=10)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(json.loads(result.stdout),plan)

    def test_cli_stdout_and_exit_code(self):
        command = [sys.executable,str(Path(p.__file__)), "--model",MODEL,"--port",str(self.server.server_port),"--timeout","2"]
        result = subprocess.run(command,input="договор".encode(),capture_output=True,timeout=10)
        self.assertEqual(result.returncode,0,result.stderr)
        self.assertEqual(result.stderr,b"")
        self.assertEqual(json.loads(result.stdout)["steps"][1]["query"],"договор")
        self.reply["message"]["content"] = "{}"
        result = subprocess.run(command,input=b"test",capture_output=True,timeout=10)
        self.assertEqual(result.returncode,2)
        self.assertEqual(result.stdout,b"")
        self.reply = {
            "done": True, "total_duration": 1_500_000_000, "load_duration": 500_000_000,
            "prompt_eval_count": 15, "prompt_eval_duration": 200_000_000,
            "eval_count": 96, "eval_duration": 800_000_000,
        }
        self.calls.clear()
        result = subprocess.run(command + ["--benchmark"], input=b"", capture_output=True, timeout=10)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout)["tokensPerSecond"], 120.0)
        self.assertEqual([x[0] for x in self.calls], ["/api/tags", "/api/generate"])

if __name__ == "__main__":
    unittest.main()
