"""Generate an unexecuted NEXUS audit plan using a local Ollama model."""
import argparse
import csv
import ctypes
import http.client
import io
import json
import os
import platform
import posixpath
import re
import shutil
import subprocess
import sys
import time

SCHEMA = "nexus-audit-plan-v1"
TOOLS = ("duplicates", "integrity", "search")
MAX_REPLY = 256 * 1024
MAX_TASK = 8192
FORMAT = {
    "type": "object", "additionalProperties": False,
    "required": ["schema", "steps"],
    "properties": {
        "schema": {"const": SCHEMA},
        "steps": {"type": "array", "minItems": 0, "maxItems": 3, "items": {
            "oneOf": [
                {"type": "object", "additionalProperties": False,
                 "required": ["tool"], "properties": {"tool": {"enum": ["duplicates", "integrity"]}}},
                {"type": "object", "additionalProperties": False,
                 "required": ["tool", "query", "caseSensitive"], "properties": {
                     "tool": {"const": "search"}, "query": {"type": "string", "minLength": 1, "maxLength": 160},
                     "caseSensitive": {"type": "boolean"}}}
            ]
        }}
    }
}
SYSTEM = (
    "Translate the user's task into a NEXUS read-only audit plan. "
    "Use duplicates for exact duplicate detection, integrity for SHA-256 manifest generation, "
    "search for literal text search. Include only explicitly requested operations. "
    "For unsupported, destructive, ambiguous or mixed supported/unsupported requests, return empty steps. "
    "Copy the entire literal search phrase verbatim from the task, excluding its surrounding quotation marks. Never invent a search phrase or add paths, commands or tools. Search is case-insensitive unless explicitly requested. "
    "Return JSON only. Do not execute anything. Schema: " + json.dumps(FORMAT, separators=(",", ":"))
)

class PlanError(ValueError):
    pass

class UnsupportedTask(PlanError):
    """The model returned an explicit, structurally valid empty plan."""

class EngineHTTPError(PlanError):
    def __init__(self, status):
        self.status = status
        super().__init__("Ollama returned HTTP " + str(status))

class EngineTimeout(PlanError):
    pass

def chat_failure(exc):
    # Never relay exception strings or upstream bodies to the browser.
    status = exc.status if isinstance(exc, EngineHTTPError) else None
    retained = " Черновик остался в поле ввода."
    if isinstance(exc, (EngineTimeout, TimeoutError)) or status in (408, 504):
        return 504, "Модель не успела ответить. Сократите контекст или выберите более быструю модель." + retained
    if status == 429:
        return 429, "Локальный движок занят. Повторите запрос после завершения вычислений." + retained
    if status == 413:
        return 413, "Локальный движок отклонил размер запроса. Сократите текст или включите недавний контекст." + retained
    if status in (400, 422):
        return 502, "Локальный движок отклонил запрос. Проверьте модель и попробуйте сократить контекст." + retained
    if status == 503:
        return 503, "Локальный движок временно недоступен. Проверьте его состояние." + retained
    return 502, "Не удалось получить ответ локальной модели."

def unique_object(pairs):
    out = {}
    for key, value in pairs:
        if key in out:
            raise PlanError("Duplicate JSON key")
        out[key] = value
    return out

def strict_json(text):
    def invalid_constant(_):
        raise PlanError("Invalid JSON constant")
    try:
        return json.loads(text, object_pairs_hook=unique_object, parse_constant=invalid_constant)
    except (ValueError, RecursionError, UnicodeError) as exc:
        raise PlanError("Invalid or ambiguous JSON") from exc

def normalize_plan(text):
    if not isinstance(text, str):
        raise PlanError("Expected text plan")
    try:
        if len(text.encode("utf-8")) > 4096:
            raise PlanError("Plan exceeds 4 KiB")
    except UnicodeError as exc:
        raise PlanError("Invalid Unicode") from exc
    obj = strict_json(text)
    if type(obj) is not dict or set(obj) != {"schema", "steps"} or obj["schema"] != SCHEMA:
        raise PlanError("Invalid plan schema")
    steps = obj["steps"]
    if type(steps) is not list or len(steps) > 3:
        raise PlanError("Invalid number of steps")
    if not steps:
        raise UnsupportedTask("Model returned an explicit empty plan")
    found = {}
    for step in steps:
        if type(step) is not dict or type(step.get("tool")) is not str:
            raise PlanError("Invalid tool")
        tool = step["tool"]
        if tool not in TOOLS or tool in found:
            raise PlanError("Unknown or repeated tool")
        if tool == "search":
            if set(step) != {"tool", "query", "caseSensitive"} or type(step["caseSensitive"]) is not bool:
                raise PlanError("Invalid search fields")
            q = step["query"]
            if type(q) is not str or not q.strip("\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff") or any(c in q for c in "\r\n\0"):
                raise PlanError("Invalid search query")
            try:
                if len(q.encode("utf-16-le")) // 2 > 160:
                    raise PlanError("Search query too long")
            except UnicodeError as exc:
                raise PlanError("Invalid query Unicode") from exc
        elif set(step) != {"tool"}:
            raise PlanError("Unexpected tool fields")
        found[tool] = step
    result = {"schema": SCHEMA, "steps": [found[t] for t in TOOLS if t in found]}
    if len(json.dumps(result, ensure_ascii=False).encode("utf-8")) > 4096:
        raise PlanError("Normalized plan exceeds 4 KiB")
    return result

