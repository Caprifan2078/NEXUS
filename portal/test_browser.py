from pathlib import Path
import tempfile,zipfile,json,sys
from playwright.sync_api import sync_playwright,expect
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
    entry=Path(sys.argv[1]).resolve() if len(sys.argv)>1 else ROOT/"portal/index.html"
    # Stub only the native file chooser for deterministic browser testing.
    page.add_init_script("""Object.defineProperty(window,'showSaveFilePicker',{configurable:true,value:async()=>{
      if(window.nexusTestSaveMode==='cancel')throw new DOMException('cancel','AbortError');
      let pending;
      return {kind:'file',name:'verified.json',createWritable:async()=>({write:async v=>{pending=v},close:async()=>{window.nexusTestSaved=pending},abort:async()=>{}}),getFile:async()=>window.nexusTestSaveMode==='corrupt'?new Blob(['bad']):window.nexusTestSaved};
    }});""")
    page.goto(entry.as_uri())
    expect(page.locator("#home")).to_be_visible(timeout=5000)
    expect(page.locator("#convert")).to_be_hidden(timeout=5000)
    assert page.locator("#home .home-grid a").count()==20
    page.locator("nav a[href='#notes']").click()
    expect(page.locator("#notes")).to_be_visible()
    page.locator("#notes .tool-pin-row button").click()
    expect(page.locator("#notes .tool-pin-row button")).to_have_attribute("aria-pressed","true")
    page.locator("nav a[href='#home']").click()
    expect(page.locator("#shortcutPins a[href='#notes']")).to_be_visible()
    expect(page.locator("#shortcutRecent a[href='#notes']")).to_be_visible()
    page.locator("#shortcutPins a[href='#notes']").click()
    expect(page.locator("#notes")).to_be_visible()
    page.locator("#notes .tool-pin-row button").click()
    page.locator("nav a[href='#home']").click()
    expect(page.locator("#shortcutPins a")).to_have_count(0)
    page.once("dialog",lambda d:d.accept())
    page.locator("#shortcutClear").click()
    expect(page.locator("#shortcutRecent a")).to_have_count(0)
    page.once("dialog",lambda d:d.accept())
    page.locator("#shortcutImport").set_input_files({"name":"settings.json","mimeType":"application/json","buffer":b'{"version":1,"pins":["notes","invalid"],"recent":["convert"]}'})
    expect(page.locator("#shortcutPins a[href='#notes']")).to_be_visible()
    with page.expect_download() as d:page.locator("#shortcutExport").click()
    exported=json.loads(Path(d.value.path()).read_bytes())
    assert exported=={"version":1,"pins":["notes"],"recent":["convert"]}
    page.locator("#shortcutImport").set_input_files({"name":"bad.json","mimeType":"application/json","buffer":b"{}"})
    expect(page.locator("#shortcutStatus")).to_contain_text("Некорректный формат")
    expect(page.locator("#shortcutPins a[href='#notes']")).to_be_visible()
    assert page.locator("#toolCatalog .tool-group:visible").count()==3
    page.locator('[data-category="files"]').click()
    assert page.locator(".home-grid a:visible").count()==5
    assert page.locator('[data-category="files"]').get_attribute("aria-pressed")=="true"
    page.locator("#toolSearch").fill("снимки")
    assert page.locator(".home-grid a:visible").count()==1
    page.locator("#toolSearch").press("Enter")
    expect(page.locator("#snapshotdiff")).to_be_visible()
    page.locator("nav a[href='#home']").click()
    page.locator('[data-category="data"]').click()
    assert page.locator(".home-grid a:visible").count()==0
    expect(page.locator("#toolCount")).to_contain_text("Ничего не найдено")
    page.locator("#toolSearch").press("Escape")
    assert page.locator(".home-grid a:visible").count()==20
    assert page.locator('[data-category="all"]').get_attribute("aria-pressed")=="true"
    page.locator('[data-category="knowledge"]').click()
    assert page.locator(".home-grid a:visible").count()==4
    page.locator('[data-category="all"]').click()
    page.locator("#toolSearch").fill("ＪＳＯＮ")
    assert page.locator(".home-grid a:visible").count()==2
    page.locator("#toolSearch").press("Escape")
    page.locator("#taskRequest").fill("найди одинаковые файлы")
    page.locator("#taskSuggest").click()
    assert page.locator("#taskSuggestions a").count()==1
    assert page.locator("#taskSuggestions a").get_attribute("href")=="#duplicates"
    expect(page.locator("#home")).to_be_visible(timeout=5000)
    page.locator("#taskRequest").fill("удали дубликаты")
    assert page.locator("#taskSuggestions a").count()==0
    page.locator("#taskRequest").press("Enter")
    assert page.locator("#taskSuggestions a").count()==0
    page.locator("#taskRequest").fill("найди дубликаты и создай заметку")
    page.locator("#taskSuggest").click()
    assert page.locator("#taskSuggestions a").count()==2
    page.locator("#taskSuggestions a[href='#notes']").click()
    expect(page.locator("#notes")).to_be_visible(timeout=5000)
    page.locator("nav a[href='#home']").click()
    page.locator("#toolSearch").fill("дубликаты")
    assert page.locator(".home-grid a:visible").count()==2
    page.locator("#toolSearch").fill("несуществующий инструмент")
    assert page.locator(".home-grid a:visible").count()==0
    page.locator("#toolSearch").press("Escape")
    assert page.locator(".home-grid a:visible").count()==20
    page.locator("#toolCatalog a[href='#convert']").click()
    expect(page.locator("#convert")).to_be_visible(timeout=5000)
    page.locator("#source").fill("id;name\n001;Анна\n002;Борис")
    page.locator("#convertBtn").click()
    assert json.loads(page.locator("#result").input_value())[0]["id"]=="001"
    assert page.locator("#quality tbody tr").count()==2
    with page.expect_download() as d:page.locator("#saveTable").click()
    assert json.loads(Path(d.value.path()).read_text(encoding='utf-8'))[1]["name"]=="Борис"
    page.locator("#source").fill("x,y\n=1,2")
    assert page.locator("#saveTable").is_disabled()
    page.locator("#to").select_option("tsv");page.locator("#convertBtn").click()
    assert page.locator("#saveTable").is_disabled()
    page.locator("nav a[href='#rename']").click()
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
    page.locator("nav a[href='#duplicates']").click()
    page.locator("#dupFiles").set_input_files([{"name":"a.txt","mimeType":"text/plain","buffer":b"alpha"},{"name":"copy.txt","mimeType":"text/plain","buffer":b"alpha"},{"name":"other.txt","mimeType":"text/plain","buffer":b"bravo"},{"name":"empty.txt","mimeType":"text/plain","buffer":b""},{"name":"empty-copy.txt","mimeType":"text/plain","buffer":b""}])
    page.locator("#dupScan").click()
    expect(page.locator("#dupSave")).to_be_enabled(timeout=30000)
    assert page.locator("#dupRows tbody tr").count()==4
    with page.expect_download() as d:page.locator("#dupSave").click()
    report=json.loads(Path(d.value.path()).read_text(encoding='utf-8'))
    assert report["checked"]==5 and report["duplicateGroups"]==2
    assert report["duplicateCopies"]==2 and report["duplicateBytes"]==5
    assert report["hashed"]==5
    assert sorted(g["size"] for g in report["groups"])==[0,5]
    page.locator("#dupFiles").set_input_files([])
    assert page.locator("#dupSave").is_disabled()
    page.locator("nav a[href='#integrity']").click()
    page.locator("#hashFiles").set_input_files([{"name":"a.txt","mimeType":"text/plain","buffer":b"alpha"},{"name":"b.txt","mimeType":"text/plain","buffer":b"beta"}])
    page.locator("#hashRun").click()
    expect(page.locator("#hashSave")).to_be_enabled(timeout=30000)
    with page.expect_download() as d:page.locator("#hashSave").click()
    manifest=Path(d.value.path()).read_bytes()
    import hashlib
    assert json.loads(manifest)["files"][0]["sha256"]==hashlib.sha256(b"alpha").hexdigest()
    page.locator("#hashManifest").set_input_files({"name":"manifest.json","mimeType":"application/json","buffer":manifest})
    page.locator("#hashFiles").set_input_files([{"name":"a.txt","mimeType":"text/plain","buffer":b"changed"},{"name":"c.txt","mimeType":"text/plain","buffer":b"gamma"}])
    page.locator("#hashRun").click()
    expect(page.locator("#hashSave")).to_be_enabled(timeout=30000)
    assert [r.inner_text() for r in page.locator("#hashRows tbody tr td:nth-child(2)").all()]==["Изменён","Новый","Отсутствует"]
    page.locator("nav a[href='#convert']").click()
    assert page.locator("#source").input_value()=="x,y\n=1,2"
    expect(page.locator("#integrity")).to_be_hidden(timeout=5000)
    page.go_back()
    expect(page.locator("#integrity")).to_be_visible(timeout=5000)
    assert page.locator("#hashRows tbody tr").count()==3
    page.locator("#hashManifest").set_input_files({"name":"bad.json","mimeType":"application/json","buffer":b"null"})
    page.locator("#hashRun").click()
    expect(page.locator("#hashStatus")).to_contain_text("Неверный формат",timeout=30000)
    assert page.locator("#hashSave").is_disabled()
    page.locator("#hashManifest").set_input_files({"name":"manifest.json","mimeType":"application/json","buffer":manifest})
    page.locator("#hashRun").click()
    expect(page.locator("#hashSave")).to_be_enabled(timeout=30000)
    page.locator("nav a[href='#textdiff']").click()
    page.locator("#diffBefore").fill("Привет\nстарый")
    page.locator("#diffAfter").fill("Привет\n<svg onload=alert(1)>")
    page.locator("#diffRun").click()
    assert page.locator("#diffRows tbody tr").count()==3
    assert page.locator("#diffRows svg").count()==0
    assert page.locator("#diffRows .diff-added td:last-child").inner_text()=="<svg onload=alert(1)>"
    with page.expect_download() as d:page.locator("#diffSave").click()
    report=json.loads(Path(d.value.path()).read_text(encoding='utf-8'))
    assert (report["added"],report["removed"],report["unchanged"])==(1,1,1)
    page.locator("#diffAfter").fill("Другой текст")
    assert page.locator("#diffSave").is_disabled()
    page.locator("nav a[href='#docsearch']").click()
    page.locator("#docFiles").set_input_files([{"name":"a.txt","mimeType":"text/plain","buffer":"Привет\nМИР".encode()},{"name":"b.txt","mimeType":"text/plain","buffer":"мир".encode()}])
    page.locator("#docQuery").fill("мир")
    page.locator("#docRun").click()
    expect(page.locator("#docSave")).to_be_enabled(timeout=30000)
    assert page.locator("#docRows tbody tr").count()==2
    with page.expect_download() as d:page.locator("#docSave").click()
    report=json.loads(Path(d.value.path()).read_text(encoding='utf-8'))
    assert report["matchedLines"]==2
    page.locator("#docCase").check()
    assert page.locator("#docSave").is_disabled()
    page.locator("nav a[href='#notes']").click()
    page.locator("#noteTitle").fill("Договор")
    page.locator("#noteBody").fill("Привет <svg onload=alert(1)>")
    assert page.locator("#noteExport").is_disabled()
    page.locator("#noteSave").click()
    assert page.locator("#noteList option").count()==1
    page.evaluate("window.nexusTestSaveMode='cancel'")
    page.locator("#noteWriteFile").click()
    expect(page.locator("#noteStatus")).to_contain_text("отменено",timeout=30000)
    page.evaluate("window.nexusTestSaveMode='corrupt'")
    page.locator("#noteWriteFile").click()
    expect(page.locator("#noteStatus")).to_contain_text("не подтверждена",timeout=30000)
    page.evaluate("window.nexusTestSaveMode='ok'")
    page.locator("#noteWriteFile").click()
    expect(page.locator("#noteStatus")).to_contain_text("записан и проверен",timeout=30000)
    saved=page.evaluate("async()=>JSON.parse(await window.nexusTestSaved.text())")
    assert saved["notes"][0]["body"]=="Привет <svg onload=alert(1)>"
    with page.expect_download() as d:page.locator("#noteExport").click()
    expect(page.locator("#noteBackupConfirm")).to_be_visible(timeout=5000)
    page.locator("#noteBackupConfirm").click()
    expect(page.locator("#noteBackupConfirm")).to_be_hidden(timeout=5000)
    backup=Path(d.value.path()).read_bytes()
    book=json.loads(backup)
    assert book["notes"][0]["body"]=="Привет <svg onload=alert(1)>"
    page.locator("#noteQuery").fill("нет совпадений")
    assert page.locator("#noteList").input_value()==book["notes"][0]["id"]
    page.locator("#noteQuery").fill("привет")
    assert page.locator("#noteList option").count()==1
    page.locator("#noteQuery").fill("")
    page.locator("#noteImport").set_input_files({"name":"notes.json","mimeType":"application/json","buffer":backup})
    expect(page.locator("#noteStatus")).to_contain_text("Добавлено заметок: 0",timeout=30000)
    book["notes"][0]["title"]="Конфликт"
    page.locator("#noteImport").set_input_files({"name":"conflict.json","mimeType":"application/json","buffer":json.dumps(book).encode()})
    expect(page.locator("#noteStatus")).to_contain_text("Конфликт ID",timeout=30000)
    assert page.locator("#noteList option").first.inner_text()=="Договор"
    page.once("dialog",lambda d:d.accept())
    page.locator("#noteDelete").click()
    assert page.locator("#noteList option").count()==0
    page.locator("#noteImport").set_input_files({"name":"notes.json","mimeType":"application/json","buffer":backup})
    expect(page.locator("#noteStatus")).to_contain_text("Добавлено заметок: 1",timeout=30000)
    assert page.locator("#noteList option").count()==1
    with page.expect_download() as d:page.locator("#noteExport").click()
    page.locator("#noteBackupConfirm").click()
    # DOCX: standard ZIP compression, split text runs, table content and invalid input.
    import io
    def docx_fixture(xml, method=zipfile.ZIP_DEFLATED):
        buf=io.BytesIO()
        with zipfile.ZipFile(buf,"w",compression=method) as z:
            z.writestr("word/document.xml",xml)
        return buf.getvalue()
    ns="http://schemas.openxmlformats.org/wordprocessingml/2006/main"
    xml=f'<w:document xmlns:w="{ns}"><w:body><w:p><w:r><w:t>Дого</w:t></w:r><w:r><w:t>вор</w:t></w:r></w:p><w:tbl><w:tr><w:tc><w:p><w:r><w:t>Договор в таблице</w:t></w:r></w:p></w:tc></w:tr></w:tbl></w:body></w:document>'
    page.locator("nav a[href='#docsearch']").click()
    class NonSeekable(io.BytesIO):
        def seek(self,*args):raise io.UnsupportedOperation("seek")
    descriptor_stream=NonSeekable()
    with zipfile.ZipFile(descriptor_stream,"w",compression=zipfile.ZIP_DEFLATED) as z:
        z.writestr("word/document.xml",xml)
    descriptor=descriptor_stream.getvalue()
    corrupt_descriptor=bytearray(descriptor)
    corrupt_descriptor[descriptor.index(b"PK\x07\x08")+4]^=1
    corrupt_local=bytearray(descriptor)
    corrupt_local[14]=1
    stored=docx_fixture(xml,zipfile.ZIP_STORED)
    corrupted=stored.replace("Дого".encode(),"Дега".encode(),1)
    assert corrupted!=stored and len(corrupted)==len(stored)
    malformed=xml.replace("<w:t>Дого</w:t>","<w:t><w:t>Дого</w:t></w:t>")
    fixtures=[("descriptor.docx",descriptor),("descriptor-crc.docx",bytes(corrupt_descriptor)),("local-crc.docx",bytes(corrupt_local)),("crc.docx",corrupted),("nested.docx",docx_fixture(malformed)),("word.docx",docx_fixture(xml)),("store.docx",docx_fixture(xml,zipfile.ZIP_STORED)),("bad.docx",b"not a zip"),("doctype.docx",docx_fixture('<!DOCTYPE x>'+xml)),("bomb.docx",docx_fixture("x"*(2*1024*1024+1)))]
    page.locator("#docFiles").set_input_files([{"name":n,"mimeType":"application/vnd.openxmlformats-officedocument.wordprocessingml.document","buffer":data} for n,data in fixtures])
    page.locator("#docQuery").fill("Договор")
    page.locator("#docCase").uncheck()
    page.locator("#docRun").click()
    expect(page.locator("#docSave")).to_be_enabled(timeout=30000)
    with page.expect_download() as d:page.locator("#docSave").click()
    word=json.loads(Path(d.value.path()).read_bytes())
    assert word["checked"]==3 and word["matchedLines"]==6 and len(word["skipped"])==7
    assert [r["snippet"] for r in word["rows"]]==["Договор","Договор в таблице"]*3
    assert {x["file"] for x in word["skipped"]}=={"descriptor-crc.docx","local-crc.docx","crc.docx","nested.docx","bad.docx","doctype.docx","bomb.docx"}
    page.locator("#docFiles").set_input_files([{"name":"a.txt","mimeType":"text/plain","buffer":"Привет\nМИР".encode()},{"name":"b.txt","mimeType":"text/plain","buffer":"мир".encode()}])
    page.locator("#docQuery").fill("мир")
    # Search-to-notes workflow: source metadata, draft protection and no implicit save.
    page.locator("nav a[href='#docsearch']").click()
    page.locator("#docCase").uncheck()
    page.locator("#docRun").click()
    expect(page.locator("#docSave")).to_be_enabled(timeout=30000)
    page.locator("#docRows .clip-note").first.click()
    expect(page.locator("#notes")).to_be_visible(timeout=5000)
    assert "a.txt" in page.locator("#noteBody").input_value()
    assert "Строка: 2" in page.locator("#noteBody").input_value()
    assert "МИР" in page.locator("#noteBody").input_value()
    assert page.locator("#noteList option").count()==1
    page.locator("#noteBody").fill("Несохранённый черновик")
    page.locator("nav a[href='#docsearch']").click()
    page.once("dialog",lambda d:d.dismiss())
    page.locator("#docRows .clip-note").last.click()
    expect(page.locator("#docsearch")).to_be_visible(timeout=5000)
    page.locator("nav a[href='#notes']").click()
    assert page.locator("#noteBody").input_value()=="Несохранённый черновик"
    page.locator("nav a[href='#docsearch']").click()
    page.once("dialog",lambda d:d.accept())
    page.locator("#docRows .clip-note").last.click()
    assert "b.txt" in page.locator("#noteBody").input_value()
    page.locator("#noteSave").click()
    assert page.locator("#noteList option").count()==2
    with page.expect_download() as d:page.locator("#noteExport").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert any("b.txt" in n["body"] for n in report["notes"])
    page.locator("#noteBackupConfirm").click()
    page.locator("nav a[href='#textwork']").click()
    expect(page.locator("#textwork")).to_be_visible()
    page.locator("#twInput").fill("б\nа\nб\n")
    page.locator("#twOp").select_option("unique")
    page.locator("#twRun").click()
    expect(page.locator("#twOutput")).to_have_value("б\nа\n")
    with page.expect_download() as d:page.locator("#twSave").click()
    assert Path(d.value.path()).read_bytes()=="б\nа\n".encode()
    page.locator("#twInput").fill("<svg onload=alert(1)>")
    expect(page.locator("#twSave")).to_be_disabled()
    page.locator("#twOp").select_option("stats")
    page.locator("#twRun").click()
    expect(page.locator("#twOutput")).to_have_value("<svg onload=alert(1)>")
    page.locator("#twFile").set_input_files({"name":"bad.txt","mimeType":"text/plain","buffer":b"\xff"})
    expect(page.locator("#twStatus")).not_to_have_text("Входные данные изменились.")
    expect(page.locator("#twSave")).to_be_disabled()
    page.locator("nav a[href='#jsonwork']").click()
    expect(page.locator("#jsonwork")).to_be_visible()
    page.locator("#jwInput").fill('{"n":90071992547409931234567890,"s":"<svg onload=alert(1)>"}')
    page.locator("#jwMode").select_option("compact")
    page.locator("#jwRun").click()
    expect(page.locator("#jwOutput")).to_have_value('{"n":90071992547409931234567890,"s":"<svg onload=alert(1)>"}')
    with page.expect_download() as d:page.locator("#jwSave").click()
    assert b"90071992547409931234567890" in Path(d.value.path()).read_bytes()
    page.locator("#jwInput").fill('{"a":1,"\\u0061":2}')
    expect(page.locator("#jwSave")).to_be_disabled()
    page.locator("#jwRun").click()
    expect(page.locator("#jwStatus")).to_contain_text("Повторяющийся ключ")
    expect(page.locator("#jwSave")).to_be_disabled()
    page.locator("nav a[href='#regexwork']").click()
    expect(page.locator("#regexwork")).to_be_visible()
    page.locator("#rxPattern").fill(r"(договор)\s+(\d+)")
    page.locator("#rxI").check()
    page.locator("#rxText").fill("Договор 12, договор 34")
    page.locator("#rxRun").click()
    expect(page.locator("#rxSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#rxSave").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert len(report["rows"])==2 and report["rows"][1]["groups"][1]["text"]=="34"
    page.locator("#rxPattern").fill("(a+)+$")
    page.locator("#rxText").fill("a"*30000+"!")
    expect(page.locator("#rxSave")).to_be_disabled()
    page.locator("#rxRun").click()
    expect(page.locator("#rxStatus")).to_contain_text("Превышено время",timeout=6000)
    expect(page.locator("#rxRun")).to_be_enabled()
    expect(page.locator("#rxSave")).to_be_disabled()
    page.locator("#rxRun").click()
    page.locator("#rxCancel").click()
    expect(page.locator("#rxStatus")).to_have_text("Поиск отменён.")
    page.locator("#rxPattern").fill("(?=.)|$")
    page.locator("#rxText").fill("🌍а")
    page.locator("#rxRun").click()
    expect(page.locator("#rxSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#rxSave").click()
    assert [r["offset"] for r in json.loads(Path(d.value.path()).read_bytes())["rows"]]==[0,2,3]
    page.locator("nav a[href='#inventory']").click()
    expect(page.locator("#inventory")).to_be_visible()
    inventory_dir=Path(folder)/"inventory-fixture"
    (inventory_dir/"nested").mkdir(parents=True)
    (inventory_dir/"nested"/"a.JPG").write_bytes(b"abc")
    (inventory_dir/"b.txt").write_bytes(b"abcd")
    page.locator("#invFolder").set_input_files(str(inventory_dir))
    page.locator("#invRun").click()
    expect(page.locator("#invSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#invSave").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert report["count"]==2 and report["bytes"]==7 and report["root"]=="inventory-fixture"
    assert report["files"][0]["path"]=="inventory-fixture/b.txt"
    assert report["folders"][1]["name"]=="nested"
    page.locator("#invFiles").set_input_files({"name":"other.txt","mimeType":"text/plain","buffer":b"new"})
    expect(page.locator("#invSave")).to_be_disabled()
    page.locator("#invRun").click()
    with page.expect_download() as d:page.locator("#invSave").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert report["mode"]=="files" and report["count"]==1 and report["root"] is None
    page.locator("nav a[href='#snapshotdiff']").click()
    expect(page.locator("#snapshotdiff")).to_be_visible()
    before=report
    after=json.loads(json.dumps(before))
    after["files"][0]["bytes"]=6
    after["bytes"]=6
    for target,data in [("sdBefore",before),("sdAfter",after)]:
        page.locator("#"+target).set_input_files({"name":"snapshot.json","mimeType":"application/json","buffer":json.dumps(data).encode()})
    page.locator("#sdRun").click()
    expect(page.locator("#sdSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#sdSave").click()
    diff=json.loads(Path(d.value.path()).read_bytes())
    assert diff["counts"]["size"]==1 and diff["deltaBytes"]==3
    page.locator("#sdFilter").select_option("added")
    expect(page.locator("#sdRows tbody tr")).to_have_count(0)
    page.locator("#sdAfter").set_input_files({"name":"bad.json","mimeType":"application/json","buffer":b"{}"})
    expect(page.locator("#sdSave")).to_be_disabled()
    page.locator("#sdRun").click()
    expect(page.locator("#sdStatus")).to_contain_text("Некорректный снимок")
    expect(page.locator("#sdSave")).to_be_disabled()
    page.locator("nav a[href='#encoding']").click()
    expect(page.locator("#encoding")).to_be_visible()
    page.locator("#encInput").fill("Привет 🌍")
    page.locator("#encRun").click()
    expect(page.locator("#encSave")).to_be_enabled()
    encoded=page.locator("#encOutput").input_value()
    with page.expect_download() as d:page.locator("#encSave").click()
    assert Path(d.value.path()).read_bytes()==encoded.encode()
    page.locator("#encSwap").click()
    expect(page.locator("#encSave")).to_be_disabled()
    expect(page.locator("#encDirection")).to_have_value("decode")
    page.locator("#encRun").click()
    expect(page.locator("#encOutput")).to_have_value("Привет 🌍")
    page.locator("#encInput").fill("Zh==")
    page.locator("#encRun").click()
    expect(page.locator("#encStatus")).to_contain_text("Неканоническое")
    expect(page.locator("#encSave")).to_be_disabled()
    page.locator("nav a[href='#tableprofile']").click()
    expect(page.locator("#tableprofile")).to_be_visible()
    page.locator("#tpInput").fill("id;цена\n001;12,5\n002;\n001;12,5")
    page.locator("#tpFormat").select_option("scsv")
    page.locator("#tpDecimal").select_option("comma")
    page.locator("#tpPrepare").click()
    expect(page.locator("#tpColumns input")).to_have_count(2)
    page.locator("#tpColumns input").nth(1).check()
    page.locator("#tpRun").click()
    expect(page.locator("#tpSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#tpSave").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert report["blankCells"]==1 and report["duplicateRows"]==1
    assert report["profiles"][0]["numeric"] is None
    assert report["profiles"][1]["numeric"]["sum"]==25
    assert report["profiles"][1]["numeric"]["median"]==12.5
    assert report["profiles"][1]["numeric"]["stddev"]==0
    expect(page.locator("#tpDistribution")).to_be_visible()
    expect(page.locator("#tpHistogram meter")).to_have_count(1)
    expect(page.locator("#tpHistogram meter")).to_have_attribute("value","2")
    page.locator("#tpDecimal").select_option("dot")
    expect(page.locator("#tpSave")).to_be_disabled()
    expect(page.locator("#tpDistribution")).to_be_hidden()
    page.locator("#tpRun").click()
    expect(page.locator("#tpDistribution")).to_be_hidden()
    with page.expect_download() as d:page.locator("#tpSave").click()
    assert json.loads(Path(d.value.path()).read_bytes())["profiles"][1]["numeric"]["invalid"]==2
    page.locator("#tpInput").fill("a,b\n1")
    expect(page.locator("#tpRun")).to_be_disabled()
    page.locator("#tpFormat").select_option("csv")
    page.locator("#tpPrepare").click()
    expect(page.locator("#tpStatus")).to_contain_text("Число полей")
    expect(page.locator("#tpSave")).to_be_disabled()
    page.locator("nav a[href='#decimalcalc']").click()
    expect(page.locator("#decimalcalc")).to_be_visible()
    page.locator("#dcA").fill("0,1")
    page.locator("#dcB").fill("0.2")
    page.locator("#dcRun").click()
    expect(page.locator("#dcOutput")).to_have_value("0.3")
    with page.expect_download() as d:page.locator("#dcSave").click()
    assert Path(d.value.path()).read_bytes()==b"0.3"
    page.locator("#dcReuse").click()
    expect(page.locator("#dcA")).to_have_value("0.3")
    expect(page.locator("#dcSave")).to_be_disabled()
    page.locator("#dcOp").select_option("divide")
    expect(page.locator("#dcDivision")).to_be_visible()
    page.locator("#dcA").fill("1")
    page.locator("#dcB").fill("8")
    page.locator("#dcRun").click()
    expect(page.locator("#dcOutput")).to_have_value("0.12")
    expect(page.locator("#dcStatus")).to_contain_text("округлён")
    page.locator("#dcRounding").select_option("away")
    page.locator("#dcRun").click()
    expect(page.locator("#dcOutput")).to_have_value("0.13")
    page.locator("#dcB").fill("0")
    page.locator("#dcRun").click()
    expect(page.locator("#dcStatus")).to_contain_text("Деление на ноль")
    expect(page.locator("#dcSave")).to_be_disabled()
    page.locator("#dcExpressionPanel > summary").click()
    page.locator("#deInput").fill("1/3*3")
    page.locator("#deRun").click()
    expect(page.locator("#deOutput")).to_have_value("1.00")
    expect(page.locator("#deFraction")).to_have_value("1/1")
    page.locator("#deInput").fill("1/8")
    expect(page.locator("#deSave")).to_be_disabled()
    page.locator("#deRun").click()
    expect(page.locator("#deOutput")).to_have_value("0.12")
    expect(page.locator("#deFraction")).to_have_value("1/8")
    with page.expect_download() as d:page.locator("#deSave").click()
    assert json.loads(Path(d.value.path()).read_bytes())["fraction"]=="1/8"
    page.locator("#deInput").fill("1/(2-2)")
    page.locator("#deRun").click()
    expect(page.locator("#deStatus")).to_contain_text("Деление на ноль")
    expect(page.locator("#deSave")).to_be_disabled()
    page.locator("nav a[href='#tablediff']").click()
    expect(page.locator("#tablediff")).to_be_visible()
    page.locator("#tdA").fill("id,name\n001,А\n002,Б\n003,В")
    page.locator("#tdB").fill("name;id\nАА;001\nВ;003\nГ;004")
    page.locator("#tdFormatB").select_option("scsv")
    page.locator("#tdPrepare").click()
    expect(page.locator("#tdKeys input")).to_have_count(2)
    page.locator("#tdKeys input").nth(0).check()
    page.locator("#tdRun").click()
    expect(page.locator("#tdSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#tdSave").click()
    diff=json.loads(Path(d.value.path()).read_bytes())
    assert diff["counts"]=={"added":1,"removed":1,"changed":1,"same":1}
    assert diff["rows"][0]["changes"][0]["after"]=="АА"
    page.locator("#tdFilter").select_option("added")
    expect(page.locator("#tdRows tbody tr")).to_have_count(1)
    page.locator("#tdB").fill("name;id\nА;001\nБ;001")
    expect(page.locator("#tdSave")).to_be_disabled()
    page.locator("#tdPrepare").click()
    page.locator("#tdKeys input").nth(0).check()
    page.locator("#tdRun").click()
    expect(page.locator("#tdStatus")).to_contain_text("повторный ключ")
    expect(page.locator("#tdSave")).to_be_disabled()
    page.locator("#tdA").fill("id,name\n001,А\n002,Б")
    page.locator("#tdB").fill("price;id\n10;001\n30;003")
    page.locator("#tdPrepare").click()
    expect(page.locator("#tdRun")).to_be_disabled()
    expect(page.locator("#tdKeys input")).to_have_count(1)
    page.locator("#tdKeys input").check()
    page.locator("#tjPanel > summary").click()
    page.locator("#tjMode").select_option("full")
    page.locator("#tjRun").click()
    expect(page.locator("#tjJSON")).to_be_enabled()
    with page.expect_download() as d:page.locator("#tjJSON").click()
    joined=json.loads(Path(d.value.path()).read_bytes())
    assert joined["rows"]==[["001","А","10"],["002","Б",None],["003",None,"30"]]
    with page.expect_download() as d:page.locator("#tjCSV").click()
    assert b'"001"' in Path(d.value.path()).read_bytes()
    page.locator("#tjMode").select_option("inner")
    expect(page.locator("#tjJSON")).to_be_disabled()
    page.locator("#tjRun").click()
    expect(page.locator("#tjRows tbody tr")).to_have_count(1)
    page.locator("#tdB").fill("price;id\n=1+1;001")
    page.locator("#tdPrepare").click()
    page.locator("#tdKeys input").check()
    page.locator("#tjRun").click()
    page.locator("#tjCSV").click()
    expect(page.locator("#tjStatus")).to_contain_text("CSV заблокирован")
    expect(page.locator("#tjJSON")).to_be_enabled()
    page.locator("nav a[href='#datecalc']").click()
    expect(page.locator("#datecalc")).to_be_visible()
    page.locator("#dtStart").fill("2024-02-28")
    page.locator("#dtEnd").fill("2024-03-01")
    page.locator("#dtRun").click()
    expect(page.locator("#dtSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#dtSave").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert report["inclusiveDays"]==3 and report["workingDaysInclusive"]==3
    page.locator("#dtMode").select_option("work")
    expect(page.locator("#dtEndLabel")).to_be_hidden()
    expect(page.locator("#dtSave")).to_be_disabled()
    page.locator("#dtStart").fill("2024-03-01")
    page.locator("#dtOffset").fill("1")
    page.locator("#dtExcluded").fill("2024-03-04")
    page.locator("#dtRun").click()
    expect(page.locator("#dtSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#dtSave").click()
    assert json.loads(Path(d.value.path()).read_bytes())["end"]=="2024-03-05"
    page.locator("#dtIncluded").fill("2024-03-02")
    expect(page.locator("#dtSave")).to_be_disabled()
    page.locator("#dtRun").click()
    with page.expect_download() as d:page.locator("#dtSave").click()
    assert json.loads(Path(d.value.path()).read_bytes())["end"]=="2024-03-02"
    page.locator("#dtExcluded").fill("2024-03-02")
    page.locator("#dtRun").click()
    expect(page.locator("#dtStatus")).to_contain_text("одновременно")
    expect(page.locator("#dtSave")).to_be_disabled()
    page.locator("#dtIncluded").fill("")
    page.locator("#dtExcluded").fill("1900-02-29")
    page.locator("#dtRun").click()
    expect(page.locator("#dtStatus")).to_contain_text("Несуществующая")
    expect(page.locator("#dtSave")).to_be_disabled()
    page.locator("nav a[href='#uuidwork']").click()
    expect(page.locator("#uuidwork")).to_be_visible()
    page.locator("#uuVersion").select_option("7")
    page.locator("#uuCount").fill("3")
    page.locator("#uuGenerate").click()
    expect(page.locator("#uuSave")).to_be_enabled()
    ids=page.locator("#uuOutput").input_value().splitlines()
    assert len(set(ids))==3 and all(x[14]=="7" and x[19] in "89ab" for x in ids)
    with page.expect_download() as d:page.locator("#uuSave").click()
    assert Path(d.value.path()).read_text().splitlines()==ids
    page.locator("#uuCount").fill("1001")
    expect(page.locator("#uuSave")).to_be_disabled()
    page.locator("#uuGenerate").click()
    expect(page.locator("#uuStatus")).to_contain_text("1000")
    page.locator("#uuInspectPanel > summary").click()
    page.locator("#uuInput").fill(ids[0]+"\n"+ids[0].upper()+"\nwrong")
    page.locator("#uuInspect").click()
    expect(page.locator("#uuReport")).to_be_enabled()
    with page.expect_download() as d:page.locator("#uuReport").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert report["valid"]==2 and report["invalid"]==1 and report["duplicates"]==1
    page.locator("nav a[href='#colorwork']").click()
    expect(page.locator("#colorwork")).to_be_visible()
    page.locator("#cwForeground").fill("#777")
    page.locator("#cwBackground").fill("#fff")
    page.locator("#cwRun").click()
    expect(page.locator("#cwPreview")).to_be_visible()
    expect(page.locator("#cwApply")).to_be_enabled()
    with page.expect_download() as d:page.locator("#cwSave").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert not report["aaNormal"] and report["suggestion"]["ratio"]>=4.5
    page.locator("#cwApply").click()
    expect(page.locator("#cwApply")).to_be_disabled()
    with page.expect_download() as d:page.locator("#cwSave").click()
    assert json.loads(Path(d.value.path()).read_bytes())["aaNormal"]
    page.locator("#cwForeground").fill("rgb(256,0,0)")
    expect(page.locator("#cwSave")).to_be_disabled()
    page.locator("#cwRun").click()
    expect(page.locator("#cwStatus")).to_contain_text("Введите")
    expect(page.locator("#cwPreview")).to_be_hidden()
    page.locator("nav a[href='#imagework']").click()
    expect(page.locator("#imagework")).to_be_visible()
    # Real RGBA PNG fixture, independent of the app encoder.
    import struct,zlib
    def png_chunk(tag,data):
        return struct.pack(">I",len(data))+tag+data+struct.pack(">I",zlib.crc32(tag+data)&0xffffffff)
    png=b"\x89PNG\r\n\x1a\n"+png_chunk(b"IHDR",struct.pack(">IIBBBBB",4,2,8,6,0,0,0))+png_chunk(b"IDAT",zlib.compress((b"\x00"+b"\xff\x00\x00\x80"*4)*2))+png_chunk(b"IEND",b"")
    page.locator("#iwFile").set_input_files({"name":"fixture.png","mimeType":"image/png","buffer":png})
    page.locator("#iwWidth").fill("2")
    page.locator("#iwHeight").fill("2")
    encoded_images={}
    for mime,signature in [("image/png",b"\x89PNG"),("image/jpeg",b"\xff\xd8"),("image/webp",b"RIFF")]:
        page.locator("#iwFormat").select_option(mime)
        page.locator("#iwRun").click()
        expect(page.locator("#iwSave")).to_be_enabled(timeout=10000)
        expect(page.locator("#iwPreview")).to_have_attribute("width","2")
        expect(page.locator("#iwPreview")).to_have_attribute("height","1")
        with page.expect_download() as d:page.locator("#iwSave").click()
        encoded_images[mime]=Path(d.value.path()).read_bytes()
        assert encoded_images[mime].startswith(signature)
        pixel=page.locator("#iwPreview").evaluate("(e)=>Array.from(e.getContext('2d').getImageData(0,0,1,1).data)")
        if mime=="image/jpeg":
            assert pixel[3]==255 and pixel[0]>=245 and abs(pixel[1]-127)<=12 and abs(pixel[2]-127)<=12,pixel
        else:
            assert abs(pixel[3]-128)<=1 and pixel[0]>=240 and pixel[1]<=15 and pixel[2]<=15,pixel
    for mime,encoded in encoded_images.items():
        page.locator("#iwFile").set_input_files({"name":"roundtrip."+{"image/png":"png","image/jpeg":"jpg","image/webp":"webp"}[mime],"mimeType":mime,"buffer":encoded})
        page.locator("#iwFormat").select_option("image/png")
        page.locator("#iwRun").click()
        expect(page.locator("#iwSave")).to_be_enabled(timeout=10000)
        expect(page.locator("#iwPreview")).to_have_attribute("width","2")
        expect(page.locator("#iwPreview")).to_have_attribute("height","1")
    huge=b"\x89PNG\r\n\x1a\n"+png_chunk(b"IHDR",struct.pack(">IIBBBBB",8192,8192,8,6,0,0,0))+png_chunk(b"IDAT",b"x")+png_chunk(b"IEND",b"")
    page.locator("#iwFile").set_input_files({"name":"huge.png","mimeType":"image/png","buffer":huge})
    page.locator("#iwRun").click()
    expect(page.locator("#iwStatus")).to_contain_text("16 Мп")
    expect(page.locator("#iwSave")).to_be_disabled()
    page.locator("#iwFile").set_input_files({"name":"bad.png","mimeType":"image/png","buffer":b"<svg onload=alert(1)>"})
    expect(page.locator("#iwSave")).to_be_disabled()
    page.locator("#iwRun").click()
    expect(page.locator("#iwStatus")).to_contain_text("неподдерживаемый")
    expect(page.locator("#iwSave")).to_be_disabled()
    for width in (320,390,768,1280):
        page.set_viewport_size({"width":width,"height":844})
        for name in ("home","convert","rename","duplicates","textdiff","docsearch","notes","integrity","textwork","jsonwork","regexwork","inventory","snapshotdiff","encoding","tableprofile","decimalcalc","tablediff","datecalc","uuidwork","colorwork","imagework"):
            page.locator(f"nav a[href='#{name}']").click()
            expect(page.locator("#"+name)).to_be_visible(timeout=5000)
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            assert page.locator("nav a[aria-current=page]").count()==1
            assert page.locator("nav a[aria-current=page]").get_attribute("href")=="#"+name
            if width<=390:
                assert page.locator("nav").evaluate("(e)=>e.scrollWidth>e.clientWidth")
            page.screenshot(path=f"portal-{'standalone' if len(sys.argv)>1 else 'source'}-{width}-{name}.png",full_page=True)
        if width==390:
            assert page.locator("#hashRows tbody tr").first.evaluate("(e)=>getComputedStyle(e).display")=="grid"
            assert page.locator("#hashRows tbody tr td:nth-child(3)").first.evaluate("(e)=>getComputedStyle(e).gridColumn")=="1 / -1"
    assert not errors,errors
    assert not network,network
    browser.close()
print("PASS portal conversion, risk guard, ZIP contents, responsive layout and offline browser")
