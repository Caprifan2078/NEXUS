"""Offline PDF search and page provenance, using generated text-layer fixtures."""
from pathlib import Path
import io
import json
from playwright.sync_api import sync_playwright,expect
from reportlab.pdfgen import canvas
from reportlab.lib.pdfencrypt import StandardEncryption
from serve_pdf_experiment import serve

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

with serve(ROOT / 'dist/pdf-workspace') as url, sync_playwright() as p:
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
    page.locator("#docRows .clip-note").last.click()
    assert "Страница: 2" in page.locator("#noteBody").input_value()
    assert "Contract Beta" in page.locator("#noteBody").input_value()
    assert not network,network
    browser.close()
print("PASS offline PDF text search, page provenance and malformed input")