def local_request(method, path, body=None, *, port=11434, timeout=120):
    # No DNS, proxy discovery, redirects, user-supplied URLs or remote hosts.
    if path not in ("/api/tags", "/api/ps", "/api/chat", "/api/generate", "/api/pull") or method not in ("GET", "POST"):
        raise PlanError("Unsupported endpoint")
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=timeout)
    try:
        payload = None if body is None else json.dumps(body, ensure_ascii=False).encode("utf-8")
        conn.request(method, path, body=payload, headers={"Content-Type": "application/json", "Accept": "application/json"})
        response = conn.getresponse()
        if response.status != 200:
            raise EngineHTTPError(response.status)
        data = response.read(MAX_REPLY + 1)
        if len(data) > MAX_REPLY:
            raise PlanError("Ollama response exceeds limit")
        return strict_json(data.decode("utf-8", errors="strict"))
    except TimeoutError as exc:
        raise EngineTimeout("Local Ollama request timed out") from exc
    except (OSError, http.client.HTTPException, UnicodeError) as exc:
        raise PlanError("Local Ollama request failed") from exc
    finally:
        conn.close()

def is_local_model_name(model):
    return type(model) is str and bool(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.:/-]{0,127}", model)) and "cloud" not in model.lower()

def _remote_field(value):
    # Match the native adapter: only null/absent or an empty string is local.
    # Malformed falsey values must not authorize sending a private prompt.
    return value is not None and (type(value) is not str or value != "")


def _uint64_metric(value):
    return type(value) is int and 0 <= value <= (1 << 64) - 1


def list_local_models(*, port=11434, timeout=120):
    if type(port) is not int or not 1 <= port <= 65535 or not 1 <= timeout <= 600:
        raise PlanError("Invalid local connection settings")
    tags = local_request("GET", "/api/tags", port=port, timeout=timeout)
    entries = tags.get("models") if isinstance(tags, dict) else None
    if not isinstance(entries, list):
        raise PlanError("Invalid installed model list")
    counts = {}
    for entry in entries:
        if isinstance(entry, dict) and type(entry.get("name")) is str:
            name = entry["name"]
            counts[name] = counts.get(name, 0) + 1
    result = []
    for entry in entries:
        if not isinstance(entry, dict):
            continue
        name = entry.get("name")
        if not is_local_model_name(name) or counts[name] != 1 or _remote_field(entry.get("remote_host")) or _remote_field(entry.get("remote_model")):
            continue
        result.append(entry)
    return sorted(result, key=lambda entry: entry["name"])


def parse_nvidia_smi(text):
    """Parse the fixed six-column nvidia-smi CSV query; never infer missing values."""
    rows = []
    try:
        for row in csv.reader(io.StringIO(text), skipinitialspace=True, strict=True):
            if not row or (len(row) == 1 and not row[0].strip()):
                continue
            if len(row) != 6:
                raise PlanError("Invalid NVIDIA telemetry field count")
            name = row[0].strip()
            if not name or len(name) > 256 or any(ord(ch) < 32 for ch in name):
                raise PlanError("Invalid GPU name")
            item = {"vendor":"NVIDIA", "name":name, "driverVersion":row[5].strip(),
                    "memoryKnown":False, "memoryTotalKnown":False, "utilizationKnown":False}
            metrics = []
            for raw in row[1:4]:
                value = raw.strip()
                if value.upper() in ("N/A", "[N/A]"):
                    metrics.append(None)
                    continue
                if not value.isascii() or not value.isdigit():
                    raise PlanError("Invalid NVIDIA memory metric")
                mib = int(value)
                if mib > ((1 << 64) - 1) // (1024 * 1024):
                    raise PlanError("NVIDIA memory metric overflow")
                metrics.append(mib * 1024 * 1024)
            total, free, used = metrics
            if total is not None:
                item.update(memoryTotalBytes=total, memoryTotalKnown=True)
            if all(value is not None for value in metrics):
                if total > 0 and (free > total or used > total):
                    raise PlanError("Inconsistent NVIDIA memory metrics")
                if total > 0:
                    item.update(memoryFreeBytes=free, memoryUsedBytes=used, memoryKnown=True)
            utilization = row[4].strip()
            if utilization.isascii() and utilization.isdigit() and 0 <= int(utilization) <= 100:
                item.update(utilizationPercent=int(utilization), utilizationKnown=True)
            rows.append(item)
    except (csv.Error, ValueError, OverflowError) as exc:
        if isinstance(exc, PlanError):
            raise
        raise PlanError("Invalid NVIDIA telemetry CSV") from exc
    if not rows:
        raise PlanError("No NVIDIA GPUs reported")
    return rows



def classify_display_adapter(name):
    lowered = name.lower()
    if any(token in lowered for token in ("nvidia", "geforce", "quadro", "tesla")):
        return "NVIDIA"
    if any(token in lowered for token in ("amd", "radeon")):
        return "AMD"
    if any(token in lowered for token in ("intel", "arc")):
        return "Intel"
    return "Unknown"


