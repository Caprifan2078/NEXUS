"""Browser regression for optional planner mode, with no real inference."""
import json
import sys
import threading
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
from local_planner_workspace import WorkspaceServer
from ollama_plan import SCHEMA, UnsupportedTask
from planner_quality import CASES

quality_cases={case[3]:case[4] for case in CASES}

calls=[]
models=[{"name":"mock:local"},{"name":"second:local"}]
model_calls=[]
benchmark_calls=[]
benchmark_entered=threading.Event()
benchmark_release=threading.Event()
benchmark_release.set()
runtime_available=True
release=threading.Event()
entered=threading.Event()
def benchmark(model, **kwargs):
    benchmark_calls.append(model)
    benchmark_entered.set()
    if not benchmark_release.wait(5):
        raise ValueError("benchmark fixture timeout")
    return {
        "model":model,"totalDurationMs":1200.0,"loadDurationMs":300.0,
        "promptTokens":18,"promptEvalDurationMs":100.0,"outputTokens":96,
        "generationDurationMs":800.0,"tokensPerSecond":120.0,"note":"mock",
    }

def diagnose(**kwargs):
    return {
        "system":{"os":"windows","arch":"amd64","cpuThreads":16,"memoryTotalBytes":16*1024**3,
                 "memoryAvailableBytes":8*1024**3,"memoryKnown":True,
                 "gpus":[{"vendor":"NVIDIA","name":"Mock RTX","memoryTotalBytes":8*1024**3,
                          "memoryFreeBytes":6*1024**3,"memoryUsedBytes":2*1024**3,
                          "memoryKnown":True,"memoryTotalKnown":True,"utilizationKnown":True,"utilizationPercent":20},
                         {"vendor":"AMD","name":"Mock Radeon","memoryTotalBytes":8*1024**3,
                          "memoryKnown":False,"memoryTotalKnown":True,"utilizationKnown":False}],
                 "gpuStatus":"detected","gpuStatusNote":"mock"},
        "models":[{"name":item["name"],"sizeBytes":1024,"fit":"headroom"} for item in models],
        "runtimeModels":([{"name":"mock:local","sizeBytes":2048,"sizeKnown":True,
                           "vramBytes":1024**3,"vramKnown":True,"contextLength":4096,"contextKnown":True}]
                         if benchmark_calls and not model_calls else ([{"name":model_calls[-1],"vramBytes":0,"vramKnown":True}] if model_calls else [])),
        "runtimeModelsKnown":runtime_available,"runtimeNote":"" if runtime_available else "Ollama runtime недоступен",
        "note":"mock",
    }

def generate(task,model,**kwargs):
    calls.append(task)
    model_calls.append(model)
    if task in quality_cases:
        steps=quality_cases[task]
        if steps is None:
            raise UnsupportedTask("explicit refusal")
        return {"schema":SCHEMA,"steps":steps}
    if task=="unsupported":
        raise UnsupportedTask("empty")
    if task=="backend failure":
        raise ValueError("private backend fixture detail")
    if task=="delayed":
        entered.set()
        if not release.wait(5):
            raise ValueError("fixture timeout")
    return {"schema":SCHEMA,"steps":[{"tool":"search","query":"hello","caseSensitive":False}]}

analysis_calls=[]
analysis_fail_once=True
synthesis_calls=[]
long_synthesis_calls=[]
long_synthesis_fail_once=True
chat_calls=[]
def chat_fixture(messages, model, **kwargs):
    global analysis_fail_once,long_synthesis_fail_once
    prompt=messages[-1]["content"]
    if prompt.startswith("Задача: длинный анализ\n"):
        return {"text":"д"*1500, "truncated":"часть 2 из 3" in prompt}
    if prompt.startswith("Составь краткое итоговое заключение по задаче: длинный анализ"):
        long_synthesis_calls.append(messages)
        if "Предыдущее заключение:\nитог\n" in prompt and long_synthesis_fail_once:
            long_synthesis_fail_once=False
            raise ValueError("fixture failure during synthesis")
        return {"text":"итог","truncated":False}
    if messages[-1]["content"].startswith("Составь краткое итоговое заключение"):
        synthesis_calls.append(messages)
        return {"text":"<img src=x> итог по частям 1–3", "truncated":False}
    if messages[-1]["content"].startswith("Задача: тест анализа\n"):
        analysis_calls.append(messages)
        if "часть 2 из 3" in messages[-1]["content"] and analysis_fail_once:
            analysis_fail_once=False
            raise ValueError("fixture failure on part 2")
        return {"text":"<img src=x> результат", "truncated":False}
    chat_calls.append((messages,model))
    if messages[-1]["content"]=="fail":
        raise ValueError("fixture internal error")
    return {"text":"<img src=x onerror=alert(1)> ответ", "truncated":False}

