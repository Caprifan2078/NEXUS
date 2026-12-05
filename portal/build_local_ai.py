"""Build optional same-origin AI workspace; ordinary offline build is unchanged."""
import base64
import hashlib
from pathlib import Path
from bundle import ROOT, bundle

def build(source=None):
    if source is None:
        source=bundle()
    marker="<meta name=\"nexus-local-token\" content=\"@@NEXUS_LOCAL_TOKEN@@\">"
    panel="""<div class="task-router" id="localAi"><h2>Локальный ИИ · Ollama</h2><p>Запрос передаётся только локальному серверу Ollama. Используйте установленные модели; не вводите секреты.</p><div class="row"><button id="aiModels">Обновить модели</button><label>Модель<select id="aiModel" disabled></select></label></div><label>Вопрос или задача<textarea id="aiQuestion" maxlength="4000"></textarea></label><div class="row"><button id="aiAsk" disabled>Спросить</button><button id="aiRoute" disabled>Подобрать раздел</button><button id="aiCancel" disabled>Отмена</button></div><p id="aiStatus" role="status"></p><pre id="aiAnswer" style="white-space:pre-wrap;overflow-wrap:anywhere"></pre><button id="aiToNote" type="button" class="secondary" disabled>Ответ в заметку</button><div id="aiSuggestion"></div><details id="aiKnowledge"><summary>Ответ по источникам</summary><p>Найдите сохранённые заметки или добавьте фрагменты из поиска по документам. Выберите не более четырёх источников перед отправкой локальной модели.</p><label><input id="knowledgeMorphology" type="checkbox" checked> Учитывать формы русских слов</label><button id="knowledgeFind" type="button" class="secondary">Найти источники для вопроса</button><div class="row"><button id="knowledgeBrowse" type="button" class="secondary">Просмотреть заметки без поиска</button><button id="knowledgePrev" type="button" hidden>Назад</button><button id="knowledgeNext" type="button" hidden>Далее</button></div><div id="knowledgeResults"></div><div id="documentContext"></div><button id="documentContextClear" type="button" class="secondary" hidden>Очистить фрагменты документов</button><p id="knowledgeStatus" role="status"></p><details id="semanticPanel"><summary>Сравнить по смыслу · локальные эмбеддинги</summary><p>Отметьте до 16 фрагментов. Для сравнения Ollama получит вопрос, названия и выбранные тексты. Затем оставьте до четырёх источников для ответа. Нужна установленная модель эмбеддингов.</p><label>Модель эмбеддингов<select id="semanticModel" disabled></select></label><p id="semanticBudget" role="status"></p><button id="semanticRun" type="button" disabled>Сравнить выбранные фрагменты</button><ol id="semanticResults"></ol><p>Полный поиск: все фрагменты отмеченных сохранённых заметок (до 64). Отдельное подтверждение; файлы не включаются.</p><button id="semanticFull" type="button" class="secondary" disabled>Искать по полному тексту заметок</button></details><p id="knowledgeBudget" role="status"></p><details id="knowledgePreview"><summary>Что будет отправлено модели</summary><pre id="knowledgePayload"></pre></details><button id="knowledgeAsk" type="button" disabled>Спросить по выбранным источникам</button></details></div>"""
    script=(ROOT/"portal/local_ai.js").read_text(encoding="utf-8")
    if any(x in script.lower() for x in ("<script","</script","<!--")):
        raise ValueError("unsafe inline script")
    digest=base64.b64encode(hashlib.sha256(script.encode()).digest()).decode()
    for anchor in ("</head>",'<label for="toolSearch">',"connect-src 'none'","script-src ","</body>"):
        if source.count(anchor)!=1:
            raise ValueError("missing or duplicate anchor: "+anchor)
    return (source.replace("</head>",marker+"</head>")
        .replace('<label for="toolSearch">',panel+'<label for="toolSearch">')
        .replace('<section id="docsearch" hidden>', '<section id="docsearch" hidden><p class="help">Кнопка «К ИИ» добавляет найденный фрагмент к источникам без отправки модели.</p>')
        .replace("connect-src 'none'","connect-src 'self'")
        .replace("script-src ","script-src 'sha256-"+digest+"' ",1)
        .replace("Без аккаунта, сетевых запросов и сторонних библиотек.","Без аккаунта. Дополнительный локальный режим Ollama; внешняя сеть не требуется.")
        .replace("</body>","<script>"+script+"</script></body>"))

if __name__=="__main__":
    import argparse
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pdf-archive",type=Path)
    args=parser.parse_args()
    source=None
    if args.pdf_archive:
        from pdf_experiment import build as build_pdf
        folder=ROOT/"dist/pdf-workspace"
        build_pdf(args.pdf_archive,folder)
        source=(folder/"index.html").read_text(encoding="utf-8")
    target=ROOT/"dist/NEXUS-local-ai.html"
    target.parent.mkdir(parents=True,exist_ok=True)
    target.write_bytes(build(source).encode("utf-8"))