def _windows_d3dkmt_dedicated_video_memory(device_name):
    """Return dedicated video-segment capacity only; never infer current usage."""
    if sys.platform != "win32" or not isinstance(device_name, str):
        return None
    if not device_name or len(device_name) > 31 or any(ord(ch) < 32 for ch in device_name):
        return None
    try:
        class LUID(ctypes.Structure):
            _fields_ = [("LowPart", ctypes.c_uint32), ("HighPart", ctypes.c_int32)]

        class OPENADAPTERFROMGDIDISPLAYNAME(ctypes.Structure):
            _fields_ = [
                ("DeviceName", ctypes.c_wchar * 32),
                ("hAdapter", ctypes.c_uint32),
                ("AdapterLuid", LUID),
                ("VidPnSourceId", ctypes.c_uint32),
            ]

        class SEGMENTSIZEINFO(ctypes.Structure):
            _fields_ = [
                ("DedicatedVideoMemorySize", ctypes.c_uint64),
                ("DedicatedSystemMemorySize", ctypes.c_uint64),
                ("SharedSystemMemorySize", ctypes.c_uint64),
            ]

        class QUERYADAPTERINFO(ctypes.Structure):
            _fields_ = [
                ("hAdapter", ctypes.c_uint32),
                ("Type", ctypes.c_uint32),
                ("pPrivateDriverData", ctypes.c_void_p),
                ("PrivateDriverDataSize", ctypes.c_uint32),
            ]

        class CLOSEADAPTER(ctypes.Structure):
            _fields_ = [("hAdapter", ctypes.c_uint32)]

        gdi32 = ctypes.windll.gdi32
        open_adapter = gdi32.D3DKMTOpenAdapterFromGdiDisplayName
        query_adapter = gdi32.D3DKMTQueryAdapterInfo
        close_adapter = gdi32.D3DKMTCloseAdapter
        open_adapter.argtypes = [ctypes.POINTER(OPENADAPTERFROMGDIDISPLAYNAME)]
        open_adapter.restype = ctypes.c_int32
        query_adapter.argtypes = [ctypes.POINTER(QUERYADAPTERINFO)]
        query_adapter.restype = ctypes.c_int32
        close_adapter.argtypes = [ctypes.POINTER(CLOSEADAPTER)]
        close_adapter.restype = ctypes.c_int32

        opened = OPENADAPTERFROMGDIDISPLAYNAME()
        opened.DeviceName = device_name
        if int(open_adapter(ctypes.byref(opened))) != 0 or not opened.hAdapter:
            return None
        try:
            segments = SEGMENTSIZEINFO()
            query = QUERYADAPTERINFO()
            query.hAdapter = opened.hAdapter
            query.Type = 3  # KMTQAITYPE_GETSEGMENTSIZE
            query.pPrivateDriverData = ctypes.cast(ctypes.byref(segments), ctypes.c_void_p)
            query.PrivateDriverDataSize = ctypes.sizeof(segments)
            if int(query_adapter(ctypes.byref(query))) != 0:
                return None
            return int(segments.DedicatedVideoMemorySize)
        finally:
            closed = CLOSEADAPTER()
            closed.hAdapter = opened.hAdapter
            close_adapter(ctypes.byref(closed))
    except (AttributeError, OSError, TypeError, ValueError, OverflowError, ctypes.ArgumentError):
        return None


def windows_display_adapter_info(name, state_flags=0, device_name=None):
    name = name.strip() if isinstance(name, str) else ""
    if not name or len(name) > 256 or any(ord(ch) < 32 for ch in name) or state_flags & 0x8:
        return None
    lowered = name.lower()
    if any(token in lowered for token in ("remote display", "indirect display", "mirroring", "basic render driver")):
        return None
    item = {"vendor":classify_display_adapter(name), "name":name,
            "memoryKnown":False, "memoryTotalKnown":False, "utilizationKnown":False}
    if device_name is not None:
        total = _windows_d3dkmt_dedicated_video_memory(device_name)
        if total is not None:
            item.update(memoryTotalBytes=total, memoryTotalKnown=True)
    return item


def detect_windows_display_adapters():
    if sys.platform != "win32":
        return []
    class DISPLAY_DEVICEW(ctypes.Structure):
        _fields_ = [
            ("cb", ctypes.c_ulong), ("DeviceName", ctypes.c_wchar * 32),
            ("DeviceString", ctypes.c_wchar * 128), ("StateFlags", ctypes.c_ulong),
            ("DeviceID", ctypes.c_wchar * 128), ("DeviceKey", ctypes.c_wchar * 128),
        ]
    try:
        enum = ctypes.windll.user32.EnumDisplayDevicesW
        enum.argtypes = [ctypes.c_wchar_p, ctypes.c_uint, ctypes.POINTER(DISPLAY_DEVICEW), ctypes.c_uint]
        enum.restype = ctypes.c_int
        result, seen = [], set()
        for index in range(32):
            device = DISPLAY_DEVICEW()
            device.cb = ctypes.sizeof(device)
            if not enum(None, index, ctypes.byref(device), 0):
                break
            item = windows_display_adapter_info(device.DeviceString, int(device.StateFlags), device.DeviceName)
            if item is None:
                continue
            key = item["name"].casefold()
            if key in seen:
                continue
            seen.add(key)
            result.append(item)
        return result
    except (AttributeError, OSError, TypeError, ValueError):
        return []



