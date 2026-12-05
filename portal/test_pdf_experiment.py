"""Offline PDF search and page provenance, using generated text-layer fixtures."""
from pathlib import Path
import io
import json
from playwright.sync_api import sync_playwright
from reportlab.pdfgen import canvas
from reportlab.lib.pdfencrypt import StandardEncryption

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

with sync_playwright() as p:
    browser=p.chromium.launch(headless=True)
    page=browser.new_page(accept_downloads=True)
    network=[]
    def route(r):
        if r.request.url.startswith(("http:","https:")):
            network.append(r.request.url)
            r.abort()
        else:r.continue_()
    page.route("**/*",route)
    page.goto((ROOT/"dist/NEXUS-PDF-experiment.html").as_uri())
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
    page.wait_for_function("!document.getElementById('docSave').disabled",timeout=100000)
    with page.expect_download() as d:page.locator("#docSave").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert report["checked"]==1 and report["matchedLines"]==2,report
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
