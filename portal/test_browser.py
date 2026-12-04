from pathlib import Path
import tempfile,zipfile,json
from playwright.sync_api import sync_playwright
ROOT=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as folder, sync_playwright() as p:
    browser=p.chromium.launch(headless=True)
    page=browser.new_page(viewport={"width":390,"height":844},accept_downloads=True)
    errors=[];network=[]
    page.on("pageerror",lambda e:errors.append(str(e)))
    def route(r):
        if r.request.url.startswith(("http:","https:")):
            network.append(r.request.url);r.abort()
        else:r.continue_()
    page.route("**/*",route)
    page.goto((ROOT/"portal/index.html").as_uri())
    page.locator("#source").fill("id;name\n001;Анна\n002;Борис")
    page.locator("#convertBtn").click()
    assert json.loads(page.locator("#result").input_value())[0]["id"]=="001"
    assert page.locator("#quality tbody tr").count()==2
    with page.expect_download() as d:page.locator("#saveTable").click()
    assert json.loads(Path(d.value.path()).read_text())[1]["name"]=="Борис"
    page.locator("#source").fill("x,y\n=1,2")
    assert page.locator("#saveTable").is_disabled()
    page.locator("#to").select_option("tsv");page.locator("#convertBtn").click()
    assert page.locator("#saveTable").is_disabled()
    page.locator("#files").set_input_files([{"name":"А.txt","mimeType":"text/plain","buffer":b"alpha"},{"name":"B.txt","mimeType":"text/plain","buffer":b"beta"}])
    page.locator("#prefix").fill("Копия_");page.locator("#number").check();page.locator("#preview").click()
    assert page.locator("#renameRows tbody tr").count()==2
    with page.expect_download() as d:page.locator("#zipBtn").click()
    with zipfile.ZipFile(d.value.path()) as z:
        assert z.testzip() is None
        assert z.namelist()==["001_Копия_А.txt","002_Копия_B.txt"]
        assert z.read(z.namelist()[0])==b"alpha" and z.read(z.namelist()[1])==b"beta"
    page.locator("#prefix").fill("../");page.locator("#preview").click()
    assert page.locator("#zipBtn").is_disabled()
    page.locator("#dupFiles").set_input_files([{"name":"a.txt","mimeType":"text/plain","buffer":b"alpha"},{"name":"copy.txt","mimeType":"text/plain","buffer":b"alpha"},{"name":"other.txt","mimeType":"text/plain","buffer":b"bravo"},{"name":"empty.txt","mimeType":"text/plain","buffer":b""},{"name":"empty-copy.txt","mimeType":"text/plain","buffer":b""}])
    page.locator("#dupScan").click()
    page.wait_for_function("!document.getElementById('dupSave').disabled")
    assert page.locator("#dupRows tbody tr").count()==4
    with page.expect_download() as d:page.locator("#dupSave").click()
    report=json.loads(Path(d.value.path()).read_text())
    assert report["checked"]==5 and report["duplicateGroups"]==2
    assert report["duplicateCopies"]==2 and report["duplicateBytes"]==5
    assert report["hashed"]==5
    assert sorted(g["size"] for g in report["groups"])==[0,5]
    page.locator("#dupFiles").set_input_files([])
    assert page.locator("#dupSave").is_disabled()
    for width in (390,1280):
        page.set_viewport_size({"width":width,"height":844})
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    assert not errors,errors
    assert not network,network
    browser.close()
print("PASS portal conversion, risk guard, ZIP contents, responsive layout and offline browser")
