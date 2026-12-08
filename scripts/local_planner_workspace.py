"""Optional same-origin loopback workspace with local Ollama planning.

The normal EXE and standalone HTML remain network-disabled.
"""
import argparse
import base64
import hashlib
import json
import secrets
import sys
import threading
import webbrowser
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import ollama_plan as planner
from planner_quality import CASES, corpus_digest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
from portal.bundle import bundle

MAX_BODY = 16 * 1024
PANEL = """<div class="panel-title"><h3>Локальный ИИ-планировщик</h3></div>
<p class="help">Только текст задачи отправляется локальной модели. Файлы не передаются. План не запускается автоматически.</p>
<div class="row"><label>Локальная модель<select id="localPlannerModel"><option value="">Выберите модель</option></select></label><button id="localPlannerRefresh" class="secondary">Обновить список</button></div><p id="localPlannerModelsStatus" role="status"></p><details id="localPlannerSetup"><summary>Нет моделей? Как начать</summary><p>1. Установите Ollama для Windows с официального сайта ollama.com/download/windows. 2. В командной строке выполните команду установки выбранной модели. 3. Вернитесь в NEXUS и нажмите «Обновить список».</p><label>Пример команды установки (выполняется вручную)<input id="localPlannerInstallCommand" readonly value="ollama pull qwen3:4b"></label><p class="help">Команда скачивает веса через Ollama; размер и скорость зависят от модели. NEXUS не запускает загрузку автоматически. Если модели уже установлены, проверьте командой ollama list.</p></details><label>Задача для ИИ<textarea id="localPlannerTask" maxlength="8192" placeholder="Например: найди дубликаты и слово договор"></textarea></label>
<div class="row"><button id="localPlannerGenerate" disabled>Сформировать план</button><button id="localPlannerCancel" class="secondary" disabled>Отмена ожидания</button></div>
<p id="localPlannerStatus" role="status"></p><h3>Дополнительная диагностика модели</h3><details id="localPlannerDiagnostics"><summary>Совместимость и оборудование</summary><p id="localPlannerSystemStatus" role="status">Проверка оборудования…</p><p id="localPlannerRuntimeStatus" role="status">Проверка загруженных моделей Ollama…</p><p id="localPlannerModelFit" role="status">Выберите модель для оценки.</p><p class="help">Оценка RAM по размеру файла ориентировочная. NVIDIA VRAM читается через nvidia-smi; Linux может сообщать доступные метрики AMD/Intel через DRM sysfs. Windows D3DKMT может сообщить объём выделенной видеопамяти адаптера, но не текущую занятость. Фактическое выделение VRAM и контекст загруженных моделей доступны через Ollama. Отсутствие телеметрии не означает отсутствие GPU.</p></details><div class="row"><button id="localPlannerBenchmark" class="secondary" disabled>Измерить скорость</button></div><p id="localPlannerBenchmarkStatus" role="status">По нажатию отправляется только фиксированный запрос — не ваша задача и не файлы. Генерация ограничена 96 токенами; возможна временная нагрузка на ПК.</p><p id="localPlannerBenchmarkHistory" role="status">Измерения моделей появятся здесь после тестирования.</p><details><summary>Качество ответов ИИ</summary><p class="help">18 фиксированных задач RU/EN. Проверка не читает файлы и не изменяет план. Возможна длительная нагрузка. Результат относится к выбранному имени модели, без проверки её версии.</p><div class="row"><button id="localPlannerQuality" class="secondary" disabled>Проверить качество</button></div><p id="localPlannerQualityStatus" role="status">Тест ещё не запускался.</p></details>"""

def workspace_html(token):
    html = bundle()
    if html.count('connect-src \'none\'') != 1 or html.count('</body>') != 1:
        raise ValueError("Unexpected portal template")
    marker = '<label>Файлы<input id="auditFiles"'
    if html.count(marker) != 1:
        raise ValueError("Unexpected audit panel")
    quality = json.dumps({"cases": CASES, "corpusSha256": corpus_digest()}, ensure_ascii=True, separators=(",", ":"))
    script = ("const NEXUS_PLANNER_SESSION=" + json.dumps(token) + ";\n"
              + "const NEXUS_QUALITY_CORPUS=" + quality + ";\n"
              + (ROOT / "portal/local_planner.js").read_text(encoding="utf-8"))
    if "</script" in script.lower() or "<!--" in script:
        raise ValueError("Unsafe script delimiter")
    digest = base64.b64encode(hashlib.sha256(script.encode("utf-8")).digest()).decode("ascii")
    # Keep all existing script hashes and add exactly one new hash.
    html = html.replace("connect-src 'none'", "connect-src 'self'").replace("script-src ", "script-src 'sha256-" + digest + "' ", 1)
    html = html.replace(marker, PANEL + marker).replace("</body>", "<script>" + script + "</script></body>")
    return html.encode("utf-8")