pull_calls=[]
def pull_fixture(model, **kwargs):
    pull_calls.append(model)
    models.append({"name":model})

with WorkspaceServer("mock:local",generate=generate,discover=lambda **kw:list(models),benchmark=benchmark,diagnose=diagnose,chat=chat_fixture,pull=pull_fixture) as server:
    thread=threading.Thread(target=server.serve_forever,daemon=True)
    thread.start()
    try:
        with sync_playwright() as pw:
            browser=pw.chromium.launch()
            page=browser.new_page(accept_downloads=True)
            errors=[]
            requests=[]
            page.on("pageerror",lambda e: errors.append(str(e)))
            page.on("request",lambda r: requests.append(r.url))
            page.goto(server.url+"#home")
            expect(page.locator("#homeAiTitle")).to_have_text("Локальный ИИ-помощник")
            expect(page.locator("#workspaceMode")).to_contain_text("с локальным ИИ")
            page.locator("#homeAiAction").click()
            expect(page.locator("#chat")).to_be_visible()
            expect(page.locator("#chatModel")).to_have_value("mock:local")
            page.locator("nav a[href='#knowledge']").click()
            page.locator("#kbFiles").set_input_files({"name":"reference.txt","mimeType":"text/plain","buffer":"Срок договора 30 дней.".encode("utf-8")})
            page.locator("#kbImport").click()
            expect(page.locator("#kbStatus")).to_contain_text("Документов: 1")
            page.locator("#kbQuery").fill("срок")
            page.locator("#kbSearch").click()
            page.locator("#kbResults .kb-chat").first.click()
            expect(page.locator("#chat")).to_be_visible()
            assert "Источник №1: reference.txt" in page.locator("#chatInput").input_value()
            assert "Срок договора 30 дней." in page.locator("#chatInput").input_value()
            assert not chat_calls
            page.locator("#chatInput").fill("")
            page.locator("#chatDocument > summary").click()
            page.locator("#chatDocFile").set_input_files({"name":"private.txt","mimeType":"text/plain","buffer":"Текст документа".encode("utf-8")})
            expect(page.locator("#chatDocExcerpt")).to_have_value("Текст документа")
            expect(page.locator("#chatDocStatus")).to_contain_text("Ничего не отправлено")
            assert not chat_calls
            page.locator("#chatQuickActions button").first.click()
            expect(page.locator("#chatInput")).to_have_value("Кратко перескажи следующий текст. Выдели основные мысли.")
            page.locator("#chatDocInsert").click()
            expect(page.locator("#chatInput")).to_have_value("Кратко перескажи следующий текст. Выдели основные мысли.\n\n--- Начало документа ---\nТекст документа\n--- Конец документа ---")
            assert not chat_calls
            page.locator("#chatDocClear").click()
            expect(page.locator("#chatDocExcerpt")).to_have_value("")
            page.locator("#chatDocFile").set_input_files({"name":"large.txt","mimeType":"text/plain","buffer":b"x"*9000})
            expect(page.locator("#chatDocPageStatus")).to_have_text("Часть 1 из 3")
            expect(page.locator("#chatDocExcerpt")).to_have_value("x"*4096)
            expect(page.locator("#chatDocPrev")).to_be_disabled()
            page.locator("#docAnalysis summary").click()
            page.locator("#docAnalysisTask").fill("тест анализа")
            page.once("dialog",lambda d:d.dismiss())
            page.locator("#docAnalysisRun").click()
            assert not analysis_calls
            page.once("dialog",lambda d:d.accept())
            page.locator("#docAnalysisRun").click()
            expect(page.locator("#docAnalysisStatus")).to_contain_text("Сохранено 1 из 3")
            expect(page.locator("#docAnalysisResults article")).to_have_count(1)
            expect(page.locator("#docAnalysisResults img")).to_have_count(0)
            with page.expect_download() as d:page.locator("#docAnalysisSave").click()
            partial=json.loads(Path(d.value.path()).read_bytes())
            assert partial["complete"] is False and len(partial["parts"])==1
            page.locator("#docAnalysisResume").click()
            expect(page.locator("#docAnalysisStatus")).to_contain_text("всех 3 частей")
            expect(page.locator("#docAnalysisResults article")).to_have_count(3)
            assert len(analysis_calls)==4 and all(len(m)==1 and m[0]["role"]=="user" for m in analysis_calls)
            assert "часть 2 из 3" in analysis_calls[2][0]["content"]
            assert "x"*808 in analysis_calls[-1][0]["content"]
            with page.expect_download() as d:page.locator("#docAnalysisSave").click()
            full=json.loads(Path(d.value.path()).read_bytes())
            assert full["complete"] is True and [x["number"] for x in full["parts"]]==[1,2,3]
            expect(page.locator("#docAnalysisSynthesize")).to_be_enabled()
            page.once("dialog",lambda d:d.accept())
            page.locator("#docAnalysisSynthesize").click()
            expect(page.locator("#docAnalysisStatus")).to_contain_text("Заключение составлено")
            expect(page.locator("#docAnalysisSummary")).to_contain_text("итог по частям 1–3")
            expect(page.locator("#docAnalysisConclusion img")).to_have_count(0)
            assert len(synthesis_calls)==1 and len(synthesis_calls[0])==1
            assert all("Часть "+str(i)+":" in synthesis_calls[0][0]["content"] for i in (1,2,3))
            with page.expect_download() as d:page.locator("#docAnalysisSave").click()
            report=json.loads(Path(d.value.path()).read_bytes())
            assert report["synthesis"]["processedBlocks"]==3 and report["synthesis"]["truncatedParts"]==[]
            assert len(report["parts"])==3
            page.locator("#docAnalysisTask").fill("длинный анализ")
            page.once("dialog",lambda d:d.accept())
            page.locator("#docAnalysisRun").click()
            expect(page.locator("#docAnalysisStatus")).to_contain_text("всех 3 частей")
            expect(page.locator("#docAnalysisConclusion")).to_be_hidden()
            page.once("dialog",lambda d:d.accept())
            page.locator("#docAnalysisSynthesize").click()
            expect(page.locator("#docAnalysisStatus")).to_contain_text("Заключение не обновлено")
            expect(page.locator("#docAnalysisConclusion")).to_be_hidden()
            expect(page.locator("#docAnalysisResults article")).to_have_count(3)
            assert len(long_synthesis_calls)>=2
            with page.expect_download() as d:page.locator("#docAnalysisSave").click()
            failed=json.loads(Path(d.value.path()).read_bytes())
            assert failed["complete"] is True and "synthesis" not in failed
            page.once("dialog",lambda d:d.accept())
            page.locator("#docAnalysisSynthesize").click()
            expect(page.locator("#docAnalysisStatus")).to_contain_text("Заключение составлено")
            expect(page.locator("#docAnalysisCoverage")).to_contain_text("части 2")
            with page.expect_download() as d:page.locator("#docAnalysisSave").click()
            merged=json.loads(Path(d.value.path()).read_bytes())
            assert merged["synthesis"]["steps"]>=2
            assert merged["synthesis"]["processedBlocks"]==merged["synthesis"]["totalBlocks"]==6
            assert merged["synthesis"]["truncatedParts"]==[2]
            assert len(merged["parts"])==3
            assert not chat_calls
            page.locator("#docAnalysis summary").click()
            page.locator("#chatDocNext").click()
            expect(page.locator("#chatDocPageStatus")).to_have_text("Часть 2 из 3")
            page.locator("#chatDocExcerpt").fill("сокращённый фрагмент")
            page.once("dialog",lambda d:d.dismiss())
            page.locator("#chatDocNext").click()
            expect(page.locator("#chatDocExcerpt")).to_have_value("сокращённый фрагмент")
            page.once("dialog",lambda d:d.accept())
            page.locator("#chatDocNext").click()
            expect(page.locator("#chatDocPageStatus")).to_have_text("Часть 3 из 3")
            expect(page.locator("#chatDocExcerpt")).to_have_value("x"*808)
            expect(page.locator("#chatDocNext")).to_be_disabled()
            page.locator("#chatDocFile").set_input_files({"name":"unicode.txt","mimeType":"text/plain","buffer":("a"*4095+"🦔"+"ё"*2500).encode("utf-8")})
            expect(page.locator("#chatDocPageStatus")).to_have_text("Часть 1 из 3")
            expect(page.locator("#chatDocExcerpt")).to_have_value("a"*4095)
            page.locator("#chatDocNext").click()
            expect(page.locator("#chatDocExcerpt")).to_have_value("🦔"+"ё"*2046)
            expect(page.locator("#chatDocInsert")).to_be_enabled()
            # Three-byte code point cannot fit into the previous two bytes.
            page.locator("#chatDocFile").set_input_files({"name":"three-byte.txt","mimeType":"text/plain","buffer":("a"*4094+"界"+"x").encode("utf-8")})
            expect(page.locator("#chatDocPageStatus")).to_have_text("Часть 1 из 2")
            expect(page.locator("#chatDocExcerpt")).to_have_value("a"*4094)
            page.locator("#chatDocNext").click()
            expect(page.locator("#chatDocExcerpt")).to_have_value("界x")
            # Full 1 MiB import, exact boundary including supplementary code point.
            unicode_block="界"*1364+"🦔"
            page.locator("#chatDocFile").set_input_files({"name":"max-unicode.txt","mimeType":"text/plain","buffer":(unicode_block*256).encode("utf-8")})
            expect(page.locator("#chatDocPageStatus")).to_have_text("Часть 1 из 256")
            expect(page.locator("#chatDocExcerpt")).to_have_value(unicode_block)
            page.locator("#chatDocNext").click()
            expect(page.locator("#chatDocPageStatus")).to_have_text("Часть 2 из 256")
            expect(page.locator("#chatDocExcerpt")).to_have_value(unicode_block)
            page.locator("#chatDocFile").set_input_files({"name":"broken.docx","mimeType":"application/octet-stream","buffer":b"bad"})
            expect(page.locator("#chatDocStatus")).to_contain_text("Не удалось открыть")
            expect(page.locator("#chatDocInsert")).to_be_disabled()
            assert not chat_calls
            page.locator("#chatDocument > summary").click()
            page.locator("#chatInput").fill("Привет")
            page.locator("#chatSend").click()
            expect(page.locator("#chatStatus")).to_have_text("Ответ получен.")
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(2)
            expect(page.locator("#chatTranscript img")).to_have_count(0)
            expect(page.locator("#chatTranscript")).to_contain_text("<img src=x onerror=alert(1)> ответ")
            page.locator("#chatInput").fill("Продолжи")
            expect(page.locator("#chatSend")).to_be_enabled()
            page.locator("#chatSend").click()
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(4)
            assert [m["role"] for m in chat_calls[-1][0]]==["user","assistant","user"]
            assert chat_calls[-1][0][0]["content"]=="Привет"
            page.locator("#chatInput").fill("fail")
            expect(page.locator("#chatSend")).to_be_enabled()
            page.locator("#chatSend").click()
            expect(page.locator("#chatStatus")).to_contain_text("Не удалось")
            expect(page.locator("#chatInput")).to_have_value("fail")
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(4)
            with page.expect_download() as d:page.locator("#chatExport").click()
            saved_chat=Path(d.value.path()).read_bytes()
            exported=json.loads(saved_chat)
            assert len(exported["messages"])==4
            assert exported["schema"]=="nexus-local-chat-v2" and exported["draft"]=="fail" and exported["recentContext"] is False
            before_restore=len(chat_calls)
            page.locator("#chatBackup summary").click()
            page.locator("#chatRestore").set_input_files({"name":"broken.json","mimeType":"application/json","buffer":b'{"schema":"nexus-local-chat-v1","messages":[{"role":"system","content":"bad"}]}'})
            expect(page.locator("#chatBackupStatus")).to_contain_text("Диалог не изменён")
            expect(page.locator("#chatInput")).to_have_value("fail")
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(4)
            page.once("dialog",lambda d:d.dismiss())
            page.locator("#chatRestore").set_input_files({"name":"valid.json","mimeType":"application/json","buffer":saved_chat})
            expect(page.locator("#chatBackupStatus")).to_contain_text("Восстановление отменено")
            page.once("dialog",lambda d:d.accept())
            page.locator("#chatRestore").set_input_files({"name":"valid.json","mimeType":"application/json","buffer":saved_chat})
            expect(page.locator("#chatBackupStatus")).to_contain_text("Восстановлено сообщений: 4")
            expect(page.locator("#chatInput")).to_have_value("fail")
            expect(page.locator("#chatTranscript img")).to_have_count(0)
            assert len(chat_calls)==before_restore
            # A fresh browser page restores v1 and v2 without model requests.
            restored_page=browser.new_page()
            restored_page.goto(server.url+"#chat")
            expect(restored_page.locator("#chatModel")).to_have_value("mock:local")
            restored_page.locator("#chatBackup summary").click()
            old=json.dumps({"schema":"nexus-local-chat-v1","messages":exported["messages"]}).encode("utf-8")
            restored_page.locator("#chatRestore").set_input_files({"name":"v1.json","mimeType":"application/json","buffer":old})
            expect(restored_page.locator("#chatTranscript .chat-message")).to_have_count(4)
            expect(restored_page.locator("#chatInput")).to_have_value("")
            restored_page.once("dialog",lambda d:d.accept())
            restored_page.locator("#chatRestore").set_input_files({"name":"v2.json","mimeType":"application/json","buffer":saved_chat})
            expect(restored_page.locator("#chatInput")).to_have_value("fail")
            expect(restored_page.locator("#chatTranscript img")).to_have_count(0)
            assert len(chat_calls)==before_restore
            restored_page.close()
            # A near-limit message does not fit with previous history. Explicit
            # rolling context omits complete pairs, but the transcript survives.
            page.locator("#chatInput").fill("z"*8150)
            expect(page.locator("#chatSend")).to_be_disabled()
            expected_bytes=8150+sum(len(m["content"].encode("utf-8")) for m in exported["messages"])
            expect(page.locator("#chatContext")).to_contain_text(f"{expected_bytes} / 8192 байт")
            page.locator("#chatRecentContext").check()
            expect(page.locator("#chatContext")).to_contain_text("8150 / 8192 байт")
            expect(page.locator("#chatContext")).to_contain_text("не число токенов модели")
            expect(page.locator("#chatContextWarning")).to_contain_text("4 ранних сообщений")
            expect(page.locator("#chatSend")).to_be_enabled()
            page.locator("#chatSend").click()
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(6)
            assert chat_calls[-1][0]==[{"role":"user","content":"z"*8150}]
            with page.expect_download() as d:page.locator("#chatExport").click()
            assert len(json.loads(Path(d.value.path()).read_bytes())["messages"])==6
            # Restore the failed-chat state expected by the diagnostics checks.
            page.locator("#chatInput").fill("fail")
            expect(page.locator("#chatSend")).to_be_enabled()
            page.locator("#chatSend").click()
            expect(page.locator("#chatStatus")).to_contain_text("Не удалось")
            page.once("dialog",lambda d:d.accept())
            page.locator("#chatNew").click()
            expect(page.locator("#chatTranscript .chat-message")).to_have_count(0)
            page.locator("nav a[href='#audit']").click()
            expect(page.locator("#audit")).to_be_visible()
            expect(page.locator("#localPlannerModel")).to_have_value("mock:local")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            expect(page.locator("#localPlannerSystemStatus")).to_contain_text("Mock RTX")
            expect(page.locator("#localPlannerSystemStatus")).to_contain_text("выделенная VRAM всего 8.0 GiB, текущая занятость неизвестна")
            expect(page.locator("#localPlannerSystemStatus")).to_contain_text("mock")
            # A failed chat invalidates runtime telemetry. Refresh before testing
            # the fixture's known empty runtime inventory.
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("Состояние Ollama могло измениться")
            page.locator("#localPlannerRefresh").click()
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("сейчас нет загруженных моделей")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            expect(page.locator("#localPlannerComparisonExport")).to_be_disabled()
            expect(page.locator("#localPlannerBenchmark")).to_be_enabled()
            page.locator("#localPlannerBenchmark").click()
            expect(page.locator("#localPlannerBenchmarkStatus")).to_contain_text("Скорость генерации: 120.0 токенов/с")
            assert benchmark_calls==["mock:local"]
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("mock:local")
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("VRAM")
            expect(page.locator("#localPlannerModelFit")).to_contain_text("Фактическое выделение Ollama")
            page.locator("#localPlannerModel").select_option("second:local")
            expect(page.locator("#localPlannerModelFit")).to_contain_text("Модель сейчас не загружена")
            benchmark_entered.clear()
            benchmark_release.clear()
            page.locator("#localPlannerBenchmark").click()
            try:
                assert benchmark_entered.wait(3)
                expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("Выполняется измерение")
                expect(page.locator("#localPlannerModelFit")).to_contain_text("Состояние загрузки модели неизвестно")
                expect(page.locator("#localPlannerRuntimeStatus")).not_to_contain_text("Загруженные модели:")
            finally:
                benchmark_release.set()
            expect(page.locator("#localPlannerBenchmarkHistory")).to_contain_text("mock:local")
            expect(page.locator("#localPlannerBenchmarkHistory")).to_contain_text("second:local")
            assert benchmark_calls==["mock:local","second:local"]
            comparison=page.locator("#localPlannerComparison")
            mock_row=comparison.locator("tbody tr").filter(has_text="mock:local")
            second_row=comparison.locator("tbody tr").filter(has_text="second:local")
            expect(mock_row.locator("td").nth(0)).to_have_text("120.0 (1 тест.)")
            expect(second_row.locator("td").nth(0)).to_have_text("120.0 (1 тест.)")
            expect(second_row.locator("td").nth(1)).to_have_text("Не измерена")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            page.locator("#localPlannerComparison").locator("xpath=ancestor::details").locator("summary").click()
            with page.expect_download() as downloaded:
                page.locator("#localPlannerComparisonExport").click()
            speed_report=json.loads(Path(downloaded.value.path()).read_bytes())
            assert speed_report["schema"]=="nexus-model-comparison-v1"
            assert speed_report["modelIdentityStatus"]=="unverified_names"
            assert speed_report["runtimeObservedAt"]
            assert len(speed_report["corpusSha256"])==64
            entries={entry["model"]:entry for entry in speed_report["models"]}
            assert entries["mock:local"]["speed"]=={"samples":[120.0],"medianTokensPerSecond":120.0}
            assert entries["mock:local"]["quality"] is None
            assert entries["mock:local"]["vramBytes"]==1024**3
            assert entries["second:local"]["runtimeState"]=="unloaded"
            assert entries["second:local"]["vramBytes"] is None
            page.locator("#localPlannerModel").select_option("mock:local")
            runtime_available=False
            page.locator("#localPlannerRefresh").click()
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("Ollama runtime недоступен")
            expect(mock_row.locator("td").nth(0)).to_have_text("Не измерена")
            expect(mock_row.locator("td").nth(3)).to_have_text("Неизвестно")
            expect(page.locator("#localPlannerModelFit")).to_contain_text("Состояние загрузки модели неизвестно")
            expect(page.locator("#localPlannerModelFit")).not_to_contain_text("Фактическое выделение Ollama")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            runtime_available=True
            page.locator("#localPlannerRefresh").click()
            expect(page.locator("#localPlannerModelFit")).to_contain_text("Фактическое выделение Ollama")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            page.locator("#auditFiles").set_input_files({"name":"private.txt","mimeType":"text/plain","buffer":b"hello"})
            page.locator("#localPlannerTask").fill("find hello")
            page.locator("#localPlannerGenerate").click()
            expect(page.locator("#localPlannerStatus")).to_contain_text("Черновик готов")
            expect(page.locator("#localPlannerGenerationInfo")).to_contain_text("План проверен · Ожидание:")
            assert calls==["find hello"]
            assert model_calls==["mock:local"]
            assert json.loads(page.locator("#auditPlanText").input_value())["steps"][0]["tool"]=="search"
            expect(page.locator("#auditPlanPreview")).to_be_focused()
            expect(page.locator("#auditPlanPreviewSteps li")).to_have_text(["Найти текст «hello» (без учёта регистра)."])
            expect(page.locator("#auditPlanPreviewStatus")).to_contain_text("отдельно запустите сценарий")
            expect(page.locator("#auditRun")).to_be_disabled()
            expect(page.locator("#auditCurrentPlanStatus")).to_contain_text("точные копии → SHA-256")
            expect(page.locator("#auditCurrentPlanStatus")).to_contain_text("Запуск заблокирован")
            expect(page.locator("#auditDup")).to_be_checked()
            expect(page.locator("#auditHash")).to_be_checked()
            expect(page.locator("#auditSave")).to_be_disabled()
            page.locator("#auditPlanApply").click()
            expect(page.locator("#auditRun")).to_be_enabled()
            expect(page.locator("#auditCurrentPlanStatus")).to_contain_text("поиск «hello»")
            expect(page.locator("#auditCurrentPlanStatus")).not_to_contain_text("Запуск заблокирован")
            expect(page.locator("#auditDup")).not_to_be_checked()
            expect(page.locator("#auditHash")).not_to_be_checked()
            expect(page.locator("#auditSave")).to_be_disabled()
            page.locator("#auditRun").click()
            expect(page.locator("#auditSave")).to_be_enabled()
            with page.expect_download() as d:
                page.locator("#auditSave").click()
            report=json.loads(Path(d.value.path()).read_bytes())
            assert report["steps"][0]["result"]["matchedLines"]==1
            old=page.locator("#auditPlanText").input_value()
            page.locator("#localPlannerModel").select_option("second:local")
            page.locator("#localPlannerTask").fill("unsupported")
            page.locator("#localPlannerGenerate").click()
            expect(page.locator("#localPlannerStatus")).to_contain_text("не предложила")
            expect(page.locator("#localPlannerGenerationInfo")).to_contain_text("HTTP 422")
            expect(page.locator("#localPlannerGenerationInfo")).to_contain_text("готовым сценарием без ИИ")
            assert page.locator("#auditPlanText").input_value()==old
            assert model_calls[-1]=="second:local"
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("second:local")
            expect(page.locator("#localPlannerModelFit")).to_contain_text("0.0 GiB VRAM")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            page.locator("#localPlannerTask").fill("backend failure")
            page.locator("#localPlannerGenerate").click()
            expect(page.locator("#localPlannerGenerationInfo")).to_contain_text("HTTP 502")
            expect(page.locator("#localPlannerGenerationInfo")).to_contain_text("Причина не определена")
            expect(page.locator("#localPlannerStatus")).not_to_contain_text("private backend fixture detail")
            assert page.locator("#auditPlanText").input_value()==old
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            page.locator("#localPlannerTask").fill("delayed")
            page.locator("#localPlannerGenerate").click()
            assert entered.wait(3)
            page.locator("#auditPlanText").fill("manual edit")
            release.set()
            expect(page.locator("#localPlannerStatus")).to_contain_text("редактор изменился")
            expect(page.locator("#localPlannerGenerationInfo")).to_contain_text("План проверен, но не записан")
            assert page.locator("#auditPlanText").input_value()=="manual edit"
            expect(page.locator("#auditPlanPreviewStatus")).to_contain_text("Черновик недопустим")
            expect(page.locator("#auditPlanPreviewSteps li")).to_have_count(0)
            expect(page.locator("#auditRun")).to_be_disabled()
            page.locator("#auditPlanApply").click()
            expect(page.locator("#auditPlanStatus")).to_contain_text("План отклонён")
            expect(page.locator("#auditRun")).to_be_disabled()
            # Cancellation must invalidate previously known runtime telemetry
            # without changing the user-edited draft or applying a plan.
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            expect(page.locator("#localPlannerModelFit")).to_contain_text("0.0 GiB VRAM")
            release.clear()
            entered.clear()
            page.locator("#localPlannerTask").fill("delayed")
            page.locator("#localPlannerGenerate").click()
            assert entered.wait(3)
            expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("Выполняется генерация")
            expect(page.locator("#localPlannerModelFit")).to_contain_text("Состояние загрузки модели неизвестно")
            expect(page.locator("#localPlannerModelFit")).not_to_contain_text("Фактическое выделение Ollama")
            try:
                page.locator("#localPlannerCancel").click()
                expect(page.locator("#localPlannerStatus")).to_contain_text("Ожидание отменено")
                expect(page.locator("#localPlannerGenerationInfo")).to_contain_text("Отмена ожидания")
                expect(page.locator("#localPlannerRuntimeStatus")).to_contain_text("Состояние Ollama могло измениться")
                expect(page.locator("#localPlannerModelFit")).to_contain_text("Состояние загрузки модели неизвестно")
                expect(page.locator("#localPlannerModelFit")).not_to_contain_text("Фактическое выделение Ollama")
                expect(page.locator("#localPlannerGenerate")).to_be_enabled()
                assert page.locator("#auditPlanText").input_value()=="manual edit"
            finally:
                release.set()
            page.locator("#localPlannerRefresh").click()
            expect(page.locator("#localPlannerModelFit")).to_contain_text("0.0 GiB VRAM")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            assert page.locator("#auditPlanText").input_value()=="manual edit"
            models.clear()
            page.locator("#localPlannerRefresh").click()
            expect(page.locator("#localPlannerModelsStatus")).to_contain_text("Нет доступных")
            page.locator("nav a[href='#chat']").click()
            expect(page.locator("#chatSetup")).to_be_visible()
            expect(page.locator("#chatInstallModel")).to_be_visible()
            page.locator("#chatInstallModel").select_option("qwen3:1.7b")
            expect(page.locator("#chatInstallCommand")).to_have_value("ollama pull qwen3:1.7b")
            expect(page.locator("#chatSend")).to_be_disabled()
            page.once("dialog",lambda d:d.accept())
            page.locator("#chatInstall").click()
            expect(page.locator("#chatInstallStatus")).to_contain_text("Модель установлена и выбрана")
            expect(page.locator("#chatModel")).to_have_value("qwen3:1.7b")
            assert pull_calls==["qwen3:1.7b"]
            models.clear()
            page.locator("#chatRefresh").click()
            expect(page.locator("#chatModelStatus")).to_contain_text("Нет доступных")
            page.locator("nav a[href='#audit']").click()
            expect(page.locator("#localPlannerGenerate")).to_be_disabled()
            models.append({"name":"second:local"})
            page.locator("#localPlannerRefresh").click()
            expect(page.locator("#localPlannerModelsStatus")).to_contain_text("Доступно локальных моделей: 1")
            expect(page.locator("#localPlannerModel")).to_have_value("")
            page.locator("#localPlannerModel").select_option("second:local")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            old_plan=page.locator("#auditPlanText").input_value()
            old_calls=len(calls)
            page.locator("#localPlannerQuality").locator("xpath=ancestor::details").locator("summary").click()
            expect(page.locator("#localPlannerQuality")).to_be_enabled()
            page.locator("#localPlannerQuality").click()
            expect(page.locator("#localPlannerQualityStatus")).to_contain_text("Точность: 100.0%",timeout=30000)
            assert calls[old_calls:]==[case[3] for case in CASES]
            expect(second_row.locator("td").nth(1)).to_have_text("100.0% (18/18; ошибок 0)")
            expect(second_row.locator("td").nth(3)).to_have_text("0.0 GiB")
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            with page.expect_download() as downloaded:
                page.locator("#localPlannerComparisonExport").click()
            quality_report=json.loads(Path(downloaded.value.path()).read_bytes())
            assert quality_report["runtimeObservedAt"]
            assert len(quality_report["models"])==1
            entry=quality_report["models"][0]
            assert entry["model"]=="second:local"
            assert entry["speed"] is None
            assert entry["quality"]=={"pass":18,"wrong":0,"refusal":0,"error":0,"total":18,"accuracyPercent":100}
            assert entry["runtimeState"]=="reported" and entry["vramBytes"]==0
            assert "manual edit" not in json.dumps(quality_report)
            assert "private.txt" not in json.dumps(quality_report)
            page.locator("#localPlannerRefresh").click()
            expect(second_row.locator("td").nth(1)).to_have_text("Не измерена")
            expect(page.locator("#localPlannerComparisonExport")).to_be_disabled()
            expect(page.locator("#localPlannerGenerate")).to_be_enabled()
            # Saved reports are local, read-only and separate from live metrics.
            saved=page.locator("#localPlannerComparisonImport")
            saved.locator("xpath=ancestor::details").locator("summary").click()
            requests_before=len(requests)
            def import_report(value):
                saved.set_input_files({"name":"comparison.json","mimeType":"application/json",
                                       "buffer":json.dumps(value).encode("utf-8")})
            import_report(quality_report)
            expect(page.locator("#localPlannerComparisonImportStatus")).to_contain_text("совпадает набор заданий")
            saved_row=page.locator("#localPlannerSavedComparison tbody tr")
            expect(saved_row.locator("td").nth(1)).to_have_text("100.0% (18/18; ошибок 0)")
            expect(saved_row.locator("td").nth(3)).to_have_text("0.0 GiB")
            expect(second_row.locator("td").nth(1)).to_have_text("Не измерена")
            expect(page.locator("#localPlannerComparisonExport")).to_be_disabled()
            other=json.loads(json.dumps(quality_report))
            other["corpusSha256"]="0"*64
            import_report(other)
            expect(page.locator("#localPlannerComparisonImportStatus")).to_contain_text("другой набор заданий")
            invalid_reports=[]
            for field,value in (("accuracyPercent",99),("total",19),("pass",-1)):
                bad=json.loads(json.dumps(quality_report))
                bad["models"][0]["quality"][field]=value
                invalid_reports.append(bad)
            bad=json.loads(json.dumps(quality_report))
            bad["models"].append(bad["models"][0].copy())
            invalid_reports.append(bad)
            bad=json.loads(json.dumps(quality_report))
            bad["models"][0]["runtimeState"]="unknown"
            invalid_reports.append(bad)
            bad=json.loads(json.dumps(speed_report))
            bad["models"][0]["speed"]["medianTokensPerSecond"]=999
            invalid_reports.append(bad)
            for bad in invalid_reports:
                import_report(bad)
                expect(page.locator("#localPlannerComparisonImportStatus")).to_contain_text("Не удалось открыть отчёт")
                expect(saved_row).to_have_count(0)
            saved.set_input_files({"name":"oversized.json","mimeType":"application/json",
                                   "buffer":b" "*262145})
            expect(page.locator("#localPlannerComparisonImportStatus")).to_contain_text("превышает 256 КиБ")
            assert len(requests)==requests_before
            assert page.locator("#auditPlanText").input_value()==old_plan
            # A user-edited draft is displayed as inert text, never HTML.
            literal='<img src=x onerror=alert(1)>'
            draft={"schema":SCHEMA,"steps":[{"tool":"search","query":literal,"caseSensitive":True},{"tool":"duplicates"}]}
            page.locator("#auditPlanText").fill(json.dumps(draft))
            expect(page.locator("#auditPlanPreviewSteps li")).to_have_text([
                "Найти точные копии файлов (без удаления).",
                "Найти текст «"+literal+"» (с учётом регистра)."])
            expect(page.locator("#auditPlanPreview img")).to_have_count(0)
            expect(page.locator("#auditQuery")).to_have_value("hello")
            expect(page.locator("#auditRun")).to_be_disabled()
            page.locator("#auditPlanDiscard").click()
            expect(page.locator("#auditPlanText")).to_have_value("")
            expect(page.locator("#auditPlanStatus")).to_contain_text("Черновик отброшен")
            expect(page.locator("#auditRun")).to_be_enabled()
            expect(page.locator("#auditQuery")).to_have_value("hello")
            expect(page.locator("#auditDup")).not_to_be_checked()
            expect(page.locator("#auditHash")).not_to_be_checked()
            assert all(u.startswith(server.origin+"/") for u in requests),requests
            assert not errors,errors
            browser.close()
    finally:
        release.set()
        benchmark_release.set()
        server.shutdown()
        thread.join(timeout=3)
print("PASS optional local planner workspace: explicit execution, errors, stale draft and same-origin requests")
