"""Build optional same-origin AI workspace; ordinary offline build is unchanged."""
import base64
import hashlib
from pathlib import Path
from bundle import ROOT, bundle

def build():
    source=bundle()
    marker="<meta name=\"nexus-local-token\" content=\"@@NEXUS_LOCAL_TOKEN@@\">"
    panel="""<div class="task-router" id="localAi"><h2>Локальный ИИ · Ollama</h2><p>Запрос передаётся только локальному серверу Ollama. Используйте установленные модели; не вводите секреты.</p><div class="row"><button id="aiModels">Обновить модели</button><label>Модель<select id="aiModel" disabled></select></label></div><label>Вопрос или задача<textarea id="aiQuestion" maxlength="4000"></textarea></label><div class="row"><button id="aiAsk" disabled>Спросить</button><button id="aiRoute" disabled>Подобрать раздел</button><button id="aiCancel" disabled>Отмена</button></div><p id="aiStatus" role="status"></p><pre id="aiAnswer" style="white-space:pre-wrap;overflow-wrap:anywhere"></pre><button id="aiToNote" type="button" class="secondary" disabled>Ответ в заметку</button><div id="aiSuggestion"></div></div>"""
    script=(ROOT/"portal/local_ai.js").read_text(encoding="utf-8")
    if any(x in script.lower() for x in ("<script","</script","<!--")):
        raise ValueError("unsafe inline script")
    digest=base64.b64encode(hashlib.sha256(script.encode()).digest()).decode()
    for anchor in ("</head>",'<label for="toolSearch">',"connect-src 'none'","script-src ","</body>"):
        if source.count(anchor)!=1:
            raise ValueError("missing or duplicate anchor: "+anchor)
    return (source.replace("</head>",marker+"</head>")
        .replace('<label for="toolSearch">',panel+'<label for="toolSearch">')
        .replace("connect-src 'none'","connect-src 'self'")
        .replace("script-src ","script-src 'sha256-"+digest+"' ",1)
        .replace("Без аккаунта, сетевых запросов и сторонних библиотек.","Без аккаунта. Дополнительный локальный режим Ollama; внешняя сеть не требуется.")
        .replace("</body>","<script>"+script+"</script></body>"))

if __name__=="__main__":
    target=ROOT/"dist/NEXUS-local-ai.html"
    target.parent.mkdir(parents=True,exist_ok=True)
    target.write_bytes(build().encode("utf-8"))