def _sysfs_text(path):
    try:
        with open(path, "r", encoding="ascii", errors="strict") as source:
            value = source.read(256).strip()
        return value if value and len(value) <= 256 else None
    except (OSError, UnicodeError):
        return None


def _sysfs_hex(path):
    raw = _sysfs_text(path)
    if not raw:
        return None
    if raw.lower().startswith("0x"):
        raw = raw[2:]
    if not raw or len(raw) > 4:
        return None
    try:
        value = int(raw, 16)
        return value if 0 <= value <= 0xFFFF else None
    except ValueError:
        return None


def _sysfs_uint(path):
    raw = _sysfs_text(path)
    if raw is None or not raw.isascii() or not raw.isdigit():
        return None
    try:
        value = int(raw)
        return value if value <= (1 << 64) - 1 else None
    except ValueError:
        return None


def _linux_vendor_name(vendor_id):
    return {0x10DE:"NVIDIA", 0x1002:"AMD", 0x8086:"Intel"}.get(vendor_id, "Unknown")


def read_linux_drm_adapters(root="/sys/class/drm"):
    """Read only fixed DRM sysfs attributes; absent or contradictory metrics stay unknown."""
    if type(root) is not str or not root or len(root) > 1024:
        return []
    try:
        names = sorted(name for name in os.listdir(root)
                       if name.startswith("card") and name[4:].isdigit())[:32]
    except OSError:
        return []
    result, seen = [], set()
    for card in names:
        device_path = os.path.join(root, card, "device")
        vendor_id = _sysfs_hex(os.path.join(device_path, "vendor"))
        device_id = _sysfs_hex(os.path.join(device_path, "device"))
        if vendor_id is None or device_id is None:
            continue
        identity = os.path.realpath(device_path)
        if identity in seen:
            continue
        seen.add(identity)
        vendor = _linux_vendor_name(vendor_id)
        name = None
        for candidate in ("product_name", "label"):
            value = _sysfs_text(os.path.join(device_path, candidate))
            if value and not any(ord(ch) < 32 for ch in value):
                name = value
                break
        if not name:
            name = (f"{vendor} GPU" if vendor != "Unknown" else "GPU") + f" (PCI {vendor_id:04x}:{device_id:04x})"
        item = {"vendor":vendor, "name":name, "memoryKnown":False, "memoryTotalKnown":False, "utilizationKnown":False}
        total = _sysfs_uint(os.path.join(device_path, "mem_info_vram_total"))
        used = _sysfs_uint(os.path.join(device_path, "mem_info_vram_used"))
        if total is not None:
            item.update(memoryTotalBytes=total, memoryTotalKnown=True)
        if total is not None and used is not None and total > 0 and used <= total:
            item.update(memoryUsedBytes=used, memoryFreeBytes=total-used, memoryKnown=True)
        busy = _sysfs_uint(os.path.join(device_path, "gpu_busy_percent"))
        if busy is not None and busy <= 100:
            item.update(utilizationPercent=busy, utilizationKnown=True)
        result.append(item)
    return result


def detect_platform_display_adapters():
    if sys.platform == "win32":
        return detect_windows_display_adapters()
    if sys.platform == "linux":
        return read_linux_drm_adapters()
    return []


def detect_gpus():
    adapters = detect_platform_display_adapters()
    has_capacity = any(item.get("memoryTotalKnown") is True for item in adapters)
    has_additional_capacity = any(item.get("vendor") != "NVIDIA" and item.get("memoryTotalKnown") is True
                                  for item in adapters)
    capacity_source = "Windows D3DKMT" if sys.platform == "win32" else "Linux DRM"
    executable = shutil.which("nvidia-smi")
    if not executable:
        if adapters and has_capacity:
            return adapters, "detected", f"Для адаптеров, где драйвер поддерживает запрос, размер выделенной видеопамяти получен через {capacity_source}; текущая занятость показана только при наличии метрик драйвера."
        if adapters:
            return adapters, "detected", "Адаптеры обнаружены через системный интерфейс; VRAM и загрузка показаны только при наличии метрик драйвера."
        return [], "unsupported", "Телеметрия NVIDIA недоступна; это не означает, что GPU отсутствует."
    try:
        result = subprocess.run(
            [executable, "--query-gpu=name,memory.total,memory.free,memory.used,utilization.gpu,driver_version",
             "--format=csv,noheader,nounits"],
            capture_output=True, text=True, encoding="utf-8", errors="replace",
            timeout=2, check=False,
        )
        if result.returncode == 0:
            nvidia = parse_nvidia_smi(result.stdout)
            combined = list(nvidia)
            combined.extend(item for item in adapters if item.get("vendor") != "NVIDIA")
            if len(combined) > len(nvidia):
                if has_additional_capacity:
                    return combined, "detected", f"NVIDIA измеряется через nvidia-smi; выделенная память дополнительных адаптеров получена через {capacity_source}, текущая занятость для них неизвестна."
                return combined, "detected", "NVIDIA измеряется через nvidia-smi; дополнительные адаптеры прочитаны из системного интерфейса."
            return combined, "detected", "Данные GPU получены локально через nvidia-smi."
        if adapters and has_capacity:
            return adapters, "detected", f"nvidia-smi недоступен; для адаптеров, где драйвер поддерживает запрос, размер выделенной видеопамяти получен через {capacity_source}, текущая занятость неизвестна."
        if adapters:
            return adapters, "detected", "nvidia-smi недоступен; адаптеры обнаружены через системный интерфейс без догадок о VRAM."
        return [], "unavailable", "nvidia-smi найден, но не смог прочитать GPU."
    except (OSError, subprocess.TimeoutExpired, PlanError):
        if adapters and has_capacity:
            return adapters, "detected", f"nvidia-smi недоступен; размер выделенной видеопамяти получен через {capacity_source}, текущая занятость неизвестна."
        if adapters:
            return adapters, "detected", "nvidia-smi недоступен; адаптеры обнаружены через системный интерфейс без догадок о VRAM."
        return [], "unavailable", "Не удалось получить достоверные данные GPU через nvidia-smi."

