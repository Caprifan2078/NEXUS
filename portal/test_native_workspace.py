"""Exercise the actual native workspace executable with a mock Ollama."""
import json
import re
import queue
import subprocess
import sys
import threading
import tempfile
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'scripts'))
from planner_quality import CASES

quality_cases={case[3]:case[4] for case in CASES}
calls=[]
chat_calls=[]
benchmark_calls=[]
pull_calls=[]
installed_models=[]
embed_calls=[]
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
        if self.path=="/api/ps":
            self.send_json({"models":[{"name":"mock:local","size":2048,"size_vram":1024**3,"context_length":4096}]})
            return
        if self.path!="/api/tags":
            self.send_error(404)
            return
        self.send_json({"models":[{"name":"mock:local","size":1024,"details":{"parameter_size":"tiny","quantization_level":"Q4"}},{"name":"skip-cloud"}]+installed_models})
    def do_POST(self):
        body=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if self.path=="/api/embed":
            embed_calls.append(body)
            assert body["model"]=="bge-m3:latest" and body["truncate"] is False
            vectors=[]
            for text in body["input"]:
                # Synthetic oracle tests ranking mechanics, not model accuracy.
                vector=[0.0]*1024
                vector[0 if text in ("автомобиль", "машина") else 1]=1.0
                vectors.append(vector)
            self.send_json({"model":"bge-m3:latest","embeddings":vectors})
            return
        if self.path=="/api/pull":
            pull_calls.append(body)
            assert body=={"model":"qwen3:0.6b","stream":False}
            installed_models.append({"name":body["model"],"size":1024})
            self.send_json({"status":"success"})
            return
        if self.path=="/api/generate":
            benchmark_calls.append(body)
            self.send_json({"done":True,"total_duration":1500000000,"load_duration":500000000,
                "prompt_eval_count":15,"prompt_eval_duration":200000000,
                "eval_count":96,"eval_duration":800000000})
            return
        if self.path!="/api/chat":
            self.send_error(404)
            return
        if "format" not in body:
            chat_calls.append(body)
            failures={"fixture deadline":504,"fixture busy":429,"fixture size":413}
            status=failures.get(body["messages"][-1]["content"])
            if status:
                self.send_error(status,"private upstream diagnostic")
                return
            if body["messages"][-1]["content"]=="retry success":
                time.sleep(2.5)
            self.send_json({"done":True,"done_reason":"length" if body["messages"][-1]["content"]=="continue" else "stop","message":{"role":"assistant","content":"Локальный ответ"}})
            return
        calls.append(body)
        task=body["messages"][-1]["content"]
        if task in quality_cases:
            self.send_json({"done":True,"done_reason":"stop","message":{"role":"assistant",
                "content":json.dumps({"schema":"nexus-audit-plan-v1","steps":quality_cases[task] or []})}})
            return
        self.send_json({"done":True,"done_reason":"stop","message":{"role":"assistant",
            "content":json.dumps({"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"hello","caseSensitive":False}]})}})

exe=Path(sys.argv[1]).resolve(strict=True)
planner_exe=Path(sys.argv[2]).resolve(strict=True)
with ThreadingHTTPServer(("127.0.0.1",0),Ollama) as server:
    thread=threading.Thread(target=server.serve_forever,daemon=True)
    thread.start()
    cli=subprocess.run([str(planner_exe),"-list","-port",str(server.server_port),"-timeout","10"],
                       capture_output=True,text=True,encoding="utf-8",timeout=15)
    assert cli.returncode==0,cli.stderr
    diagnostics=json.loads(cli.stdout)
    assert diagnostics["system"]["cpuThreads"]>=1
    assert any(item["name"]=="mock:local" for item in diagnostics["models"])
    assert diagnostics["runtimeModelsKnown"] is True
    assert diagnostics["runtimeModels"][0]["vramKnown"] is True
    assert diagnostics["runtimeModels"][0]["vramBytes"]==1024**3
    assert diagnostics["runtimeModels"][0]["contextLength"]==4096
    assert "gpuStatus" in diagnostics["system"] and isinstance(diagnostics["system"]["gpus"],list)
    cli=subprocess.run([str(planner_exe),"-benchmark","-model","mock:local","-port",str(server.server_port),"-timeout","10"],
                       capture_output=True,text=True,encoding="utf-8",timeout=15)
    assert cli.returncode==0,cli.stderr
    assert json.loads(cli.stdout)["tokensPerSecond"]==120.0
    assert len(benchmark_calls)==1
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
            if sys.platform.startswith("linux"):
                expect(page.locator("#localPlannerSystemStatus")).to_contain_text("видимые лимиты cgroup v2")
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("mock:local")
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("VRAM")
            expect(page.locator("#localPlannerGenerate")).to_be_disabled()
            page.locator("#localPlannerModel").select_option("mock:local")
            expect(page.locator("#localPlannerModelFit")).to_contain_text("Размер файла")
            page.locator("#localPlannerBenchmark").click()
            expect(page.locator("#localPlannerBenchmarkStatus")).to_contain_text("Скорость генерации: 120.0 токенов/с")
            assert len(benchmark_calls)==2 and benchmark_calls[-1]["model"]=="mock:local"
            expect(page.locator("#localPlannerBenchmarkHistory")).to_contain_text("mock:local")
            assert benchmark_calls[-1]["options"]["num_predict"]==96
            assert "find hello" not in json.dumps(benchmark_calls)
            page.locator("#auditFiles").set_input_files({"name":"private.txt","mimeType":"text/plain","buffer":b"hello"})
            page.locator("#localPlannerTask").fill("find hello")
            page.locator("#localPlannerGenerate").click()
            expect(page.locator("#localPlannerStatus")).to_contain_text("Черновик готов")
            assert len(calls)==1 and calls[0]["model"]=="mock:local"
            assert calls[0]["messages"][-1]["content"]=="find hello"
            assert "private.txt" not in json.dumps(calls)
            expect(page.locator("#auditSave")).to_be_disabled()
            expect(page.locator("#auditRun")).to_be_disabled()
            expect(page.locator("#auditCurrentPlanStatus")).to_contain_text("Запуск заблокирован")
            page.locator("#auditPlanApply").click()
            expect(page.locator("#auditRun")).to_be_enabled()
            expect(page.locator("#auditCurrentPlanStatus")).to_contain_text("поиск «hello»")
            expect(page.locator("#auditSave")).to_be_disabled()
            page.locator("#auditRun").click()
            expect(page.locator("#auditSave")).to_be_enabled()
            with page.expect_download() as d:
                page.locator("#auditSave").click()
            report=json.loads(Path(d.value.path()).read_bytes())
            assert report["steps"][0]["kind"]=="search" and report["steps"][0]["result"]["matchedLines"]==1
            old_plan=page.locator("#auditPlanText").input_value()
            page.locator("#localPlannerQuality").locator("xpath=ancestor::details").locator("summary").click()
            expect(page.locator("#localPlannerQuality")).to_be_enabled()
            page.locator("#localPlannerQuality").click()
            expect(page.locator("#localPlannerQualityStatus")).to_contain_text("Точность: 100.0%",timeout=30000)
            assert [body["messages"][-1]["content"] for body in calls[1:]]==[case[3] for case in CASES]
            assert page.locator("#auditPlanText").input_value()==old_plan
            assert page.locator("#localPlannerTask").input_value()=="find hello"
            expect(page.locator("#auditSave")).to_be_enabled()
            page.locator("nav a[href='#chat']").click()
            expect(page.locator("#chat")).to_be_visible()
            expect(page.locator("#chatModel")).to_have_value("mock:local")
            page.locator("#chatInput").fill("hello")
            expect(page.locator("#chatSend")).to_be_enabled()
            page.locator("#chatSend").click()
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(2)
            page.locator("#chatInput").fill("continue")
            expect(page.locator("#chatSend")).to_be_enabled()
            page.locator("#chatSend").click()
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(4)
            expect(page.locator("#chatStatus")).to_contain_text("ограничен лимитом")
            assert chat_calls[-1]["messages"]==[{"role":"user","content":"hello"},{"role":"assistant","content":"Локальный ответ"},{"role":"user","content":"continue"}]
            assert chat_calls[-1]["options"]["num_predict"]==1024
            assert "tools" not in chat_calls[-1] and "format" not in chat_calls[-1]
            assert "private.txt" not in json.dumps(chat_calls)
            # Real native backend failures must leave the unsent draft and
            # transcript intact, and release the slot for the next request.
            for draft,hint in [("fixture deadline","не успела"),("fixture busy","занят"),("fixture size","размер запроса")]:
                page.locator("#chatInput").fill(draft)
                page.locator("#chatSend").click()
                expect(page.locator("#chatStatus")).to_contain_text(hint)
                expect(page.locator("#chatStatus")).not_to_contain_text("private upstream diagnostic")
                expect(page.locator("#chatInput")).to_have_value(draft)
                expect(page.locator("#chatTranscript .chat-message")).to_have_count(4)
                expect(page.locator("#chatSend")).to_be_enabled()
            expect(page.locator("#chatElapsed")).to_be_hidden()
            page.locator("#chatInput").fill("retry success")
            page.locator("#chatSend").click()
            expect(page.locator("#chatElapsed")).to_be_visible()
            expect(page.locator("#chatElapsed")).to_contain_text(re.compile(r"0:0[1-9]"))
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(6)
            expect(page.locator("#chatInput")).to_have_value("")
            expect(page.locator("#chatElapsed")).to_be_hidden()

            assert page.locator("#auditPlanText").input_value()==old_plan
            expect(page.locator("#auditSave")).to_be_enabled()
            page.locator("#chatSetup summary").click()
            page.locator("#chatInstallModel").select_option("qwen3:0.6b")
            page.once("dialog",lambda d:d.dismiss())
            page.locator("#chatInstall").click()
            assert not pull_calls
            page.once("dialog",lambda d:d.accept())
            page.locator("#chatInstall").click()
            expect(page.locator("#chatInstallStatus")).to_contain_text("Модель установлена и выбрана")
            expect(page.locator("#chatModel")).to_have_value("qwen3:0.6b")
            expect(page.locator("#chatInstall")).to_be_disabled()
            assert len(pull_calls)==1
            page.locator("nav a[href='#pdf']").click()
            if sys.platform.startswith("linux"):
                expect(page.locator("#pdfReaderPanel")).to_be_visible()
                stream=b"BT /F1 12 Tf 20 250 Td (NEXUS local PDF) Tj ET\n"
                objects=[b"<< /Type /Catalog /Pages 2 0 R >>",
                         b"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
                         b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
                         b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
                         b"<< /Length "+str(len(stream)).encode()+b" >>\nstream\n"+stream+b"endstream"]
                pdf=bytearray(b"%PDF-1.4\n"); offsets=[0]
                for i,obj in enumerate(objects,1):
                    offsets.append(len(pdf))
                    pdf.extend(f"{i} 0 obj\n".encode()+obj+b"\nendobj\n")
                start=len(pdf)
                pdf.extend(f"xref\n0 {len(offsets)}\n0000000000 65535 f \n".encode())
                for offset in offsets[1:]:
                    pdf.extend(f"{offset:010d} 00000 n \n".encode())
                pdf.extend(f"trailer\n<< /Size {len(offsets)} /Root 1 0 R >>\nstartxref\n{start}\n%%EOF\n".encode())
                prior=len(chat_calls)+len(calls)
                page.locator("#pdfReaderFile").set_input_files({"name":"private.pdf","mimeType":"application/pdf","buffer":bytes(pdf)})
                assert not any(u.endswith("/pdf-text") for u in requests)
                page.locator("#pdfReaderRun").click()
                expect(page.locator("#pdfReaderText")).to_have_value(re.compile(r"NEXUS local PDF"))
                expect(page.locator("#pdfReaderSave")).to_be_enabled()
                with page.expect_download() as d:page.locator("#pdfReaderSave").click()
                assert b"NEXUS local PDF" in Path(d.value.path()).read_bytes()
                assert len(chat_calls)+len(calls)==prior
                page.locator("#pdfReaderFile").set_input_files({"name":"broken.pdf","mimeType":"application/pdf","buffer":b"%PDF-1.4\nbroken"})
                expect(page.locator("#pdfReaderSave")).to_be_disabled()
                page.locator("#pdfReaderRun").click()
                expect(page.locator("#pdfReaderStatus")).to_contain_text("Не удалось извлечь")
                expect(page.locator("#pdfReaderSave")).to_be_disabled()
            page.locator("nav a[href='#images']").click()
            if sys.platform.startswith("linux"):
                import io
                from PIL import Image, ImageDraw, ImageFont
                expect(page.locator("#ocrPanel")).to_be_visible()
                font=ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",48)
                for lang,phrase in [("eng","NEXUS document test"),("rus","Проверка документа"),("rus+eng","NEXUS Проверка документа")]:
                    image=Image.new("RGB",(1100,160),"white")
                    ImageDraw.Draw(image).text((25,40),phrase,font=font,fill="black")
                    buf=io.BytesIO();image.save(buf,format="PNG")
                    page.locator("#ocrLanguage").select_option(lang)
                    before=sum(u.endswith("/ocr-text") for u in requests)
                    page.locator("#ocrFile").set_input_files({"name":"sample.png","mimeType":"image/png","buffer":buf.getvalue()})
                    assert sum(u.endswith("/ocr-text") for u in requests)==before
                    page.locator("#ocrRun").click()
                    expect(page.locator("#ocrText")).to_have_value(re.compile(re.escape(phrase)),timeout=20000)
                    expect(page.locator("#ocrSave")).to_be_enabled()
                    assert page.locator("#ocrText").input_value().strip()==phrase
                page.locator("#ocrText").fill("Проверено")
                with page.expect_download() as d:page.locator("#ocrSave").click()
                assert Path(d.value.path()).read_text(encoding="utf-8")=="Проверено"
                page.locator("#ocrFile").set_input_files({"name":"broken.png","mimeType":"image/png","buffer":b"not an image"})
                page.locator("#ocrRun").click()
                expect(page.locator("#ocrStatus")).to_contain_text("Не удалось распознать")
                expect(page.locator("#ocrSave")).to_be_disabled()
            page.locator("nav a[href='#knowledge']").click()
            expect(page.locator("#kbSemantic")).to_be_visible()
            page.locator("#kbSemantic summary").click()
            page.locator("#kbFiles").set_input_files([
                {"name":"travel.txt","mimeType":"text/plain","buffer":"машина".encode("utf-8")},
                {"name":"food.txt","mimeType":"text/plain","buffer":"яблоко".encode("utf-8")}])
            page.locator("#kbImport").click()
            expect(page.locator("#kbStatus")).to_contain_text("Документов: 2")
            expect(page.locator("#kbSemanticBuild")).to_be_enabled()
            page.locator("#kbQuery").fill("автомобиль")
            page.locator("#kbSearch").click()
            expect(page.locator("#kbResults article")).to_have_count(0)
            assert not embed_calls
            page.once("dialog",lambda d:d.dismiss())
            page.locator("#kbSemanticBuild").click()
            assert not embed_calls
            page.once("dialog",lambda d:d.accept())
            page.locator("#kbSemanticBuild").click()
            expect(page.locator("#kbSemanticStatus")).to_contain_text("Индекс не построен:")
            assert not embed_calls
            installed_models.append({"name":"bge-m3:latest","digest":"a"*64,"size":1024})
            page.once("dialog",lambda d:d.accept())
            page.locator("#kbSemanticBuild").click()
            expect(page.locator("#kbSemanticStatus")).to_contain_text("Готово: 2 фрагментов.")
            expect(page.locator("#kbSemanticSearch")).to_be_enabled()
            page.locator("#kbSemanticSearch").click()
            expect(page.locator("#kbResults article h3").first).to_have_text("1. travel.txt")
            expect(page.locator("#kbResults article")).to_have_count(2)
            assert len(embed_calls)==2
            assert embed_calls[0]["input"]==["машина","яблоко"]
            assert embed_calls[1]["input"]==["автомобиль"]
            # Importing only exact duplicates must retain the real vector
            # index and visible search results, with no additional embeddings.
            page.locator("#kbImport").click()
            expect(page.locator("#kbStatus")).to_contain_text("Индексы сохранены")
            expect(page.locator("#kbStatus")).to_contain_text("точных повторов: 2")
            expect(page.locator("#kbSemanticStatus")).to_contain_text("Поиск завершён.")
            expect(page.locator("#kbSemanticSearch")).to_be_enabled()
            expect(page.locator("#kbResults article")).to_have_count(2)
            assert len(embed_calls)==2
            # An identical backup also preserves the index; malformed
            # envelopes must be rejected before the existing state changes.
            with page.expect_download() as saved:
                page.locator("#kbExport").click()
            backup=Path(saved.value.path()).read_bytes()
            page.once("dialog",lambda d:d.accept())
            page.locator("#kbRestore").set_input_files({"name":"same.json","mimeType":"application/json","buffer":backup})
            expect(page.locator("#kbStatus")).to_have_text("База не изменилась. Индексы сохранены.")
            expect(page.locator("#kbSemanticSearch")).to_be_enabled()
            invalid=json.loads(backup)
            invalid["unexpected"]=True
            page.once("dialog",lambda d:d.accept())
            page.locator("#kbRestore").set_input_files({"name":"invalid.json","mimeType":"application/json","buffer":json.dumps(invalid).encode("utf-8")})
            expect(page.locator("#kbStatus")).to_contain_text("База не изменена: Неверный формат базы")
            expect(page.locator("#kbSemanticSearch")).to_be_enabled()
            expect(page.locator("#kbResults article")).to_have_count(2)
            assert len(embed_calls)==2
            # Transfer two ranked sources into a draft, not an inference call.
            before_chat=len(chat_calls)
            original=page.locator("#chatInput").input_value()
            if original:
                page.once("dialog",lambda d:d.accept())
            page.locator("#kbResults .kb-chat-batch").click()
            expect(page.locator("#chat")).to_be_visible()
            draft=page.locator("#chatInput").input_value()
            excerpt=draft[len(original)+2:] if original else draft
            if original:
                assert draft.startswith(original+"\n\n")
            assert "Источник №1: travel.txt" in excerpt and "Источник №2: food.txt" in excerpt
            assert "машина" in excerpt and "яблоко" in excerpt
            assert excerpt.count("Вопрос:")==1
            assert len(chat_calls)==before_chat
            page.locator("#chatInput").fill(original)
            page.locator("nav a[href='#knowledge']").click()
            page.locator("#kbQuery").fill("яблоко автомобиль")
            page.locator("#kbHybridSearch").click()
            expect(page.locator("#kbSearchStatus")).to_contain_text("Комбинированное ранжирование")
            expect(page.locator("#kbResults article h3").first).to_have_text("2. food.txt")
            expect(page.locator("#kbResults article").first).to_contain_text("ранг по словам: 1")
            expect(page.locator("#kbResults article")).to_have_count(2)
            assert len(embed_calls)==3
            # A busy response is temporary, not evidence that the cached
            # document vectors are stale. A subsequent query verifies identity.
            pattern="**/embed"
            page.route(pattern,lambda route:route.fulfill(status=429,content_type="application/json",body=json.dumps({"error":"busy fixture"})))
            try:
                page.once("dialog",lambda d:d.accept())
                page.locator("#kbSemanticBuild").click()
                expect(page.locator("#kbSemanticStatus")).to_contain_text("Предыдущий индекс сохранён")
                expect(page.locator("#kbSemanticSearch")).to_be_enabled()
                expect(page.locator("#kbResults article")).to_have_count(2)
                assert len(embed_calls)==3
                page.locator("#kbSemanticSearch").click()
                expect(page.locator("#kbSemanticStatus")).to_contain_text("Индекс сохранён")
                expect(page.locator("#kbSemanticSearch")).to_be_enabled()
                expect(page.locator("#kbResults article")).to_have_count(0)
                assert len(embed_calls)==3
            finally:
                page.unroute(pattern)
            page.locator("#kbHybridSearch").click()
            expect(page.locator("#kbSearchStatus")).to_contain_text("Комбинированное ранжирование")
            expect(page.locator("#kbResults article h3").first).to_have_text("2. food.txt")
            assert len(embed_calls)==4
            installed_models[-1]["digest"]="b"*64
            page.locator("#kbSemanticSearch").click()
            expect(page.locator("#kbSemanticStatus")).to_contain_text("Постройте индекс заново")
            expect(page.locator("#kbSemanticSearch")).to_be_disabled()
            expect(page.locator("#kbHybridSearch")).to_be_disabled()
            expect(page.locator("#kbResults article")).to_have_count(0)
            page.locator("#kbQuery").fill("машина")
            page.locator("#kbSearch").click()
            expect(page.locator("#kbResults article h3").first).to_have_text("1. travel.txt")
            # Whole-line action must narrow a multiline record without
            # altering the source, generating a response, or cutting a line.
            page.locator("#kbFiles").set_input_files({"name":"line-reference.txt","mimeType":"text/plain","buffer":"unrelated noise\r\nСрок оплаты 30 дней.\r\nother noise".encode("utf-8")})
            page.locator("#kbImport").click()
            expect(page.locator("#kbStatus")).to_contain_text("Документов: 3")
            page.locator("#kbQuery").fill("оплаты")
            page.locator("#kbSearch").click()
            expect(page.locator("#kbResults article")).to_have_count(1)
            page.locator("#kbResults .kb-matched-lines summary").click()
            expect(page.locator("#kbResults .kb-matched-lines li")).to_have_count(1)
            expect(page.locator("#kbResults .kb-matched-lines li")).to_contain_text("Срок оплаты 30 дней.")
            expect(page.locator("#kbResults .kb-matched-lines li")).not_to_contain_text("unrelated noise")
            expect(page.locator("#kbResults .kb-chat-lines")).to_have_text("Добавить строки с совпадениями (1)")
            original=page.locator("#chatInput").input_value()
            before_chat=len(chat_calls)
            if original:
                page.once("dialog",lambda d:d.accept())
            page.locator("#kbResults .kb-chat-lines").click()
            expect(page.locator("#chat")).to_be_visible()
            draft=page.locator("#chatInput").input_value()
            excerpt=draft[len(original)+2:] if original else draft
            assert "Источник №3: line-reference.txt; позиции UTF-16 18–37" in excerpt
            assert "Срок оплаты 30 дней." in excerpt
            assert "unrelated noise" not in excerpt and "other noise" not in excerpt
            assert len(chat_calls)==before_chat
            page.locator("#chatInput").fill(original)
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

# A separate local endpoint verifies the alternative engine without any Ollama
# requests or actual model downloads.
llama_calls=[]
llama_benchmark_calls=[]
class Llama(Ollama):
    def do_GET(self):
        if self.path!="/v1/models":
            self.send_error(404)
            return
        self.send_json({"data":[{"id":"local-gguf","object":"model"}]})
    def do_POST(self):
        if self.path=="/completion":
            body=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
            llama_benchmark_calls.append(body)
            self.send_json({"model":"local-gguf","stop_type":"limit","truncated":False,"content":"Fixture output","timings":{"prompt_n":20,"prompt_ms":40.5,"predicted_n":96,"predicted_ms":800}})
            return
        if self.path!="/v1/chat/completions":
            self.send_error(404)
            return
        body=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        llama_calls.append(body)
        reply={"model":"local-gguf","choices":[{"finish_reason":"stop",
                        "message":{"role":"assistant","content":"Ответ GGUF"}}],
               "usage":{"prompt_tokens":42,"completion_tokens":9,"prompt_tokens_details":{"cached_tokens":30}},
               "timings":{"prompt_ms":1250,"predicted_ms":40}}
        if body["messages"][-1]["content"]=="bad metrics":
            reply["timings"]["prompt_ms"]="invalid"
        self.send_json(reply)

with ThreadingHTTPServer(("127.0.0.1",0),Llama) as server:
    thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
    process=subprocess.Popen([str(exe),"-no-open","-llama-port",str(server.server_port),"-timeout","10"],
                             stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,encoding="utf-8")
    lines=queue.Queue()
    threading.Thread(target=lambda:lines.put(process.stdout.readline()),daemon=True).start()
    try:
        url=lines.get(timeout=15).strip()
        assert url.startswith("http://127.0.0.1:"),url
        with sync_playwright() as pw:
            browser=pw.chromium.launch()
            page=browser.new_page()
            errors=[];requests=[]
            page.on("pageerror",lambda e:errors.append(str(e)))
            page.on("request",lambda r:requests.append(r.url))
            page.goto(url+"#chat")
            expect(page.locator("#chatEngineInfo")).to_contain_text("llama.cpp")
            expect(page.locator("#chatModel")).to_have_value("local-gguf")
            expect(page.locator("#chatSetup")).to_be_hidden()
            page.locator("#chatInput").fill("Привет")
            page.locator("#chatSend").click()
            expect(page.locator("#chatTranscript")).to_contain_text("Ответ GGUF")
            assert llama_calls==[{"model":"local-gguf","messages":[{"role":"user","content":"Привет"}],"stream":False,"max_tokens":1024}]
            expect(page.locator("#chatStatus")).to_contain_text("Обработка входа: 1,25 с, 42 токенов (из кэша 30)")
            expect(page.locator("#chatStatus")).to_contain_text("Генерация: 0,04 с, 9 токенов")
            page.locator("#chatInput").fill("bad metrics")
            page.locator("#chatSend").click()
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(4)
            expect(page.locator("#chatStatus")).to_have_text("Ответ получен.")
            assert len(llama_calls)==2
            page.locator("nav a[href='#audit']").click()
            expect(page.locator("#localPlannerGenerate")).to_be_disabled()
            expect(page.locator("#localPlannerBenchmark")).to_be_enabled()
            expect(page.locator("#localPlannerModelFit")).to_contain_text("движком llama.cpp здесь не измеряется")
            expect(page.locator("#localPlannerModelFit")).not_to_contain_text("Ollama")
            page.locator("#localPlannerBenchmark").click()
            expect(page.locator("#localPlannerBenchmarkStatus")).to_contain_text("120.0 токенов/с")
            expect(page.locator("#localPlannerBenchmarkStatus")).to_contain_text("загрузка модели: не измеряется")
            assert len(llama_benchmark_calls)==1 and llama_benchmark_calls[0]["cache_prompt"] is False
            expect(page.locator("#localPlannerQuality")).to_be_disabled()
            page.locator("nav a[href='#knowledge']").click()
            expect(page.locator("#kbSemantic")).to_be_hidden()
            assert all(u.startswith(url.split("/session/")[0]+"/") for u in requests),requests
            assert not errors,errors
            browser.close()
    finally:
        process.terminate()
        try:process.wait(timeout=5)
        except subprocess.TimeoutExpired:process.kill();process.wait(timeout=5)
        server.shutdown();thread.join(timeout=3)
print("PASS llama.cpp alternative engine and native browser (mock GGUF server)")


# Verify persistence across two independent native processes / random ports.
# Use an isolated temporary directory, never the CI user's real profile.
with tempfile.TemporaryDirectory() as chatdir, ThreadingHTTPServer(("127.0.0.1",0),Llama) as server:
    thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
    try:
        for phase in ("save","restore"):
            proc=subprocess.Popen([str(exe),"-no-open","-llama-port",str(server.server_port),"-timeout","10","-chat-store",chatdir],
                                  stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,encoding="utf-8")
            lines=queue.Queue()
            threading.Thread(target=lambda:lines.put(proc.stdout.readline()),daemon=True).start()
            try:
                url=lines.get(timeout=15).strip()
                assert url.startswith("http://127.0.0.1:"),url
                with sync_playwright() as pw:
                    browser=pw.chromium.launch()
                    page=browser.new_page()
                    errors=[];page.on("pageerror",lambda e:errors.append(str(e)))
                    page.goto(url+"#chat")
                    expect(page.locator("#chatEngineInfo")).to_contain_text("llama.cpp")
                    expect(page.locator("#chatModel")).to_have_value("local-gguf")
                    page.locator("#chatLocalStore > summary").click()
                    expect(page.locator("#chatLocalRefresh")).to_be_enabled()
                    expect(page.locator("#chatLocalStatus")).to_contain_text("Снимков:")
                    if phase=="save":
                        page.locator("#chatInput").fill("Сохраняемый вопрос")
                        page.locator("#chatSend").click()
                        expect(page.locator("#chatTranscript")).to_contain_text("Ответ GGUF")
                        page.locator("#chatInput").fill("Черновик после перезапуска")
                        expect(page.locator("#chatLocalSave")).to_be_enabled()
                        page.locator("#chatLocalSave").click()
                        expect(page.locator("#chatLocalStatus")).to_contain_text("Снимок сохранён")
                        expect(page.locator("#chatLocalItems option")).to_have_count(1)
                        assert len(list(Path(chatdir).glob("*.json")))==1
                        expect(page.locator("#chatRecoveryEnable")).to_be_enabled()
                        assert not list(Path(chatdir).glob("recovery-*.json"))
                        page.once("dialog",lambda d:d.accept())
                        page.locator("#chatRecoveryEnable").click()
                        expect(page.locator("#chatRecoveryStatus")).to_contain_text("Автосохранено")
                        page.locator("#chatInput").fill("Автосохранённый черновик")
                        import time
                        deadline=time.monotonic()+10
                        while time.monotonic()<deadline:
                            records=[json.loads(p.read_bytes()) for p in Path(chatdir).glob("recovery-*.json")]
                            if any(r["chat"] and r["chat"]["draft"]=="Автосохранённый черновик" for r in records):
                                break
                            page.wait_for_timeout(100)
                        else:
                            raise AssertionError("updated draft was not saved")
                        saved_url=url
                    else:
                        assert url!=saved_url
                        expect(page.locator("#chatLocalItems option")).to_have_count(1)
                        before=len(llama_calls)
                        page.locator("#chatInput").fill("Не терять черновик")
                        page.once("dialog",lambda d:d.dismiss())
                        page.locator("#chatLocalLoad").click()
                        expect(page.locator("#chatLocalStatus")).to_contain_text("отменено")
                        expect(page.locator("#chatInput")).to_have_value("Не терять черновик")
                        page.once("dialog",lambda d:d.accept())
                        page.locator("#chatLocalLoad").click()
                        expect(page.locator("#chatLocalStatus")).to_contain_text("Снимок открыт")
                        expect(page.locator("#chatTranscript")).to_contain_text("Сохраняемый вопрос")
                        expect(page.locator("#chatInput")).to_have_value("Черновик после перезапуска")
                        assert len(llama_calls)==before
                        page.once("dialog",lambda d:d.dismiss())
                        page.locator("#chatLocalRemove").click()
                        expect(page.locator("#chatLocalItems option")).to_have_count(1)
                        page.once("dialog",lambda d:d.accept())
                        page.locator("#chatLocalRemove").click()
                        expect(page.locator("#chatLocalStatus")).to_contain_text("Снимок удалён")
                        expect(page.locator("#chatLocalItems option")).to_have_count(0)
                        expect(page.locator("#chatInput")).to_have_value("Черновик после перезапуска")
                        assert not [p for p in Path(chatdir).glob("*.json") if re.fullmatch(r"[a-f0-9]{32}\.json",p.name)]
                        expect(page.locator("#chatRecoveryEnable")).to_have_text("Включить автосохранение")
                        expect(page.locator("#chatRecoveryLoad")).to_be_enabled()
                        page.once("dialog",lambda d:d.accept())
                        page.locator("#chatRecoveryLoad").click()
                        expect(page.locator("#chatInput")).to_have_value("Автосохранённый черновик")
                        expect(page.locator("#chatRecoveryStatus")).to_contain_text("Диалог восстановлен")
                        assert len(llama_calls)==before
                        other=browser.new_page()
                        other.goto(url+"#chat")
                        expect(other.locator("#chatModel")).to_have_value("local-gguf")
                        other.locator("#chatLocalStore > summary").click()
                        expect(other.locator("#chatRecoveryEnable")).to_be_enabled()
                        page.once("dialog",lambda d:d.accept())
                        page.locator("#chatRecoveryEnable").click()
                        page.locator("#chatInput").fill("Новая версия")
                        expect(page.locator("#chatRecoveryStatus")).to_contain_text("Автосохранено")
                        other.locator("#chatInput").fill("Устаревшая вкладка")
                        other.once("dialog",lambda d:d.accept())
                        other.locator("#chatRecoveryEnable").click()
                        expect(other.locator("#chatRecoveryStatus")).to_contain_text("Автосохранение остановлено")
                        expect(other.locator("#chatInput")).to_have_value("Устаревшая вкладка")
                        other.close()
                        page.once("dialog",lambda d:d.accept())
                        page.locator("#chatRecoveryClear").click()
                        expect(page.locator("#chatRecoveryStatus")).to_contain_text("Запись восстановления забыта")
                        expect(page.locator("#chatRecoveryLoad")).to_be_disabled()
                        expect(page.locator("#chatInput")).to_have_value("Новая версия")
                        assert len(llama_calls)==before
                    assert not errors,errors
                    browser.close()
            finally:
                proc.terminate()
                try:proc.wait(timeout=5)
                except subprocess.TimeoutExpired:proc.kill();proc.wait(timeout=5)
    finally:
        server.shutdown();thread.join(timeout=3)
print("PASS native chat snapshots, opt-in recovery across restarts, stale tab rejection and forgetting")
