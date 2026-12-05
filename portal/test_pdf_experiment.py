"""Offline PDF search and page provenance, using generated text-layer fixtures."""
from pathlib import Path
import io
import json
from playwright.sync_api import sync_playwright,expect
from reportlab.pdfgen import canvas
from reportlab.lib.pdfencrypt import StandardEncryption
from contextlib import contextmanager
import subprocess,sys,queue,threading,os
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont

ROOT = Path(__file__).resolve().parents[1]
def fixture(password=False):
    buf=io.BytesIO()
    c=canvas.Canvas(buf,encrypt=StandardEncryption('secret') if password else None)
    c.drawString(72,720,"Contract Alpha")
    c.showPage()
    c.drawString(72,720,"Contract Beta")
    c.save()
    return buf.getvalue()

def page_fixture(pages,blank=False):
    buf=io.BytesIO()
    c=canvas.Canvas(buf)
    for n in range(pages):
        if not blank:c.drawString(72,720,"Contract "+str(n))
        c.showPage()
    c.save()
    return buf.getvalue()

@contextmanager
def serve_executable(exe):
    # No Ollama needed for PDF search: deliberately point to an unused local port.
    proc=subprocess.Popen([str(Path(exe).resolve()),"local","embedded"],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,encoding="utf-8",env={**os.environ,"NEXUS_OLLAMA_URL":"http://127.0.0.1:1"})
    try:
        lines=queue.Queue()
        threading.Thread(target=lambda:lines.put(proc.stdout.readline()),daemon=True).start()
        line=lines.get(timeout=15)
        assert line.startswith("Open NEXUS in your browser: http://127.0.0.1:"),line
        yield line.split(": ",1)[1].strip()
    finally:
        proc.terminate()
        try:proc.wait(timeout=5)
        except subprocess.TimeoutExpired:proc.kill();proc.wait()

def cyrillic_fixture():
    fonts=[Path("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"),Path(os.environ.get("WINDIR","C:/Windows"))/"Fonts/arial.ttf"]
    font=next((x for x in fonts if x.is_file()),None)
    assert font is not None,"Cyrillic test font unavailable"
    pdfmetrics.registerFont(TTFont("NexusTest",str(font)))
    buf=io.BytesIO()
    c=canvas.Canvas(buf)
    c.setFont("NexusTest",14)
    c.drawString(72,720,"Договор поставки")
    c.save()
    return buf.getvalue()

with serve_executable(sys.argv[1]) as url, sync_playwright() as p:
    browser=p.chromium.launch(headless=True)
    page=browser.new_page(accept_downloads=True)
    network=[]
    diagnostics=[]
    page.on("console",lambda msg:diagnostics.append(msg.type+": "+msg.text))
    page.on("pageerror",lambda err:diagnostics.append(str(err)))
    allowed={url,url+"pdf.mjs",url+"pdf.worker.mjs",url+"favicon.ico"}
    def route(r):
        if r.request.url.startswith(("http:","https:")) and r.request.url not in allowed:
            network.append(r.request.url)
            r.abort()
        else:r.continue_()
    page.route("**/*",route)
    page.goto(url)
    page.locator("nav a[href='#docsearch']").click()
    page.locator("#docFiles").set_input_files([
        {"name":"contract.pdf","mimeType":"application/pdf","buffer":fixture()},
        {"name":"broken.pdf","mimeType":"application/pdf","buffer":b"invalid PDF"},
        {"name":"encrypted.pdf","mimeType":"application/pdf","buffer":fixture(password=True)},
        {"name":"blank.pdf","mimeType":"application/pdf","buffer":page_fixture(1,blank=True)},
        {"name":"too-many-pages.pdf","mimeType":"application/pdf","buffer":page_fixture(101)},
    ])
    page.locator("#docQuery").fill("Contract")
    page.locator("#docRun").click()
    expect(page.locator("#docSave")).to_be_enabled(timeout=100000)
    with page.expect_download() as d:page.locator("#docSave").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert report["checked"]==1 and report["matchedLines"]==2,(report,diagnostics[-20:])
    assert [r["page"] for r in report["rows"]]==[1,2],report
    skipped={r["file"]:r["reason"] for r in report["skipped"]}
    assert set(skipped)=={"broken.pdf","encrypted.pdf","blank.pdf","too-many-pages.pdf"},report
    assert "паролем" in skipped["encrypted.pdf"],report
    assert "OCR" in skipped["blank.pdf"],report
    assert "100 страниц" in skipped["too-many-pages.pdf"],report
    expect(page.locator("#docRows .clip-note")).to_have_count(2)
    expect(page.locator("#docRows .clip-ai")).to_have_count(2)
    page.locator("#docRows .clip-ai").last.click()
    expect(page.locator("#home")).to_be_visible()
    expect(page.locator("#documentContext")).to_contain_text("стр. 2")
    expect(page.locator("#documentContext")).to_contain_text("Contract Beta")
    expect(page.locator("#documentContext input")).not_to_be_checked()
    page.locator("#documentContextClear").click()
    page.locator("nav a[href='#docsearch']").click()
    page.locator("#docRows .clip-note").last.click()
    expect(page.locator("#notes")).to_be_visible()
    assert "Страница: 2" in page.locator("#noteBody").input_value()
    assert "Contract Beta" in page.locator("#noteBody").input_value()
    page.locator("nav a[href='#docsearch']").click()
    page.locator("#docFiles").set_input_files({"name":"russian.pdf","mimeType":"application/pdf","buffer":cyrillic_fixture()})
    page.locator("#docQuery").fill("Договор")
    page.locator("#docRun").click()
    expect(page.locator("#docSave")).to_be_enabled(timeout=30000)
    with page.expect_download() as d:page.locator("#docSave").click()
    russian=json.loads(Path(d.value.path()).read_bytes())
    assert russian["checked"]==1 and russian["matchedLines"]==1,russian
    assert russian["rows"][0]["page"]==1 and "Договор поставки" in russian["rows"][0]["snippet"],russian
    assert not network,network
    browser.close()
print("PASS offline PDF text search, page provenance and malformed input")