def _memory_uint(value):
    if not re.fullmatch(r"[0-9]{1,20}", value):
        raise ValueError("Invalid memory counter")
    number = int(value)
    if number > (1 << 64) - 1:
        raise ValueError("Memory counter overflow")
    return number


def _host_memory(raw):
    values = {}
    for line in raw.split("\n"):
        fields = line.split()
        if not fields or fields[0] not in ("MemTotal:", "MemAvailable:"):
            continue
        if len(fields) != 3 or fields[2] != "kB" or fields[0] in values:
            raise ValueError("Invalid host memory telemetry")
        value = _memory_uint(fields[1]) * 1024
        if value > (1 << 64) - 1:
            raise ValueError("Memory counter overflow")
        values[fields[0]] = value
    total, available = values["MemTotal:"], values["MemAvailable:"]
    if not 0 <= available <= total or total == 0:
        raise ValueError("Invalid host memory budget")
    return total, available


def _canonical_cgroup_path(path):
    return path.startswith("/") and not path.startswith("//") and posixpath.normpath(path) == path


def _mount_unescape(path):
    # Single pass: an escaped backslash must not introduce a new escape.
    return re.sub(r"\\(?:040|011|012|134)", lambda m: chr(int(m.group()[1:], 8)), path)


def _cgroup_memory(total, available, membership, mounts, read):
    group = None
    for line in membership.split("\n"):
        fields = line.split(":", 2)
        if len(fields) != 3:
            continue
        if fields[0] == "0" and fields[1] == "":
            if group is not None or not _canonical_cgroup_path(fields[2]):
                raise ValueError("Invalid cgroup membership")
            group = fields[2]
        if "memory" in fields[1].split(","):
            raise ValueError("Legacy cgroup memory controller unavailable")
    if group is None:
        return total, available
    selected = None
    for line in mounts.split("\n"):
        sides = line.split(" - ", 1)
        if len(sides) != 2:
            continue
        fields, fs = sides[0].split(), sides[1].split()
        if len(fields) < 6 or not fs or fs[0] != "cgroup2":
            continue
        root, mount = _mount_unescape(fields[3]), _mount_unescape(fields[4])
        if not _canonical_cgroup_path(root) or not _canonical_cgroup_path(mount):
            continue
        relative = posixpath.relpath(group, root)
        if relative == ".." or relative.startswith("../"):
            continue
        if selected is None or len(root) < len(selected[0]):
            selected = root, mount, relative
    if selected is None:
        raise ValueError("No visible cgroup mount")
    _, mount, relative = selected
    directory = posixpath.normpath(posixpath.join(mount, relative))
    while True:
        try:
            raw = read(posixpath.join(directory, "memory.max")).strip()
        except FileNotFoundError:
            raw = "max"  # No memory controller at this visible ancestor.
        if raw != "max":
            limit = _memory_uint(raw)
            if limit == 0:
                raise ValueError("Invalid cgroup limit")
            used = _memory_uint(read(posixpath.join(directory, "memory.current")).strip())
            total = min(total, limit)
            available = min(available, max(0, limit - used))
        if directory == mount:
            return total, available
        directory = posixpath.dirname(directory)


def _linux_memory(read=None):
    if read is None:
        def read(path):
            with open(path, "r", encoding="utf-8", errors="surrogateescape") as source:
                return source.read()
    try:
        total, available = _host_memory(read("/proc/meminfo"))
        total, available = _cgroup_memory(total, available, read("/proc/self/cgroup"), read("/proc/self/mountinfo"), read)
        return total, available, True
    except (OSError, ValueError, KeyError, OverflowError):
        return 0, 0, False