class WorkspaceServer(ThreadingHTTPServer):
    daemon_threads = True
    block_on_close = False

    def __init__(self, model, ollama_port=11434, timeout=120, *, generate=planner.generate_plan, discover=planner.list_local_models, benchmark=planner.benchmark_model, diagnose=planner.get_diagnostics, chat=planner.chat_model, pull=planner.pull_model):
        self.token = secrets.token_hex(32)
        self.model = model
        self.ollama_port = ollama_port
        self.model_timeout = timeout
        self.generate = generate
        self.chat = chat
        self.pull = pull
        self.discover = discover
        self.benchmark = benchmark
        self.diagnose = diagnose
        self.inference_slot = threading.BoundedSemaphore(1)
        self.html = workspace_html(self.token)
        super().__init__(("127.0.0.1", 0), WorkspaceHandler)
        self.host = "127.0.0.1:" + str(self.server_port)
        self.origin = "http://" + self.host
        self.page_path = "/session/" + self.token + "/"
        self.url = self.origin + self.page_path

class WorkspaceHandler(BaseHTTPRequestHandler):
    def setup(self):
        super().setup()
        self.connection.settimeout(10)

    def log_message(self, *_):
        # Do not log capability URLs, prompts, model output or file information.
        pass

    def reply(self, status, data, content_type="application/json; charset=utf-8"):
        self.send_response(status)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(data)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("Referrer-Policy", "no-referrer")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("X-Frame-Options", "DENY")
        self.send_header("Cross-Origin-Resource-Policy", "same-origin")
        self.send_header("Connection", "close")
        self.end_headers()
        try:
            self.wfile.write(data)
        except OSError:
            pass

    @staticmethod
    def error_payload(status, message):
        return status, json.dumps({"error":message}, ensure_ascii=False).encode("utf-8")

    def error(self, status, message):
        self.reply(*self.error_payload(status, message))

    def header_is(self, name, value):
        return self.headers.get_all(name) == [value]

    def do_GET(self):
        if not self.header_is("Host", self.server.host) or self.path != self.server.page_path:
            self.error(404, "Not found")
            return
        self.reply(200, self.server.html, "text/html; charset=utf-8")

    def do_POST(self):
        s = self.server
        if not self.header_is("Host", s.host) or self.path not in (s.page_path + "plan", s.page_path + "models", s.page_path + "benchmark", s.page_path + "diagnostics", s.page_path + "chat", s.page_path + "pull"):
            self.error(404, "Not found")
            return
        if not self.header_is("Origin", s.origin) or not self.header_is("X-Nexus-Session", s.token):
            self.error(403, "Invalid local session")
            return
        if not self.header_is("Content-Type", "application/json") or self.headers.get_all("Transfer-Encoding"):
            self.error(415, "Expected JSON")
            return
        lengths = self.headers.get_all("Content-Length", [])
        if len(lengths) != 1 or not lengths[0].isascii() or not lengths[0].isdigit() or len(lengths[0]) > 5:
            self.error(400, "Invalid body length")
            return
        length = int(lengths[0])
        if not 1 <= length <= MAX_BODY:
            self.error(413, "Request too large")
            return
        try:
            raw = self.rfile.read(length)
            if len(raw) != length:
                raise ValueError("Incomplete body")
            obj = planner.strict_json(raw.decode("utf-8"))
            if self.path == s.page_path + "diagnostics":
                if type(obj) is not dict or obj:
                    raise ValueError("Invalid diagnostics request")
                self.model_diagnostics()
                return
            if self.path == s.page_path + "models":
                if type(obj) is not dict or obj:
                    raise ValueError("Invalid discovery request")
                self.model_list()
                return
            is_benchmark = self.path == s.page_path + "benchmark"
            is_chat = self.path == s.page_path + "chat"
            is_pull = self.path == s.page_path + "pull"
            if is_pull:
                if type(obj) is not dict or set(obj) != {"model"} or type(obj["model"]) is not str or obj["model"] not in planner.PULL_CATALOG:
                    raise ValueError("Invalid installation model")
                model = obj["model"]
            elif is_chat:
                if type(obj) is not dict or set(obj) != {"model", "messages"} or not planner.is_local_model_name(obj["model"]):
                    raise ValueError("Invalid chat request")
                model = obj["model"]
                messages = planner.validate_chat_messages(obj["messages"])
            elif is_benchmark:
                if type(obj) is not dict or set(obj) != {"model"}:
                    raise ValueError("Invalid benchmark request")
                model = obj["model"]
                if not planner.is_local_model_name(model):
                    raise ValueError("Invalid model")
                task = None
            else:
                if type(obj) is not dict or set(obj) not in ({"task"}, {"task", "model"}) or type(obj["task"]) is not str:
                    raise ValueError("Invalid request")
                task = obj["task"]
                model = obj.get("model", s.model)
                if not planner.is_local_model_name(model):
                    raise ValueError("Invalid model")
                if not task.strip() or "\0" in task or len(task.encode("utf-8")) > planner.MAX_TASK:
                    raise ValueError("Invalid task")
        except (ValueError, UnicodeError, OSError):
            self.error(400, "Некорректная задача.")
            return
        if not s.inference_slot.acquire(blocking=False):
            self.error(429, "Модель ещё обрабатывает предыдущий запрос.")
            return
        try:
            if is_pull:
                s.pull(model, port=s.ollama_port)
                result = {"model":model,"status":"installed"}
            elif is_chat:
                result = s.chat(messages, model, port=s.ollama_port, timeout=s.model_timeout)
                if type(result) is not dict or not {"text", "truncated"} <= set(result) <= {"text", "truncated", "metrics"} or type(result["text"]) is not str or not result["text"].strip() or len(result["text"].encode("utf-8")) > 32768 or type(result["truncated"]) is not bool:
                    raise ValueError("Invalid chat reply")
                metrics = result.get("metrics")
                # Optional telemetry must never break otherwise valid chat.
                if type(metrics) is not dict or set(metrics) != {"promptTokens", "outputTokens", "promptMs", "generationMs"} or not all(type(metrics[k]) is int and 1 <= metrics[k] <= 1 << 20 for k in ("promptTokens", "outputTokens")) or not all(type(metrics[k]) in (int, float) and 0 <= metrics[k] <= 86400000 for k in ("promptMs", "generationMs")):
                    result = {"text": result["text"], "truncated": result["truncated"]}
            elif is_benchmark:
                result = s.benchmark(model, port=s.ollama_port, timeout=s.model_timeout)
            else:
                plan = s.generate(task, model, port=s.ollama_port, timeout=s.model_timeout)
                plan = planner.normalize_plan(json.dumps(plan, ensure_ascii=False))
                result = {"plan":plan}
            status, payload = 200, json.dumps(result, ensure_ascii=False).encode("utf-8")
        except planner.UnsupportedTask:
            status, payload = self.error_payload(422, "Модель не предложила поддерживаемый план.")
        except (ValueError, OSError) as exc:
            code = 502
            if is_pull:
                message = "Не удалось подтвердить установку. Проверьте Ollama, интернет и свободное место."
            elif is_chat:
                code, message = planner.chat_failure(exc)
            elif is_benchmark:
                message = "Не удалось измерить производительность локальной модели."
            else:
                message = "Не удалось получить корректный план локальной модели."
            status, payload = self.error_payload(code, message)
        finally:
            s.inference_slot.release()
        # A sequential client can submit its next request as soon as the
        # response is visible. Release only after inference and serialization,
        # but before sending headers or body.
        self.reply(status, payload)

    def model_diagnostics(self):
        s = self.server
        if not s.inference_slot.acquire(blocking=False):
            self.error(429, "Модель занята. Повторите после завершения запроса.")
            return
        try:
            result = s.diagnose(port=s.ollama_port, timeout=min(5, s.model_timeout))
            if type(result) is not dict:
                raise ValueError("Invalid diagnostics result")
            names = [item.get("name") for item in result.get("models", []) if isinstance(item, dict)]
            if s.model in names:
                result["preferred"] = s.model
            status, payload = 200, json.dumps(result, ensure_ascii=False).encode("utf-8")
        except (ValueError, OSError):
            status, payload = self.error_payload(503, "Не удалось получить локальную диагностику. Проверьте Ollama.")
        finally:
            s.inference_slot.release()
        self.reply(status, payload)

    def model_list(self):
        s = self.server
        if not s.inference_slot.acquire(blocking=False):
            self.error(429, "Модель занята. Повторите после завершения запроса.")
            return
        try:
            entries = s.discover(port=s.ollama_port, timeout=min(5, s.model_timeout))
            names = [e["name"] for e in entries]
            status, payload = 200, json.dumps({"models":names, "preferred":s.model if s.model in names else None}, ensure_ascii=False).encode("utf-8")
        except (ValueError, OSError):
            status, payload = self.error_payload(503, "Ollama недоступна. Запустите локальный сервер и обновите список.")
        finally:
            s.inference_slot.release()
        self.reply(status, payload)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--model", help="Optional preferred installed model")
    parser.add_argument("--ollama-port", type=int, default=11434)
    parser.add_argument("--timeout", type=int, default=120)
    parser.add_argument("--no-open", action="store_true")
    args = parser.parse_args()
    try:
        if args.model is not None and not planner.is_local_model_name(args.model):
            raise ValueError("Invalid preferred model")
        if not 1 <= args.ollama_port <= 65535 or not 1 <= args.timeout <= 600:
            raise ValueError("Invalid local connection settings")
        with WorkspaceServer(args.model, args.ollama_port, args.timeout) as server:
            print("Local NEXUS workspace (Ctrl+C to stop): " + server.url, flush=True)
            if not args.no_open:
                webbrowser.open(server.url)
            server.serve_forever()
    except KeyboardInterrupt:
        return 0
    except (ValueError, OSError) as exc:
        print("NEXUS workspace: " + str(exc), file=sys.stderr)
        return 2
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
