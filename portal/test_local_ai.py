"""Exercise the actual local HTTP server against a loopback mock Ollama."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import queue
import subprocess
import sys
import threading
from urllib.parse import urlparse
from playwright.sync_api import sync_playwright, expect

ROOT=Path(__file__).resolve().parents[1]
calls=[]
embed_calls=[]
class MockOllama(BaseHTTPRequestHandler):
    def log_message(self,*args):pass
    def reply(self,value):
        body=json.dumps(value).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type","application/json")
        self.send_header("Content-Length",str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def do_GET(self):
        assert self.path=="/api/tags"
        self.reply({"models":[{"name":"test:latest"},{"name":"embed:latest"},{"name":"remote:cloud"}]})
    def do_POST(self):
        payload=json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if self.path=="/api/embed":
            assert payload["model"]=="embed:latest" and payload["truncate"] is False
            embed_calls.append(payload["input"])
            self.reply({"embeddings":[[1,0]]+[[1,0] if "Договор поставки" in x else [0,1] for x in payload["input"][1:]]})
            return
        assert self.path=="/api/chat"
        assert payload["model"]=="test:latest"
        assert not payload.get("tools") and payload["stream"] is False
        assert [m["role"] for m in payload["messages"]]==["system","user"]
        text=payload["messages"][-1]["content"]
        calls.append(text)
        result="notes" if text=="Создай заметку" else "notes; invalid" if text=="bad route" else "<svg onload=alert(1)> Привет"
        self.reply({"done":True,"message":{"role":"assistant","content":result}})

server=ThreadingHTTPServer(("127.0.0.1",0),MockOllama)
threading.Thread(target=server.serve_forever,daemon=True).start()
env={**os.environ,"NEXUS_OLLAMA_URL":"http://127.0.0.1:"+str(server.server_port)}
args=["local","embedded"] if "--embedded" in sys.argv[2:] else ["local","serve",str(ROOT/"dist/NEXUS-local-ai.html")]
proc=subprocess.Popen([str(Path(sys.argv[1]).resolve()),*args],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,encoding="utf-8",env=env)
try:
    lines=queue.Queue()
    threading.Thread(target=lambda:lines.put(proc.stdout.readline()),daemon=True).start()
    line=lines.get(timeout=15)
    assert line.startswith("Open NEXUS in your browser: http://127.0.0.1:"),line
    url=line.split(": ",1)[1].strip()
    with sync_playwright() as p:
        browser=p.chromium.launch(headless=True)
        page=browser.new_page(viewport={"width":390,"height":844})
        errors=[];blocked=[]
        page.on("pageerror",lambda e:errors.append(str(e)))
        def route(r):
            u=urlparse(r.request.url)
            if u.scheme in ("http","https") and u.netloc!=urlparse(url).netloc:
                blocked.append(r.request.url);r.abort()
            else:r.continue_()
        page.route("**/*",route)
        page.goto(url)
        expect(page.locator("#aiAsk")).to_be_disabled()
        page.locator("#aiModels").click()
        expect(page.locator("#aiModel option")).to_have_count(2)
        page.locator("#aiModel").select_option("test:latest")
        expect(page.locator("#semanticModel")).to_have_value("")
        page.locator("#aiQuestion").fill("Привет")
        page.locator("#aiAsk").click()
        expect(page.locator("#aiAnswer")).to_have_text("<svg onload=alert(1)> Привет")
        expect(page.locator("#aiAnswer svg")).to_have_count(0)
        page.locator("nav a[href='#notes']").click()
        page.locator("#noteTitle").fill("Несохранённая заметка")
        page.locator("#noteBody").fill("Не терять")
        page.locator("nav a[href='#home']").click()
        page.once("dialog",lambda d:d.dismiss())
        page.locator("#aiToNote").click()
        expect(page.locator("#home")).to_be_visible()
        page.locator("nav a[href='#notes']").click()
        expect(page.locator("#noteBody")).to_have_value("Не терять")
        page.locator("nav a[href='#home']").click()
        page.once("dialog",lambda d:d.accept())
        page.locator("#aiToNote").click()
        expect(page.locator("#notes")).to_be_visible()
        expect(page.locator("#noteBody")).to_have_value("Модель: test:latest\nВопрос: Привет\n\nОтвет (не проверен):\n<svg onload=alert(1)> Привет")
        page.locator("#noteSave").click()
        expect(page.locator("#noteList option")).to_have_count(1)
        page.locator("nav a[href='#home']").click()
        expect(page.locator("#home")).to_be_visible()
        page.locator("nav a[href='#notes']").click()
        page.locator("#noteNew").click()
        page.locator("#noteTitle").fill("Договор поставки")
        page.locator("#noteBody").fill("Оплата через 10 дней.")
        page.locator("#noteSave").click()
        page.locator("nav a[href='#home']").click()
        page.locator("#aiQuestion").fill("Когда оплата?")
        page.locator("#aiKnowledge > summary").click()
        page.locator("#aiQuestion").fill("денежное обязательство")
        page.locator("#knowledgeBrowse").click()
        expect(page.locator("#knowledgeResults input")).to_have_count(2)
        page.locator("#semanticPanel > summary").click()
        page.locator("#semanticModel").select_option("embed:latest")
        expect(page.locator("#semanticRun")).to_be_disabled()
        page.locator("#knowledgeResults input").nth(0).check()
        page.locator("#knowledgeResults input").nth(1).check()
        assert not embed_calls
        page.locator("#semanticRun").click()
        expect(page.locator("#semanticResults li")).to_have_count(2)
        expect(page.locator("#semanticResults li").first).to_contain_text("Договор поставки")
        assert len(embed_calls)==1 and len(embed_calls[0])==3 and embed_calls[0][0]=="денежное обязательство"
        page.locator("#knowledgeResults input").nth(0).uncheck()
        expect(page.locator("#semanticResults li")).to_have_count(0)
        page.once("dialog",lambda d:d.dismiss())
        page.locator("#semanticFull").click()
        assert len(embed_calls)==1
        page.once("dialog",lambda d:d.accept())
        page.locator("#semanticFull").click()
        expect(page.locator("#knowledgeStatus")).to_contain_text("Лучшие фрагменты полного текста")
        assert len(embed_calls)==2
        expect(page.locator("#knowledgeResults input:checked")).to_have_count(0)
        expect(page.locator("#knowledgeAsk")).to_be_disabled()
        page.locator("#aiQuestion").fill("договорами")
        page.locator("#knowledgeMorphology").uncheck()
        page.locator("#knowledgeFind").click()
        expect(page.locator("#knowledgeResults input")).to_have_count(0)
        page.locator("#knowledgeMorphology").check()
        page.locator("#knowledgeFind").click()
        expect(page.locator("#knowledgeResults input")).to_have_count(1)
        expect(page.locator("#knowledgeResults")).to_contain_text("Договор поставки")
        page.locator("#knowledgeResults input").check()
        page.locator("#knowledgeMorphology").uncheck()
        expect(page.locator("#knowledgeResults input")).to_have_count(0)
        expect(page.locator("#knowledgeAsk")).to_be_disabled()
        page.locator("#knowledgeMorphology").check()
        page.locator("#aiQuestion").fill("Когда оплата?")
        page.locator("#knowledgeFind").click()
        expect(page.locator("#knowledgeResults input")).to_have_count(1)
        expect(page.locator("#knowledgeAsk")).to_be_disabled()
        assert calls==["Привет"],calls
        page.locator("#knowledgeResults input").check()
        page.locator("nav a[href='#notes']").click()
        page.locator("#noteBody").fill("Оплата через 12 дней.")
        page.locator("#noteSave").click()
        page.locator("nav a[href='#home']").click()
        expect(page.locator("#knowledgeResults input")).to_have_count(0)
        expect(page.locator("#knowledgeAsk")).to_be_disabled()
        page.locator("#knowledgeFind").click()
        expect(page.locator("#knowledgeResults")).to_contain_text("Оплата через 12 дней.")
        page.locator("#knowledgeResults input").check()
        page.locator("#knowledgeAsk").click()
        expect(page.locator("#aiAnswer")).to_have_text("<svg onload=alert(1)> Привет")
        assert "Оплата через 12 дней." in calls[-1] and "Когда оплата?" in calls[-1]
        assert "Несохранённая заметка" not in calls[-1] and "Оплата через 10 дней." not in calls[-1]
        page.locator("nav a[href='#docsearch']").click()
        page.locator("#docFiles").set_input_files({"name":"terms.txt","mimeType":"text/plain","buffer":"Срок оплаты — 12 дней.\nСекретный нерелевантный текст".encode()})
        page.locator("#docQuery").fill("Срок оплаты")
        page.locator("#docRun").click()
        expect(page.locator("#docSave")).to_be_enabled()
        page.locator("#docRows .clip-ai").click()
        expect(page.locator("#home")).to_be_visible()
        expect(page.locator("#documentContext")).to_contain_text("terms.txt")
        page.locator("#aiQuestion").fill("Какой срок?")
        expect(page.locator("#knowledgeAsk")).to_be_disabled()
        page.locator("#documentContext input").check()
        expect(page.locator("#knowledgeBudget")).to_contain_text("1 / 4")
        page.locator("#knowledgePreview summary").click()
        expect(page.locator("#knowledgePayload")).to_contain_text("terms.txt")
        assert "Секретный нерелевантный текст" not in page.locator("#knowledgePayload").inner_text()
        page.locator("#aiQuestion").fill("Какой срок оплаты?")
        expect(page.locator("#knowledgeAsk")).to_be_disabled()
        expect(page.locator("#documentContext input")).not_to_be_checked()
        page.locator("#documentContext input").check()
        preview=page.locator("#knowledgePayload").text_content()
        page.locator("#knowledgeAsk").click()
        expect(page.locator("#aiAnswer")).to_have_text("<svg onload=alert(1)> Привет")
        assert "terms.txt" in calls[-1] and "Срок оплаты — 12 дней." in calls[-1]
        assert "Секретный нерелевантный текст" not in calls[-1]
        assert calls[-1]==preview
        page.locator("#aiToNote").click()
        expect(page.locator("#noteTitle")).to_have_value("Ответ ИИ: Какой срок оплаты?")
        assert preview in page.locator("#noteBody").input_value()
        page.locator("#noteSave").click()
        page.locator("nav a[href='#home']").click()
        page.locator("#documentContext .context-remove").click()
        expect(page.locator("#documentContext input")).to_have_count(0)
        page.locator("#aiQuestion").fill("bad route")
        expect(page.locator("#aiToNote")).to_be_disabled()
        page.locator("#aiRoute").click()
        expect(page.locator("#aiAnswer")).to_contain_text("вручную")
        expect(page.locator("#aiSuggestion a")).to_have_count(0)
        page.locator("#aiQuestion").fill("Создай заметку")
        page.locator("#aiRoute").click()
        expect(page.locator("#aiSuggestion a")).to_have_attribute("href","#notes")
        expect(page.locator("#home")).to_be_visible()
        page.locator("#aiSuggestion a").click()
        expect(page.locator("#notes")).to_be_visible()
        assert len(calls)==5 and calls[0]=="Привет" and calls[3:]==["bad route","Создай заметку"],calls
        assert not errors,errors
        assert not blocked,blocked
        assert page.evaluate("()=>document.documentElement.scrollWidth<=innerWidth")
        browser.close()
finally:
    proc.terminate()
    try:proc.wait(timeout=5)
    except subprocess.TimeoutExpired:proc.kill();proc.wait()
    server.shutdown();server.server_close()
print("PASS local AI browser-to-server-to-mock-Ollama, explicit navigation and literal output")