def _physical_memory():
    try:
        if sys.platform == "win32":
            class MEMORYSTATUSEX(ctypes.Structure):
                _fields_ = [
                    ("dwLength", ctypes.c_ulong), ("dwMemoryLoad", ctypes.c_ulong),
                    ("ullTotalPhys", ctypes.c_ulonglong), ("ullAvailPhys", ctypes.c_ulonglong),
                    ("ullTotalPageFile", ctypes.c_ulonglong), ("ullAvailPageFile", ctypes.c_ulonglong),
                    ("ullTotalVirtual", ctypes.c_ulonglong), ("ullAvailVirtual", ctypes.c_ulonglong),
                    ("ullAvailExtendedVirtual", ctypes.c_ulonglong),
                ]
            status = MEMORYSTATUSEX()
            status.dwLength = ctypes.sizeof(status)
            if ctypes.windll.kernel32.GlobalMemoryStatusEx(ctypes.byref(status)):
                total, available = int(status.ullTotalPhys), int(status.ullAvailPhys)
                if total > 0 and 0 <= available <= total:
                    return total, available, True
        elif sys.platform == "linux":
            return _linux_memory()
        elif hasattr(os, "sysconf"):
            page_size = os.sysconf("SC_PAGE_SIZE")
            total_pages = os.sysconf("SC_PHYS_PAGES")
            available_pages = os.sysconf("SC_AVPHYS_PAGES")
            total, available = page_size * total_pages, page_size * available_pages
            if total > 0 and 0 <= available <= total:
                return total, available, True
    except (OSError, ValueError, KeyError, AttributeError, OverflowError):
        pass
    return 0, 0, False


def _runtime_models(*, port=11434, timeout=5):
    reply = local_request("GET", "/api/ps", port=port, timeout=timeout)
    entries = reply.get("models") if isinstance(reply, dict) else None
    if not isinstance(entries, list):
        raise PlanError("Invalid Ollama runtime model list")
    counts = {}
    records = {}
    for entry in entries:
        if not isinstance(entry, dict):
            continue
        name = entry.get("name")
        if not is_local_model_name(name):
            continue
        counts[name] = counts.get(name, 0) + 1
        if _remote_field(entry.get("remote_host")) or _remote_field(entry.get("remote_model")):
            continue
        records[name] = entry
    result = []
    for name, count in counts.items():
        if count != 1 or name not in records:
            continue
        raw = records[name]
        item = {"name":name, "sizeKnown":_uint64_metric(raw.get("size")),
                "vramKnown":_uint64_metric(raw.get("size_vram")),
                "contextKnown":_uint64_metric(raw.get("context_length")) and raw["context_length"] > 0}
        if item["sizeKnown"]:
            item["sizeBytes"] = raw["size"]
        if item["vramKnown"]:
            item["vramBytes"] = raw["size_vram"]
        if item["contextKnown"]:
            item["contextLength"] = raw["context_length"]
        result.append(item)
    return sorted(result, key=lambda item:item["name"])


def get_diagnostics(*, port=11434, timeout=5):
    """Return local hardware, installed-model and read-only Ollama runtime telemetry."""
    if type(port) is not int or not 1 <= port <= 65535 or type(timeout) is not int or not 1 <= timeout <= 600:
        raise PlanError("Invalid local connection settings")
    request_timeout = min(timeout, 3)
    installed = list_local_models(port=port, timeout=request_timeout)
    total, available, memory_known = _physical_memory()
    gpus, gpu_status, gpu_note = detect_gpus()
    system = {
        "os":platform.system().lower(), "arch":platform.machine(),
        "cpuThreads":os.cpu_count() or 1,
        "memoryTotalBytes":total, "memoryAvailableBytes":available, "memoryKnown":memory_known,
        "gpus":gpus, "gpuStatus":gpu_status, "gpuStatusNote":gpu_note,
    }
    if sys.platform == "linux":
        system["memoryNote"] = "RAM: оценка учитывает видимые лимиты cgroup v2 процесса NEXUS. Файловый кэш входит в использованную память. Скрытые ограничения и cgroup v1 не измеряются; отдельный Ollama может иметь другие лимиты."
    models = []
    for raw in installed:
        details = raw.get("details") if isinstance(raw.get("details"), dict) else {}
        size = raw["size"] if _uint64_metric(raw.get("size")) else 0
        fit = "unknown"
        if memory_known and size > 0:
            fit = "headroom" if size <= available // 2 else (
                "tight" if size <= available // 4 * 3 + available % 4 * 3 // 4 else "pressure")
        models.append({
            "name":raw["name"], "sizeBytes":size,
            "parameterSize":details["parameter_size"] if type(details.get("parameter_size")) is str else "",
            "quantization":details["quantization_level"] if type(details.get("quantization_level")) is str else "", "fit":fit,
        })
    runtime_known = True
    runtime_note = ""
    try:
        running = _runtime_models(port=port, timeout=request_timeout)
    except PlanError:
        running, runtime_known = [], False
        runtime_note = "Не удалось получить состояние загруженных моделей Ollama; фактическое использование VRAM пока неизвестно."
    return {
        "system":system, "models":models, "runtimeModels":running,
        "runtimeModelsKnown":runtime_known, "runtimeNote":runtime_note,
        "note":"Оценка RAM по размеру файла остаётся ориентировочной. GPU-память и контекст показываются как фактические данные Ollama только для уже загруженных моделей.",
    }


