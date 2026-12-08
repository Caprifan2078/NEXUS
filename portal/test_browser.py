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
    def open_tool(name):
        if page.viewport_size["width"]<=680:
            page.locator("#mobileNav").select_option(name)
        else:
            page.locator(f"nav a[href='#{name}']").click()
        expect(page.locator("#"+name)).to_be_visible(timeout=5000)
    page.goto(entry.as_uri())
    expect(page.locator("#home")).to_be_visible(timeout=5000)
    expect(page.locator("#convert")).to_be_hidden(timeout=5000)
    assert page.locator("#home .home-grid a").count()==14
    expect(page.locator("#mobileNav")).to_be_visible()
    expect(page.locator("nav")).to_be_hidden()
    assert page.locator("#mobileNav option").count()==16
    expect(page.locator("#mobileNav")).to_have_value("home")
    assert page.locator("#home").bounding_box()["y"]<260
    expect(page.locator("#homeAiDescription")).to_contain_text("В автономном HTML ИИ недоступен")
    page.locator("#toolSearch").fill("дубликаты")
    assert page.locator(".home-grid a:visible").count()==1
    page.locator("#toolSearch").fill("несуществующий инструмент")
    assert page.locator(".home-grid a:visible").count()==0
    page.locator("#toolSearch").press("Escape")
    assert page.locator(".home-grid a:visible").count()==14
    open_tool("knowledge")
    inputs=[{"name":"a.txt","mimeType":"text/plain","buffer":"договор оплата срок".encode("utf-8")},{"name":"b.txt","mimeType":"text/plain","buffer":"оплата поставка".encode("utf-8")},{"name":"c.txt","mimeType":"text/plain","buffer":b"payment contract"}]
    page.locator("#kbFiles").set_input_files(inputs)
    page.locator("#kbImport").click()
    expect(page.locator("#kbStatus")).to_contain_text("Документов: 3")
    expect(page.locator("#kbImport")).to_be_enabled()
    page.locator("#kbImport").click()
    expect(page.locator("#kbStatus")).to_contain_text("точных повторов: 3")
    page.locator("#kbQuery").fill("ДОГОВОР оплата")
    page.locator("#kbSearch").click()
    expect(page.locator("#kbResults article")).to_have_count(2)
    expect(page.locator("#kbResults article h3").first).to_have_text("1. a.txt")
    expect(page.locator("#kbResults .kb-chat").first).to_be_hidden()
    with page.expect_download() as d:page.locator("#kbExport").click()
    saved=Path(d.value.path()).read_bytes()
    assert len(json.loads(saved)["documents"])==3
    page.locator("#kbFiles").set_input_files([{"name":"good.txt","mimeType":"text/plain","buffer":b"valid"},{"name":"bad.txt","mimeType":"text/plain","buffer":b"\xff"}])
    page.locator("#kbImport").click()
    expect(page.locator("#kbStatus")).to_contain_text("База не изменена")
    expect(page.locator("#kbDocuments option")).to_have_count(3)
    page.locator("#kbQuery").fill("payment")
    page.locator("#kbSearch").click()
    expect(page.locator("#kbResults article h3").first).to_have_text("3. c.txt")
    page.locator("#kbManage summary").click()
    page.locator("#kbDocuments").select_option("2")
    page.once("dialog",lambda d:d.accept())
    page.locator("#kbRemove").click()
    expect(page.locator("#kbDocuments option")).to_have_count(2)
    page.once("dialog",lambda d:d.accept())
    page.locator("#kbRestore").set_input_files({"name":"backup.json","mimeType":"application/json","buffer":saved})
    expect(page.locator("#kbDocuments option")).to_have_count(3)
    page.locator("#kbQuery").fill("несуществующее")
    page.locator("#kbSearch").click()
    expect(page.locator("#kbResults article")).to_have_count(0)
    page.locator("#kbFiles").set_input_files({"name":"offline-lines.txt","mimeType":"text/plain","buffer":"unrelated\nКод проверки GD-624.\nnoise".encode("utf-8")})
    page.locator("#kbImport").click()
    expect(page.locator("#kbStatus")).to_contain_text("Документов: 4")
    page.locator("#kbQuery").fill("проверки")
    page.locator("#kbSearch").click()
    page.locator("#kbResults .kb-matched-lines summary").click()
    expect(page.locator("#kbResults .kb-matched-lines li")).to_contain_text("Код проверки GD-624.")
    expect(page.locator("#kbResults .kb-matched-lines li")).not_to_contain_text("unrelated")
    expect(page.locator("#kbResults .kb-chat-lines")).to_be_hidden()
    open_tool("home")
    page.locator("#home a[href='#images']").click()
    png=page.evaluate("""() => {
        const c=document.createElement('canvas');c.width=8;c.height=4;
        const ctx=c.getContext('2d');ctx.fillStyle='#ff0000';ctx.fillRect(0,0,4,4);
        ctx.fillStyle='#0000ff';ctx.fillRect(4,0,4,4);
        return Array.from(Uint8Array.from(atob(c.toDataURL('image/png').split(',')[1]),x=>x.charCodeAt(0)));
    }""")
    page.locator("#imageFile").set_input_files({"name":"sample.png","mimeType":"image/png","buffer":bytes(png)})
    expect(page.locator("#imageWidth")).to_have_value("8")
    expect(page.locator("#imageHeight")).to_have_value("4")
    page.locator("#imageWidth").fill("4")
    expect(page.locator("#imageHeight")).to_have_value("2")
    page.locator("#imageRotation").select_option("90")
    page.locator("#imageRun").click()
    expect(page.locator("#imageSave")).to_be_enabled()
    expect(page.locator("#imageStatus")).to_contain_text("2 × 4")
    with page.expect_download() as d:page.locator("#imageSave").click()
    output=Path(d.value.path()).read_bytes()
    assert output[:8]==bytes(png[:8]) and int.from_bytes(output[16:20],"big")==2 and int.from_bytes(output[20:24],"big")==4
    page.locator("#imageFormat").select_option("image/jpeg")
    expect(page.locator("#imageSave")).to_be_disabled()
    page.locator("#imageRun").click()
    expect(page.locator("#imageSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#imageSave").click()
    assert Path(d.value.path()).read_bytes()[:2]==b"\xff\xd8"
    page.locator("#imageFormat").select_option("image/webp")
    page.locator("#imageRun").click()
    expect(page.locator("#imageSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#imageSave").click()
    output=Path(d.value.path()).read_bytes()
    assert output[:4]==b"RIFF" and output[8:12]==b"WEBP"
    huge=bytearray(png);huge[16:20]=(50000).to_bytes(4,"big")
    page.locator("#imageFile").set_input_files({"name":"huge.png","mimeType":"image/png","buffer":bytes(huge)})
    expect(page.locator("#imageSourceInfo")).to_contain_text("превышает лимит")
    expect(page.locator("#imageSave")).to_be_disabled()
    page.locator("#imageFile").set_input_files({"name":"bad.jpg","mimeType":"image/jpeg","buffer":b"bad"})
    expect(page.locator("#imageSourceInfo")).to_contain_text("Не удалось открыть")
    expect(page.locator("#imageRun")).to_be_disabled()
    open_tool("pdf")
    second=page.evaluate("""() => {
        const c=document.createElement('canvas');c.width=4;c.height=8;
        const ctx=c.getContext('2d');ctx.fillStyle='#00ff00';ctx.fillRect(0,0,4,8);
        return Array.from(Uint8Array.from(atob(c.toDataURL('image/png').split(',')[1]),x=>x.charCodeAt(0)));
    }""")
    page.locator("#pdfFiles").set_input_files([{"name":"wide.png","mimeType":"image/png","buffer":bytes(png)},{"name":"tall.png","mimeType":"image/png","buffer":bytes(second)}])
    page.locator("#pdfOrder").select_option("1")
    page.locator("#pdfUp").click()
    expect(page.locator("#pdfOrder option").first).to_have_text("1. tall.png")
    page.locator("#pdfRun").click()
    expect(page.locator("#pdfSave")).to_be_enabled()
    expect(page.locator("#pdfStatus")).to_contain_text("2 стр.")
    with page.expect_download() as d:page.locator("#pdfSave").click()
    pdf=Path(d.value.path()).read_bytes()
    assert pdf.startswith(b"%PDF-1.4") and b"/Count 2" in pdf
    assert pdf.index(b"/MediaBox [0 0 595.28 841.89]")<pdf.index(b"/MediaBox [0 0 841.89 595.28]")
    assert b"/Width 4 /Height 8" in pdf and b"/Width 8 /Height 4" in pdf
    # Every cross-reference entry must address the correct indirect object.
    start=int(pdf.rsplit(b"startxref\n",1)[1].splitlines()[0])
    assert pdf[start:start+4]==b"xref"
    entries=pdf[start:].splitlines()
    assert entries[1]==b"0 9"
    for i,entry in enumerate(entries[3:11],1):
        pos=int(entry[:10])
        assert pdf[pos:].startswith(f"{i} 0 obj\n".encode())
    page.locator("#pdfOrientation").select_option("portrait")
    expect(page.locator("#pdfSave")).to_be_disabled()
    page.locator("#pdfFiles").set_input_files([{"name":"ok.png","mimeType":"image/png","buffer":bytes(png)},{"name":"broken.jpg","mimeType":"image/jpeg","buffer":b"bad"}])
    page.locator("#pdfRun").click()
    expect(page.locator("#pdfStatus")).to_contain_text("Ошибка страницы 2")
    expect(page.locator("#pdfSave")).to_be_disabled()
    open_tool("home")
    page.locator("#home a[href='#jsonview']").click()
    expect(page.locator("#jsonview")).to_be_visible()
    raw=r'{"id":9007199254740993,"id":1e+999,"text":"a \" b","a":[],"b":{}}'
    page.locator("#jsonInput").fill(raw)
    page.locator("#jsonPretty").click()
    expect(page.locator("#jsonSave")).to_be_enabled()
    assert "9007199254740993" in page.locator("#jsonOutput").input_value()
    assert page.locator("#jsonOutput").input_value().count('"id"')==2
    page.locator("#jsonInput").fill(page.locator("#jsonOutput").input_value())
    page.locator("#jsonCompact").click()
    expect(page.locator("#jsonOutput")).to_have_value(raw)
    with page.expect_download() as d:page.locator("#jsonSave").click()
    assert Path(d.value.path()).read_text(encoding="utf-8")==raw
    page.locator("#jsonInput").fill("{bad")
    page.locator("#jsonPretty").click()
    expect(page.locator("#jsonSave")).to_be_disabled()
    expect(page.locator("#jsonStatus")).to_contain_text("JSON не обработан")
    page.locator("#jsonInput").fill("["*129+"0"+"]"*129)
    page.locator("#jsonPretty").click()
    expect(page.locator("#jsonStatus")).to_contain_text("вложенность")
    open_tool("extract")
    page.locator("#extractFile").set_input_files({"name":"test.txt","mimeType":"text/plain","buffer":"Привет 🦔".encode("utf-8")})
    expect(page.locator("#extractOutput")).to_have_value("Привет 🦔")
    with page.expect_download() as d:page.locator("#extractSave").click()
    assert Path(d.value.path()).read_bytes()=="Привет 🦔".encode("utf-8")
    page.locator("#extractEdit").click()
    expect(page.locator("#textToolsInput")).to_have_value("Привет 🦔")
    open_tool("extract")
    page.locator("#extractFile").set_input_files({"name":"bad.docx","mimeType":"application/octet-stream","buffer":b"bad"})
    expect(page.locator("#extractStatus")).to_contain_text("Не удалось открыть")
    expect(page.locator("#extractOutput")).to_have_value("")
    expect(page.locator("#extractSave")).to_be_disabled()
    open_tool("home")
    page.locator("#home a[href='#texttools']").click()
    expect(page.locator("#texttools")).to_be_visible()
    source=page.locator("#textToolsInput")
    sample="  Привет  мир\n  Ёж 🦔 "
    source.fill(sample)
    expect(page.locator("#textToolsWords")).to_have_text("3")
    expect(page.locator("#textToolsChars")).to_have_text(str(len(sample)))
    expect(page.locator("#textToolsBytes")).to_have_text(str(len(sample.encode("utf-8"))))
    expect(page.locator("#textToolsLines")).to_have_text("2")
    page.locator("#textToolsRun").click()
    expect(page.locator("#textToolsOutput")).to_have_value("Привет  мир\nЁж 🦔")
    expect(source).to_have_value(sample)
    with page.expect_download() as d:page.locator("#textToolsSave").click()
    assert Path(d.value.path()).read_bytes().decode("utf-8")=="Привет  мир\nЁж 🦔"
    page.locator("#textToolsAction").select_option("upper")
    expect(page.locator("#textToolsSave")).to_be_disabled()
    page.locator("#textToolsRun").click()
    expect(page.locator("#textToolsOutput")).to_have_value(sample.upper())
    source.fill("new")
    expect(page.locator("#textToolsOutput")).to_have_value("")
    expect(page.locator("#textToolsSave")).to_be_disabled()
    open_tool("home")
    page.locator("#home a[href='#convert']").click()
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
    # A real file read is asynchronous. Change options during the same event
    # turn; the import must survive and conversion must be disabled until ready.
    assert page.evaluate("""() => {
        const input=document.getElementById('tableFile'), dt=new DataTransfer();
        dt.items.add(new File(['id,name\\n003,Anna'],'incoming.csv'));
        input.files=dt.files;input.dispatchEvent(new Event('change'));
        const pending=document.getElementById('convertBtn').disabled;
        const to=document.getElementById('to');to.value='json';
        to.dispatchEvent(new Event('input'));
        return pending && document.getElementById('convertBtn').disabled;
    }""")
    expect(page.locator("#convertStatus")).to_have_text("Файл открыт.")
    expect(page.locator("#convertBtn")).to_be_enabled()
    page.locator("#convertBtn").click()
    assert json.loads(page.locator("#result").input_value())[0]["id"]=="003"
    # An edit made after selecting a file supersedes the pending read.
    # Await the real read, not a timing-dependent sleep.
    assert page.evaluate("""async () => {
        const input=document.getElementById('tableFile'), dt=new DataTransfer();
        dt.items.add(new File(['stale,content'],'stale.csv'));
        const original=File.prototype.arrayBuffer;let pending;
        File.prototype.arrayBuffer=function(){pending=original.call(this);return pending};
        try {
            input.files=dt.files;input.dispatchEvent(new Event('change'));
            const source=document.getElementById('source');source.value='manual,edit';
            source.dispatchEvent(new Event('input'));
            await pending;
            return source.value==='manual,edit' && !document.getElementById('convertBtn').disabled
                && document.getElementById('saveTable').disabled && input.files.length===0;
        } finally {File.prototype.arrayBuffer=original}
    }""")
    page.locator("#tableFile").set_input_files({"name":"bad.csv","mimeType":"text/csv","buffer":bytes([255,254,255])})
    expect(page.locator("#convertStatus")).to_contain_text("Исходный текст сохранён.")
    assert page.locator("#source").input_value()=="manual,edit"
    assert page.locator("#saveTable").is_disabled()
    expect(page.locator("#convertBtn")).to_be_enabled()
    page.locator("#tableFile").set_input_files({"name":"large.csv","mimeType":"text/csv","buffer":b"x"*(2*1024*1024+1)})
    expect(page.locator("#convertStatus")).to_contain_text("Лимит 2 МиБ")
    assert page.locator("#source").input_value()=="manual,edit"
    page.locator("#tableFile").set_input_files([])
    assert page.locator("#source").input_value()=="manual,edit"
    page.locator("#source").fill("x,y\n=1,2")
    page.locator("#to").select_option("tsv")
    open_tool("rename")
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
    open_tool("duplicates")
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
    open_tool("integrity")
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
    open_tool("convert")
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
    open_tool("textdiff")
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
    open_tool("docsearch")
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
    open_tool("notes")
    page.locator("#noteTitle").fill("Договор")
    page.locator("#noteBody").fill("Привет <svg onload=alert(1)>")
    assert page.locator("#noteExport").is_disabled()
    page.locator("#noteSave").click()
    assert page.locator("#noteList option").count()==1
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
    open_tool("docsearch")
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
    open_tool("extract")
    page.locator("#extractFile").set_input_files({"name":"word.docx","mimeType":"application/vnd.openxmlformats-officedocument.wordprocessingml.document","buffer":descriptor})
    expect(page.locator("#extractOutput")).to_have_value("Договор\nДоговор в таблице")
    with page.expect_download() as d:page.locator("#extractSave").click()
    assert Path(d.value.path()).read_bytes().decode("utf-8")=="Договор\nДоговор в таблице"
    open_tool("docsearch")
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
    open_tool("docsearch")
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
    open_tool("docsearch")
    page.once("dialog",lambda d:d.dismiss())
    page.locator("#docRows .clip-note").last.click()
    expect(page.locator("#docsearch")).to_be_visible(timeout=5000)
    open_tool("notes")
    assert page.locator("#noteBody").input_value()=="Несохранённый черновик"
    open_tool("docsearch")
    page.once("dialog",lambda d:d.accept())
    page.locator("#docRows .clip-note").last.click()
    assert "b.txt" in page.locator("#noteBody").input_value()
    page.locator("#noteSave").click()
    assert page.locator("#noteList option").count()==2
    with page.expect_download() as d:page.locator("#noteExport").click()
    report=json.loads(Path(d.value.path()).read_bytes())
    assert any("b.txt" in n["body"] for n in report["notes"])
    page.locator("#noteBackupConfirm").click()
    # Partial notebook import is explicit, never overwrites existing IDs,
    # reports skipped versions, and resets its opt-in for the next import.
    prior=report["notes"][0]
    incoming={"version":1,"notes":[{"id":"partial-new","title":"Новая из архива","body":"Новый текст"},dict(prior,title="<svg onload=alert(1)>")]}
    data=json.dumps(incoming,ensure_ascii=False).encode("utf-8")
    page.locator("#noteImport").set_input_files({"name":"partial.json","mimeType":"application/json","buffer":data})
    expect(page.locator("#noteStatus")).to_contain_text("Конфликт ID")
    assert page.locator("#noteList option").count()==2
    page.locator("#noteSkipConflicts").check()
    page.locator("#noteImport").set_input_files({"name":"partial.json","mimeType":"application/json","buffer":data})
    expect(page.locator("#noteStatus")).to_contain_text("Конфликтов: 1")
    assert page.locator("#noteList option").count()==3
    expect(page.locator("#noteSkipConflicts")).not_to_be_checked()
    expect(page.locator("#noteConflicts")).to_be_visible()
    assert page.locator("#noteConflicts tbody tr").count()==1
    assert page.locator("#noteConflicts svg").count()==0
    assert page.locator("#noteConflicts tbody tr td:last-child").inner_text()=="<svg onload=alert(1)>"
    page.locator("#noteSkipConflicts").check()
    page.locator("#noteImport").set_input_files({"name":"partial.json","mimeType":"application/json","buffer":data})
    expect(page.locator("#noteStatus")).to_contain_text("Добавлено заметок: 0")
    assert page.locator("#noteList option").count()==3
    with page.expect_download() as d:page.locator("#noteExport").click()
    partial=json.loads(Path(d.value.path()).read_bytes())
    assert next(n for n in partial["notes"] if n["id"]==prior["id"])==prior
    assert next(n for n in partial["notes"] if n["id"]=="partial-new")["body"]=="Новый текст"
    page.locator("#noteBackupConfirm").click()
    # Reports stay local, open as editable drafts, and do not save automatically.
    open_tool("textdiff")
    page.locator("#diffBefore").fill("old")
    page.locator("#diffAfter").fill("new")
    expect(page.locator("#diffNote")).to_be_disabled()
    page.locator("#diffRun").click()
    page.locator("#diffNote").click()
    expect(page.locator("#notes")).to_be_visible()
    assert "Сравнение версий текста"==page.locator("#noteTitle").input_value()
    assert "Показано записей: 2 из 2." in page.locator("#noteBody").input_value()
    assert page.locator("#noteList option").count()==3
    open_tool("duplicates")
    page.locator("#dupFiles").set_input_files([{"name":"a.txt","mimeType":"text/plain","buffer":b"same"},{"name":"b.txt","mimeType":"text/plain","buffer":b"same"}])
    expect(page.locator("#dupNote")).to_be_disabled()
    page.locator("#dupScan").click()
    expect(page.locator("#dupNote")).to_be_enabled()
    page.once("dialog",lambda d:d.dismiss())
    page.locator("#dupNote").click()
    expect(page.locator("#duplicates")).to_be_visible()
    page.once("dialog",lambda d:d.accept())
    page.locator("#dupNote").click()
    expect(page.locator("#notes")).to_be_visible()
    assert "Проверка дубликатов"==page.locator("#noteTitle").input_value()
    assert "лишних копий: 1" in page.locator("#noteBody").input_value()
    page.locator("#noteSave").click()
    assert page.locator("#noteList option").count()==4
    open_tool("duplicates")
    page.locator("#dupFiles").set_input_files([])
    expect(page.locator("#dupNote")).to_be_disabled()
    open_tool("textdiff")
    page.locator("#diffAfter").fill("edited")
    expect(page.locator("#diffNote")).to_be_disabled()
    open_tool("integrity")
    page.locator("#hashManifest").set_input_files({"name":"manifest.json","mimeType":"application/json","buffer":manifest})
    page.locator("#hashFiles").set_input_files([])
    expect(page.locator("#hashNote")).to_be_disabled()
    expect(page.locator("#hashReport")).to_be_disabled()
    page.locator("#hashRun").click()
    expect(page.locator("#hashReport")).to_be_enabled()
    expect(page.locator("#hashSave")).to_be_disabled()
    with page.expect_download() as d:page.locator("#hashReport").click()
    evidence=json.loads(Path(d.value.path()).read_bytes())
    assert evidence["schema"]=="nexus-integrity-report-v1"
    assert evidence["counts"]["missing"]==2
    assert all(r["status"]=="missing" for r in evidence["rows"])
    page.locator("#hashNote").click()
    expect(page.locator("#notes")).to_be_visible()
    assert "отсутствует: 2" in page.locator("#noteBody").input_value()
    page.locator("#noteSave").click()
    assert page.locator("#noteList option").count()==5
    with page.expect_download() as d:page.locator("#noteExport").click()
    updated=json.loads(Path(d.value.path()).read_bytes())
    assert any(n["title"]=="Проверка целостности" for n in updated["notes"])
    page.locator("#noteBackupConfirm").click()
    # Search statistics retain coverage even when an earlier document fills the snippet budget.
    open_tool("docsearch")
    page.locator("#docFiles").set_input_files([{"name":"dense.txt","mimeType":"text/plain","buffer":b"x\n"*501},{"name":"later.txt","mimeType":"text/plain","buffer":b"x"},{"name":"none.txt","mimeType":"text/plain","buffer":b"none"},{"name":"bad.txt","mimeType":"text/plain","buffer":b"\xff"}])
    page.locator("#docQuery").fill("x")
    expect(page.locator("#docNote")).to_be_disabled()
    page.locator("#docRun").click()
    expect(page.locator("#docNote")).to_be_enabled()
    assert page.locator("#docStats tbody tr").count()==3
    with page.expect_download() as d:page.locator("#docSave").click()
    coverage=json.loads(Path(d.value.path()).read_bytes())
    assert coverage["matchedLines"]==502 and coverage["shown"]==500
    assert [(r["fileIndex"],r["matchedLines"],r["shown"]) for r in coverage["fileStats"]]==[(1,501,500),(2,1,0),(3,0,0)]
    assert coverage["skipped"][0]["fileIndex"]==4
    page.locator("#docNote").click()
    expect(page.locator("#notes")).to_be_visible()
    assert "later.txt" in page.locator("#noteBody").input_value()
    assert "совпадений: 1; фрагментов: 0" in page.locator("#noteBody").input_value()
    page.locator("#noteSave").click()
    open_tool("docsearch")
    page.locator("#docQuery").fill("different")
    expect(page.locator("#docNote")).to_be_disabled()
    assert page.locator("#docStats tbody tr").count()==0
    # Export schema contains only column diagnostics, not raw cells or converted text.
    open_tool("convert")
    page.locator("#source").fill("id,name\n001,SECRET_CELL_VALUE\n002,")
    page.locator("#to").select_option("json")
    expect(page.locator("#qualityReport")).to_be_disabled()
    page.locator("#convertBtn").click()
    expect(page.locator("#qualityReport")).to_be_enabled()
    with page.expect_download() as d:page.locator("#qualityReport").click()
    quality=json.loads(Path(d.value.path()).read_bytes())
    assert quality["schema"]=="nexus-table-quality-v1" and quality["rows"]==2
    assert quality["columnStats"][1]["blank"]==1
    assert "SECRET_CELL_VALUE" not in json.dumps(quality)
    page.locator("#qualityNote").click()
    expect(page.locator("#notes")).to_be_visible()
    assert "Качество таблицы"==page.locator("#noteTitle").input_value()
    assert "SECRET_CELL_VALUE" not in page.locator("#noteBody").input_value()
    page.locator("#noteSave").click()
    assert page.locator("#noteList option").count()==7
    with page.expect_download() as d:page.locator("#noteExport").click()
    page.locator("#noteBackupConfirm").click()
    open_tool("convert")
    page.locator("#source").fill("edited")
    expect(page.locator("#qualityReport")).to_be_disabled()
    expect(page.locator("#qualityNote")).to_be_disabled()
    # One explicit selection drives three read-only engines; errors remain visible.
    open_tool("audit")
    expect(page.locator("#auditSave")).to_be_disabled()
    page.locator("#auditFiles").set_input_files([{"name":"a.txt","mimeType":"text/plain","buffer":b"hello"},{"name":"b.txt","mimeType":"text/plain","buffer":b"hello"},{"name":"c.txt","mimeType":"text/plain","buffer":b"other"}])
    page.locator("#auditQuery").fill("hello")
    page.locator("#auditRun").click()
    expect(page.locator("#auditSave")).to_be_enabled()
    assert page.locator("#auditRows tbody tr").count()==3
    with page.expect_download() as d:page.locator("#auditSave").click()
    audit=json.loads(Path(d.value.path()).read_bytes())
    assert audit["schema"]=="nexus-local-audit-v1" and audit["status"]=="success"
    assert audit["steps"][0]["result"]["duplicateCopies"]==1
    assert len(audit["steps"][1]["result"]["manifest"]["files"])==3
    assert audit["steps"][2]["result"]["matchedLines"]==2
    assert audit["capture"]=={"mode":"lazy-per-file","readFiles":3,"readFailures":0,"bytes":15}
    expect(page.locator("#auditIssues")).to_be_hidden()
    expect(page.locator("#auditResultDetails details")).to_have_count(3)
    # Detail tables are lazy, preserve original file indices and render as text.
    expect(page.locator("#auditDetailRows-duplicates tbody tr")).to_have_count(0)
    page.locator("#auditDetail-duplicates summary").click()
    expect(page.locator("#auditDetailRows-duplicates tbody tr")).to_have_count(2)
    expect(page.locator("#auditDetailRows-duplicates tbody tr").first.locator("td")).to_have_text(["1","1","a.txt","5"])
    expect(page.locator("#auditDetailRows-duplicates tbody tr").nth(1).locator("td")).to_have_text(["1","2","b.txt","5"])
    page.locator("#auditDetail-integrity summary").click()
    expect(page.locator("#auditDetailRows-integrity tbody tr")).to_have_count(3)
    expect(page.locator("#auditDetailRows-integrity tbody tr").first.locator("td")).to_have_text(["a.txt","5",hashlib.sha256(b"hello").hexdigest()])
    page.locator("#auditDetail-search summary").click()
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(2)
    expect(page.locator("#auditDetailRows-search tbody tr").first.locator("td")).to_have_text(["1","a.txt","1","1","hello"])
    # Filters are literal, case-insensitive, independent, and do not rerun audit.
    page.locator("#auditDetailFilter-duplicates").fill("B.TXT")
    expect(page.locator("#auditDetailRows-duplicates tbody tr")).to_have_count(1)
    expect(page.locator("#auditDetailRows-duplicates tbody tr").first.locator("td")).to_have_text(["1","2","b.txt","5"])
    expect(page.locator("#auditDetailRows-integrity tbody tr")).to_have_count(3)
    page.locator("#auditDetailFilter-integrity").fill("C.TXT")
    expect(page.locator("#auditDetailRows-integrity tbody tr")).to_have_count(1)
    expect(page.locator("#auditDetailRows-integrity tbody tr").first.locator("td").first).to_have_text("c.txt")
    page.locator("#auditDetailFilter-search").fill(".*")
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(0)
    expect(page.locator("#auditDetailPageStatus-search")).to_contain_text("По фильтру ничего не найдено")
    expect(page.locator("#auditSave")).to_be_enabled()
    page.locator("#auditDetailFilter-search").fill(" A.TXT ")
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(1)
    expect(page.locator("#auditDetailRows-search tbody tr").first.locator("td").nth(1)).to_have_text("a.txt")
    page.locator("#auditDetailFilter-search").fill("")
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(2)
    with page.expect_download() as d:page.locator("#auditSave").click()
    assert json.loads(Path(d.value.path()).read_bytes())==audit
    # A full audit must hash each captured file once, including duplicate verification.
    perf=page.evaluate("""async()=>{
      const subtle=crypto.subtle, original=subtle.digest, real=original.bind(subtle);
      let hashes=0, reads=0;
      subtle.digest=function(...args){hashes++;return real(...args)};
      const enc=new TextEncoder(), values=['hello','hello','other'];
      const files=values.map((text,i)=>({name:i+'.txt',size:text.length,
        async arrayBuffer(){reads++;return enc.encode(text).buffer}}));
      try{
        const report=await runLocalAudit(files,{duplicates:true,integrity:true,query:'hello'});
        const first={hashes,reads,report};
        values[1]='world';
        // Same metadata but changed contents must not reuse a previous run's hash.
        files[1].arrayBuffer=async()=>{reads++;return enc.encode(values[1]).buffer};
        const second=await runLocalAudit(files,{duplicates:true,integrity:true,query:'hello'});
        return {first,second,hashes,reads};
      }finally{subtle.digest=original}
    }""")
    assert perf["first"]["hashes"]==3 and perf["first"]["reads"]==3
    assert perf["hashes"]==6 and perf["reads"]==6
    assert perf["first"]["report"]["steps"][0]["result"]["duplicateCopies"]==1
    assert perf["first"]["report"]["steps"][1]["result"]["manifest"]["files"][1]["sha256"]==hashlib.sha256(b"hello").hexdigest()
    assert perf["second"]["steps"][0]["result"]["duplicateCopies"]==0
    assert perf["second"]["steps"][1]["result"]["manifest"]["files"][1]["sha256"]==hashlib.sha256(b"world").hexdigest()
    assert perf["second"]["steps"][2]["result"]["matchedLines"]==1
    # A final single-read stage can consume its private snapshot without
    # another full-size copy. Earlier stages must still see immutable data.
    ownership=page.evaluate("""async()=>{
      const original=ArrayBuffer.prototype.slice;
      let copies=0,reads=0;
      ArrayBuffer.prototype.slice=function(...args){
        if(this.byteLength===1024)copies++;
        return original.apply(this,args);
      };
      const data=new Uint8Array(1024);data.fill(65);
      const files=[{name:'a.txt',size:data.length,async arrayBuffer(){reads++;return data.buffer}}];
      try{
        const single=await runLocalAudit(files,{duplicates:false,integrity:true});
        const singleCounts={copies,reads};
        copies=0;reads=0;data.fill(65);
        const combined=await runLocalAudit(files,{duplicates:false,integrity:true,query:'AAAA'},
          p=>{if(p.kind==='integrity'&&p.n===1)data.fill(66)});
        const combinedCounts={copies,reads};
        return {single,combined,singleCounts,combinedCounts};
      }finally{ArrayBuffer.prototype.slice=original}
    }""")
    assert ownership["singleCounts"]=={"copies":1,"reads":1}
    assert ownership["combinedCounts"]=={"copies":2,"reads":1}
    for report in (ownership["single"],ownership["combined"]):
        assert report["status"]=="success"
        assert report["steps"][0]["result"]["manifest"]["files"][0]["sha256"]==hashlib.sha256(b"A"*1024).hexdigest()
    assert ownership["combined"]["steps"][1]["result"]["matchedLines"]==1
    # A failed source is cached once; valid hashes and search results survive.
    recovery=page.evaluate("""async()=>{
      const encoder=new TextEncoder();
      let badReads=0,goodReads=0;
      const bad={name:'bad.txt',size:5,async arrayBuffer(){badReads++;throw Error('read failed')}};
      const good={name:'good.txt',size:5,async arrayBuffer(){goodReads++;return encoder.encode('hello').buffer}};
      const report=await runLocalAudit([bad,good],{duplicates:false,integrity:true,query:'hello'});
      const counts={badReads,goodReads};
      const allBad=await runLocalAudit([bad],{duplicates:false,integrity:true,query:'hello'});
      let strictRejected=false;
      try{await calculateIntegrity([bad,good])}catch(e){strictRejected=true}
      const resized={name:'resized.txt',size:5,async arrayBuffer(){return encoder.encode('x').buffer}};
      const wrongSize=await runLocalAudit([resized,good],{duplicates:false,integrity:true});
      let stopped=false;
      const cancelled=await runLocalAudit([bad,good],{duplicates:false,integrity:true},
        p=>{if(p.n===1)stopped=true},()=>stopped);
      return {report,counts,allBad,strictRejected,wrongSize,cancelled};
    }""")
    assert recovery["counts"]=={"badReads":1,"goodReads":1}
    recovered=recovery["report"]
    assert recovered["status"]=="partial"
    assert recovered["capture"]=={"mode":"lazy-per-file","readFiles":1,"readFailures":1,"bytes":5}
    assert [s["status"] for s in recovered["steps"]]==["partial","partial"]
    assert recovered["steps"][0]["result"]["manifest"]["files"]==[
        {"name":"good.txt","size":5,"sha256":hashlib.sha256(b"hello").hexdigest()}]
    assert recovered["steps"][0]["result"]["skipped"]==[
        {"file":"bad.txt","fileIndex":1,"reason":"read failed"}]
    assert recovered["steps"][1]["result"]["matchedLines"]==1
    assert recovery["allBad"]["status"]=="error"
    assert [s["status"] for s in recovery["allBad"]["steps"]]==["error","error"]
    assert recovery["allBad"]["steps"][0]["result"]["manifest"]["files"]==[]
    assert recovery["strictRejected"] is True
    assert recovery["wrongSize"]["status"]=="partial"
    assert recovery["wrongSize"]["steps"][0]["result"]["skipped"][0]["file"]=="resized.txt"
    assert recovery["cancelled"] is None

    # A large duplicate comparison must yield to the event loop, remain exact
    # at chunk boundaries and stop when cancellation is delivered by a timer.
    comparison=page.evaluate("""async()=>{
      const a=new Uint8Array(8*1024*1024+3),b=new Uint8Array(a.length);
      a.fill(65);b.fill(65);
      let timerRan=false;
      const timer=setTimeout(()=>{timerRan=true},0);
      const equal=await sameBytes(a,b);
      clearTimeout(timer);
      const yielded=timerRan;
      b[1024*1024]=66;
      const boundaryMismatch=await sameBytes(a,b);
      b[1024*1024]=65;b[b.length-1]=66;
      const tailMismatch=await sameBytes(a,b);
      b[b.length-1]=65;
      let stopped=false,cancelled=false;
      const stopTimer=setTimeout(()=>{stopped=true},0);
      try{await sameBytes(a,b,()=>stopped)}
      catch(e){cancelled=String(e.message).includes('отменена')}
      finally{clearTimeout(stopTimer)}
      let scanStopped=false,scanCancelled=false;
      const files=[{name:'a.bin',size:a.length,async arrayBuffer(){return a.buffer}},
                   {name:'b.bin',size:b.length,async arrayBuffer(){return b.buffer}}];
      let scanTimer;
      try{
        await scanExactDuplicates(files,(n,total,phase)=>{
          if(phase==='verify'&&n===1)scanTimer=setTimeout(()=>{scanStopped=true},0)
        },()=>scanStopped);
      }catch(e){scanCancelled=String(e.message).includes('отменена')}
      finally{clearTimeout(scanTimer)}
      return {equal,yielded,boundaryMismatch,tailMismatch,cancelled,scanCancelled};
    }""")
    assert comparison=={"equal":True,"yielded":True,"boundaryMismatch":False,
                        "tailMismatch":False,"cancelled":True,"scanCancelled":True}



    page.locator("#auditFiles").set_input_files([{"name":"same.txt","mimeType":"text/plain","buffer":b"hello"},{"name":"same.txt","mimeType":"text/plain","buffer":b"hello"}])
    expect(page.locator("#auditSave")).to_be_disabled()
    page.locator("#auditRun").click()
    expect(page.locator("#auditSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#auditSave").click()
    audit=json.loads(Path(d.value.path()).read_bytes())
    assert audit["status"]=="partial"
    assert [s["status"] for s in audit["steps"]]==["success","error","success"]
    expect(page.locator("#auditIssues")).to_be_visible()
    expect(page.locator("#auditIssueRows tbody tr")).to_have_count(1)
    expect(page.locator("#auditIssueRows tbody tr").first).to_contain_text("уникальными")
    # Limit previews to 100 rows without truncating exported report data.
    page.locator("#auditFiles").set_input_files([
        {"name":"many.txt","mimeType":"text/plain","buffer":b"hello\n"*130}])
    expect(page.locator("#auditResultDetails details")).to_have_count(0)
    page.locator("#auditRun").click()
    expect(page.locator("#auditSave")).to_be_enabled()
    page.locator("#auditDetail-search summary").click()
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(100)
    expect(page.locator("#auditDetailPageStatus-search")).to_have_text("Строки 1–100 из 130 · Страница 1/2")
    expect(page.locator("#auditDetailPrev-search")).to_be_disabled()
    expect(page.locator("#auditDetailNext-search")).to_be_enabled()
    page.locator("#auditDetailNext-search").click()
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(30)
    expect(page.locator("#auditDetailPageStatus-search")).to_have_text("Строки 101–130 из 130 · Страница 2/2")
    expect(page.locator("#auditDetailRows-search tbody tr").first.locator("td").nth(2)).to_have_text("101")
    expect(page.locator("#auditDetailRows-search tbody tr").last.locator("td").nth(2)).to_have_text("130")
    expect(page.locator("#auditDetailNext-search")).to_be_disabled()
    # Applying and clearing a filter resets the page without dropping data.
    page.locator("#auditDetailFilter-search").fill("MANY")
    expect(page.locator("#auditDetailPageStatus-search")).to_have_text("Строки 1–100 из 130 · Страница 1/2 · По фильтру: 130 из 130")
    page.locator("#auditDetailFilter-search").fill("not present")
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(0)
    expect(page.locator("#auditDetailPaging-search")).to_be_hidden()
    page.locator("#auditDetailFilter-search").fill("")
    expect(page.locator("#auditDetailPageStatus-search")).to_have_text("Строки 1–100 из 130 · Страница 1/2")
    page.locator("#auditDetailNext-search").click()
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(30)
    # Collapsing preserves page selection and reopening does not rebuild all rows.
    page.locator("#auditDetail-search summary").click()
    page.locator("#auditDetail-search summary").click()
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(30)
    page.locator("#auditDetailPrev-search").click()
    expect(page.locator("#auditDetailRows-search tbody tr")).to_have_count(100)
    expect(page.locator("#auditDetailPrev-search")).to_be_disabled()
    with page.expect_download() as d:page.locator("#auditSave").click()
    many=json.loads(Path(d.value.path()).read_bytes())
    assert len(many["steps"][2]["result"]["rows"])==130
    # Real binary input: skipped search file appears with its original index.
    page.locator("#auditFiles").set_input_files([
        {"name":"good.txt","mimeType":"text/plain","buffer":b"hello"},
        {"name":"binary.txt","mimeType":"text/plain","buffer":b"hello\x00"}])
    expect(page.locator("#auditIssues")).to_be_hidden()
    page.locator("#auditRun").click()
    expect(page.locator("#auditSave")).to_be_enabled()
    expect(page.locator("#auditIssuesSummary")).to_have_text("Ошибки и пропуски: 1")
    issue=page.locator("#auditIssueRows tbody tr").first
    expect(issue.locator("td")).to_have_text(["Поиск","2","binary.txt","Двоичные данные не поддерживаются."])
    assert page.locator("#auditIssues").evaluate("(e)=>e.open")
    # Clear previous failures before the subsequent plan import tests.
    page.locator("#auditFiles").set_input_files([
        {"name":"same.txt","mimeType":"text/plain","buffer":b"hello"},
        {"name":"same.txt","mimeType":"text/plain","buffer":b"hello"}])
    expect(page.locator("#auditIssues")).to_be_hidden()
    expect(page.locator("#auditIssueRows tbody tr")).to_have_count(0)
    page.locator("#auditQuery").fill("")
    page.locator("#auditDup").uncheck()
    page.locator("#auditHash").uncheck()
    page.locator("#auditRun").click()
    expect(page.locator("#auditStatus")).to_contain_text("от 1 до 3 этапов")
    expect(page.locator("#auditSave")).to_be_disabled()
    # Applying an untrusted JSON plan must not execute it or change file selection.
    page.locator("#auditPlanText").locator("xpath=ancestor::details").locator("summary").click()
    plan_text=page.locator("#auditPlanText")
    plan_text.fill(json.dumps({"schema":"nexus-audit-plan-v1","steps":[{"tool":"shell","command":"echo test"}]}))
    page.locator("#auditPlanApply").click()
    expect(page.locator("#auditPlanStatus")).to_contain_text("План отклонён")
    expect(page.locator("#auditDup")).not_to_be_checked()
    expect(page.locator("#auditHash")).not_to_be_checked()
    plan_text.fill(json.dumps({"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"hello","caseSensitive":True},{"tool":"duplicates"}]}))
    page.locator("#auditPlanApply").click()
    expect(page.locator("#auditPlanStatus")).to_contain_text("Выполнение не начато")
    expect(page.locator("#auditDup")).to_be_checked()
    expect(page.locator("#auditHash")).not_to_be_checked()
    expect(page.locator("#auditCase")).to_be_checked()
    assert page.locator("#auditQuery").input_value()=="hello"
    expect(page.locator("#auditSave")).to_be_disabled()
    assert page.locator("#auditRows tbody tr").count()==0
    assert page.locator("#auditFiles").evaluate("(e)=>e.files.length")==2
    with page.expect_download() as d:page.locator("#auditPlanExport").click()
    exported=json.loads(Path(d.value.path()).read_bytes())
    assert [s["tool"] for s in exported["steps"]]==["duplicates","search"]
    assert set(exported)=={"schema","steps"}
    page.locator("#auditRun").click()
    expect(page.locator("#auditSave")).to_be_enabled()
    with page.expect_download() as d:page.locator("#auditSave").click()
    audit=json.loads(Path(d.value.path()).read_bytes())
    assert audit["status"]=="success" and audit["plan"]==exported
    assert [s["kind"] for s in audit["steps"]]==["duplicates","search"]
    assert audit["steps"][1]["result"]["matchedLines"]==2
    # Offline templates never read files or apply a plan implicitly.
    page.locator("#auditPresets summary").click()
    preset=page.locator("#auditPresetSelect")
    create=page.locator("#auditPresetCreate")
    query=page.locator("#auditPresetQuery")
    for kind,tools in (("duplicates",["duplicates"]),("integrity",["integrity"]),("audit",["duplicates","integrity"])):
        preset.select_option(kind)
        expect(query).to_be_hidden()
        create.click()
        expect(page.locator("#auditRun")).to_be_disabled()
        expect(create).to_be_disabled()
        assert [s["tool"] for s in json.loads(plan_text.input_value())["steps"]]==tools
        expect(page.locator("#auditQuery")).to_have_value("hello")
        expect(page.locator("#auditSave")).to_be_enabled()
        page.locator("#auditPlanDiscard").click()
        expect(create).to_be_enabled()
        expect(page.locator("#auditRun")).to_be_enabled()
    preset.select_option("search")
    expect(query).to_be_visible()
    create.click()
    expect(page.locator("#auditPresetStatus")).to_contain_text("Введите поисковую фразу")
    expect(page.locator("#auditRun")).to_be_enabled()
    query.fill("Мир.*")
    page.locator("#auditPresetCase").check()
    create.click()
    assert json.loads(plan_text.input_value())["steps"]==[{"tool":"search","query":"Мир.*","caseSensitive":True}]
    page.locator("#auditPlanDiscard").click()
    preset.select_option("all")
    query.fill("hello")
    page.locator("#auditPresetCase").uncheck()
    create.click()
    assert [s["tool"] for s in json.loads(plan_text.input_value())["steps"]]==["duplicates","integrity","search"]
    page.locator("#auditPlanApply").click()
    expect(page.locator("#auditRun")).to_be_enabled()
    expect(page.locator("#auditHash")).to_be_checked()
    expect(page.locator("#auditSave")).to_be_disabled()
    assert page.locator("#auditFiles").evaluate("(e)=>e.files.length")==2
    page.locator("#auditPresets summary").click()
    # Saved plans round-trip locally, without applying settings or running files.
    with page.expect_download() as d:page.locator("#auditPlanExport").click()
    saved_plan=Path(d.value.path()).read_bytes()
    importer=page.locator("#auditPlanImport")
    import_status=page.locator("#auditPlanImportStatus")
    previous=plan_text.input_value()
    for data in (b" "*4097, bytes([255]), b"{", b'{"schema":"nexus-audit-plan-v1","steps":[{"tool":"shell"}]}'):
        importer.set_input_files({"name":"bad.json","mimeType":"application/json","buffer":data})
        expect(import_status).to_contain_text("План не открыт")
        assert plan_text.input_value()==previous
        expect(page.locator("#auditRun")).to_be_enabled()
    importer.set_input_files({"name":"saved.json","mimeType":"application/json","buffer":saved_plan})
    expect(import_status).to_contain_text("План открыт как черновик")
    assert json.loads(plan_text.input_value())==json.loads(saved_plan)
    expect(importer).to_be_disabled()
    expect(page.locator("#auditRun")).to_be_disabled()
    expect(page.locator("#auditSave")).to_be_disabled()
    page.locator("#auditPlanDiscard").click()
    expect(importer).to_be_enabled()
    expect(page.locator("#auditRun")).to_be_enabled()
    # Delayed file reads must never overwrite a newer manual draft.
    page.evaluate("""()=>{
      window.originalPlanRead=File.prototype.arrayBuffer;
      File.prototype.arrayBuffer=function(){
        if(this.name!=='slow.json')return window.originalPlanRead.call(this);
        return new Promise(resolve=>{window.finishPlanRead=()=>window.originalPlanRead.call(this).then(resolve)});
      };
    }""")
    try:
        importer.set_input_files({"name":"slow.json","mimeType":"application/json","buffer":saved_plan})
        expect(import_status).to_contain_text("Чтение плана")
        plan_text.fill("manual draft")
        page.evaluate("()=>window.finishPlanRead()")
        expect(plan_text).to_have_value("manual draft")
        expect(page.locator("#auditRun")).to_be_disabled()
        page.locator("#auditPlanDiscard").click()
    finally:
        page.evaluate("()=>{File.prototype.arrayBuffer=window.originalPlanRead;delete window.originalPlanRead;delete window.finishPlanRead}")
    for width in (390,1280):
        page.set_viewport_size({"width":width,"height":844})
        if width==390:
            expect(page.locator("#mobileNav")).to_be_visible()
            expect(page.locator("nav")).to_be_hidden()
        else:
            expect(page.locator("#mobileNav")).to_be_hidden()
            expect(page.locator("nav")).to_be_visible()
        for name in ("home","convert","rename","duplicates","textdiff","docsearch","notes","integrity","audit","texttools","extract","jsonview","images","pdf","chat","knowledge"):
            open_tool(name)
            expect(page.locator("#"+name)).to_be_visible(timeout=5000)
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            assert page.locator("nav a[aria-current=page]").count()==1
            expect(page.locator("#mobileNav")).to_have_value(name)
            page.screenshot(path=f"portal-{'standalone' if len(sys.argv)>1 else 'source'}-{width}-{name}.png",full_page=True)
        if width==390:
            assert page.locator("#hashRows tbody tr").first.evaluate("(e)=>getComputedStyle(e).display")=="grid"
            assert page.locator("#hashRows tbody tr td:nth-child(3)").first.evaluate("(e)=>getComputedStyle(e).gridColumn")=="1 / -1"
    assert not errors,errors
    assert not network,network
    browser.close()
print("PASS portal conversion, risk guard, ZIP contents, responsive layout and offline browser")
