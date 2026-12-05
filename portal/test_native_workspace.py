"""Exercise the actual native workspace executable with a mock Ollama."""
import json
import queue
import subprocess
import sys
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

calls=[]
class Ollama(BaseHTTPRequestHandler):
    def log_message(self,*_):
        pass
    def send_json(self,obj):
        body=json.dumps(obj).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Length",str(len(body)))
        self.send_header("Content-Type","application/json")
        self.end_headers()
        self.wfile.write(body)
    def do_GET(self):
        if self.path!="/api/tags":
            self.send_error(404)
            return
        self.send_json({"models":[{"name":"mock:local","size":1024,"details":{"parameter_size":"tiny","quantization_level":"Q4"}},{"name":"skip-cloud"}]})
    def do_POST(self):
        if self.path!="/api/chat":
            self.send_error(404)
            return
        body=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        calls.append(body)
        self.send_json({"done":True,"done_reason":"stop","message":{"role":"assistant",
            "content":json.dumps({"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"hello","caseSensitive":False}]})}})

exe=Path(sys.argv[1]).resolve(strict=True)
with ThreadingHTTPServer(("127.0.0.1",0),Ollama) as server:
    thread=threading.Thread(target=server.serve_forever,daemon=True)
    thread.start()
    cli=subprocess.run([str(exe),"-list","-ollama-port",str(server.server_port),"-timeout","10"],
                       capture_output=True,text=True,encoding="utf-8",timeout=15)
    assert cli.returncode==0,cli.stderr
    diagnostics=json.loads(cli.stdout)
    assert diagnostics["system"]["cpuThreads"]>=1
    assert any(item["name"]=="mock:local" for item in diagnostics["models"])
    process=subprocess.Popen([str(exe),"-no-open","-ollama-port",str(server.server_port),"-timeout","10"],
                             stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,encoding="utf-8")
    lines=queue.Queue()
    reader=threading.Thread(target=lambda:lines.put(process.stdout.readline()),daemon=True)
    reader.start()
    try:
        url=lines.get(timeout=10).strip()
        assert url.startswith("http://127.0.0.1:") and "/session/" in url,url
        with sync_playwright() as pw:
            browser=pw.chromium.launch()
            page=browser.new_page(accept_downloads=True)
            errors=[]
            requests=[]
            page.on("pageerror",lambda e:errors.append(str(e)))
            page.on("request",lambda r:requests.append(r.url))
            page.goto(url+"#audit")
            expect(page.locator("#audit")).to_be_visible()
            expect(page.locator("#localPlannerModelsStatus")).to_contain_text("Доступно локальных моделей: 1")
            expect(page.locator("#localPlannerSystemStatus")).to_contain_text("потоков CPU")
            expect(page.locator("#localPlannerGenerate")).to_be_disabled()
            page.locator("#localPlannerModel").select_option("mock:local")
            expect(page.locator("#localPlannerModelFit")).to_contain_text("Размер файла")
            page.locator("#auditFiles").set_input_files({"name":"private.txt","mimeType":"text/plain","buffer":b"hello"})
            page.locator("#localPlannerTask").fill("find hello")
            page.locator("#localPlannerGenerate").click()
            expect(page.locator("#localPlannerStatus")).to_contain_text("Черновик готов")
            assert len(calls)==1 and calls[0]["model"]=="mock:local"
            assert calls[0]["messages"][-1]["content"]=="find hello"
            assert "private.txt" not in json.dumps(calls)
            expect(page.locator("#auditSave")).to_be_disabled()
            page.locator("#auditPlanApply").click()
            expect(page.locator("#auditSave")).to_be_disabled()
            page.locator("#auditRun").click()
            expect(page.locator("#auditSave")).to_be_enabled()
            with page.expect_download() as d:
                page.locator("#auditSave").click()
            report=json.loads(Path(d.value.path()).read_bytes())
            assert report["steps"][0]["kind"]=="search" and report["steps"][0]["result"]["matchedLines"]==1
            origin=url.split("/session/")[0]+"/"
            assert all(u.startswith(origin) for u in requests),requests
            assert not errors,errors
            browser.close()
    finally:
        process.terminate()
        try:
            process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait(timeout=5)
        server.shutdown()
        thread.join(timeout=3)
print("PASS native EXE workspace and real browser with mock Ollama")