def check_local_model(model, *, port=11434, timeout=120):
    if not is_local_model_name(model):
        raise PlanError("Choose an explicit installed non-cloud model")
    matches = [m for m in list_local_models(port=port, timeout=timeout) if m["name"] == model]
    if len(matches) != 1:
        raise PlanError("Model not installed locally or marked remote")
    return matches[0]

# Match only simple quoted commands; preserve ordinary substring grounding for complex tasks.
QUOTED_SEARCH = re.compile(
    r"""[ \t]*(?:найди(?:[ \t]+(?:буквальную[ \t]+фразу|буквальный[ \t]+текст|фразу|слово|текст))?|find|search(?:[ \t]+(?:for(?:[ \t]+the[ \t]+literal[ \t]+phrase)?|literally(?:[ \t]+for)?))?)[ \t]+(?:«([^«»\r\n]+)»|“([^“”\r\n]+)”|"([^"\r\n]+)"|'([^'\r\n]+)'|‘([^‘’\r\n]+)’)(?:[ \t]+(?:(с[ \t]+уч[её]том[ \t]+регистра|with[ \t]+case[ \t]+sensitivity|case-sensitive)|без[ \t]+уч[её]та[ \t]+регистра|case-insensitive))?[ \t]*[.!?]?[ \t]*""",
    re.IGNORECASE,
)

def validate_task_plan(task, plan):
    # Enforce exact intent only for commands matching the narrow whole-task grammar.
    match = QUOTED_SEARCH.fullmatch(task)
    if match:
        phrase = next(value for value in match.groups()[:5] if value is not None)
        steps = plan["steps"]
        if len(steps) != 1 or steps[0]["tool"] != "search" or steps[0]["query"] != phrase:
            raise PlanError("Search phrase must appear verbatim in the task and be the only requested operation")
        if steps[0]["caseSensitive"] != (match.group(6) is not None):
            raise PlanError("Search case sensitivity does not match the task")
    for step in plan["steps"]:
        if step["tool"] == "search" and step["query"] not in task:
            raise PlanError("Search phrase must appear verbatim in the task")

REPAIR_PROMPT = (
    "The previous reply did not satisfy the plan schema or literal search grounding. "
    "Try once more using only the original task. Copy the complete search text exactly, excluding surrounding quotation marks. Match the requested case sensitivity and do not add unrequested steps. "
    "Return an empty steps array if the task is unsupported or ambiguous. Return only the required JSON."
)

def generate_plan(task, model, *, port=11434, timeout=120):
    if type(task) is not str or not task.strip() or "\0" in task or len(task.encode("utf-8")) > MAX_TASK:
        raise PlanError("Task must contain 1–8192 UTF-8 bytes")
    check_local_model(model, port=port, timeout=timeout)
    deadline = time.monotonic() + timeout
    for attempt in range(2):
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            raise PlanError("Local planner timeout exhausted")
        prompt = SYSTEM + (" " + REPAIR_PROMPT if attempt else "")
        reply = local_request("POST", "/api/chat", {
            "model": model, "stream": False, "format": FORMAT,
            "messages": [{"role": "system", "content": prompt}, {"role": "user", "content": task}],
            "options": {"temperature": 0, "num_predict": 1024}
        }, port=port, timeout=remaining)
        if not isinstance(reply, dict) or reply.get("done") is not True or reply.get("done_reason") not in (None, "stop"):
            raise PlanError("Incomplete model response")
        message = reply.get("message")
        if not isinstance(message, dict) or message.get("role") != "assistant":
            raise PlanError("Unexpected model response")
        calls = message.get("tool_calls")
        if calls is not None and (not isinstance(calls, list) or calls):
            raise PlanError("Unexpected model response")
        text = message.get("content")
        if not isinstance(text, str):
            raise PlanError("Missing plan text")
        try:
            plan = normalize_plan(text)
            validate_task_plan(task, plan)
            return plan
        except UnsupportedTask:
            raise
        except PlanError:
            if attempt or time.monotonic() >= deadline:
                raise
    raise PlanError("Invalid audit plan")


PULL_CATALOG = frozenset(("qwen3:0.6b", "qwen3:1.7b", "qwen3:4b", "qwen3:8b"))
PULL_TIMEOUT = 1800

def pull_model(model, *, port=11434):
    if type(model) is not str or model not in PULL_CATALOG:
        raise PlanError("Model not in installation catalog")
    if any(x["name"] == model for x in list_local_models(port=port, timeout=5)):
        return
    reply = local_request("POST", "/api/pull", {"model": model, "stream": False}, port=port, timeout=PULL_TIMEOUT)
    if type(reply) is not dict or reply.get("status") != "success" or reply.get("error") is not None:
        raise PlanError("Model installation not confirmed")
    if not any(x["name"] == model for x in list_local_models(port=port, timeout=5)):
        raise PlanError("Model not found after installation")


def validate_chat_messages(messages):
    if type(messages) is not list or not 1 <= len(messages) <= 15 or len(messages) % 2 != 1:
        raise PlanError("Invalid conversation length")
    total = 0
    for i, item in enumerate(messages):
        if type(item) is not dict or set(item) != {"role", "content"} or item["role"] != ("assistant" if i % 2 else "user"):
            raise PlanError("Invalid chat message")
        text = item["content"]
        if type(text) is not str or not text.strip() or "\0" in text or "\ufffd" in text:
            raise PlanError("Invalid chat content")
        total += len(text.encode("utf-8"))
        if total > 8192:
            raise PlanError("Conversation exceeds 8192 bytes")
    return messages


def ollama_chat_metrics(reply):
    def bounded_int(key, lower, upper):
        value = reply.get(key)
        return value if type(value) is int and lower <= value <= upper else None
    prompt = bounded_int("prompt_eval_count", 1, 1 << 20)
    output = bounded_int("eval_count", 1, 1 << 20)
    prompt_ns = bounded_int("prompt_eval_duration", 0, 86400000000000)
    output_ns = bounded_int("eval_duration", 0, 86400000000000)
    if None in (prompt, output, prompt_ns, output_ns):
        return None
    return {"promptTokens":prompt, "outputTokens":output,
            "promptMs":prompt_ns / 1000000, "generationMs":output_ns / 1000000}


def chat_model(messages, model, *, port=11434, timeout=120):
    validate_chat_messages(messages)
    deadline = time.monotonic() + timeout
    check_local_model(model, port=port, timeout=timeout)
    remaining = deadline - time.monotonic()
    if remaining <= 0:
        raise EngineTimeout("Chat timeout exhausted")
    reply = local_request("POST", "/api/chat", {
        "model": model, "stream": False, "messages": messages,
        "options": {"num_predict": 1024},
    }, port=port, timeout=remaining)
    if type(reply) is not dict or reply.get("done") is not True or reply.get("done_reason") not in (None, "stop", "length"):
        raise PlanError("Incomplete chat response")
    message = reply.get("message")
    if type(message) is not dict or message.get("role") != "assistant":
        raise PlanError("Invalid chat message")
    calls = message.get("tool_calls")
    if calls is not None and (type(calls) is not list or calls):
        raise PlanError("Unexpected tool calls")
    text = message.get("content")
    if type(text) is not str or not text.strip() or "\0" in text or "\ufffd" in text or len(text.encode("utf-8")) > 32768:
        raise PlanError("Invalid chat text")
    result = {"text": text, "truncated": reply.get("done_reason") == "length"}
    metrics = ollama_chat_metrics(reply)
    if metrics is not None:
        result["metrics"] = metrics
    return result


def benchmark_model(model, *, port=11434, timeout=120):
    """Run a bounded, user-triggered local inference sample and return Ollama timings."""
    check_local_model(model, port=port, timeout=timeout)
    reply = local_request("POST", "/api/generate", {
        "model": model,
        "prompt": (
            "Write a concise, coherent paragraph explaining why reliable software "
            "testing matters. Continue until you have produced a useful paragraph. "
            "Do not include a heading."
        ),
        "stream": False,
        "keep_alive": "5m",
        "options": {"temperature": 0, "seed": 42, "num_predict": 96},
    }, port=port, timeout=timeout)
    if type(reply) is not dict or reply.get("done") is not True:
        raise PlanError("Incomplete benchmark response")

    def metric(name):
        value = reply.get(name)
        if type(value) is not int or value < 0:
            raise PlanError("Missing or invalid benchmark metric: " + name)
        return value

    total_ns = metric("total_duration")
    load_ns = metric("load_duration")
    prompt_tokens = metric("prompt_eval_count")
    prompt_ns = metric("prompt_eval_duration")
    output_tokens = metric("eval_count")
    output_ns = metric("eval_duration")
    if total_ns <= 0 or output_ns <= 0 or output_tokens < 8:
        raise PlanError("Benchmark produced too few tokens for a useful speed estimate")
    return {
        "model": model,
        "totalDurationMs": round(total_ns / 1_000_000, 2),
        "loadDurationMs": round(load_ns / 1_000_000, 2),
        "promptTokens": prompt_tokens,
        "promptEvalDurationMs": round(prompt_ns / 1_000_000, 2),
        "outputTokens": output_tokens,
        "generationDurationMs": round(output_ns / 1_000_000, 2),
        "tokensPerSecond": round(output_tokens * 1_000_000_000 / output_ns, 2),
        "note": "Один локальный запуск до 96 токенов; скорость зависит от прогрева, нагрузки и настроек модели.",
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--model", required=True, help="Exact name from ollama list")
    parser.add_argument("--port", type=int, default=11434)
    parser.add_argument("--timeout", type=int, default=120)
    parser.add_argument("--benchmark", action="store_true", help="Run a bounded local inference speed test")
    args = parser.parse_args()
    try:
        if args.benchmark:
            result = benchmark_model(args.model, port=args.port, timeout=args.timeout)
        else:
            task = sys.stdin.buffer.read(MAX_TASK + 1)
            if len(task) > MAX_TASK:
                raise PlanError("Task exceeds 8192 bytes")
            result = generate_plan(task.decode("utf-8", errors="strict"), args.model, port=args.port, timeout=args.timeout)
        sys.stdout.buffer.write((json.dumps(result, ensure_ascii=False, indent=2) + "\n").encode("utf-8"))
    except (PlanError, UnicodeError) as exc:
        print("NEXUS planner: " + str(exc), file=sys.stderr)
        return 2
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
