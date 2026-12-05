"""Build the separate same-origin PDF experiment from a pinned npm tarball.

No arbitrary archive extraction, runtime CDN or change to the portable portal.
"""
import argparse
import base64
import hashlib
import html
import json
from pathlib import Path
import re
import tarfile
from bundle import bundle, ROOT

VERSION = "6.5.438"

def build(archive, output):
    with tarfile.open(archive, "r:gz") as tar:
        def read(name, limit):
            member = tar.getmember("package/" + name)
            if not member.isfile() or not 0 < member.size <= limit:
                raise ValueError("Invalid npm member: " + name)
            with tar.extractfile(member) as stream:
                return stream.read()
        metadata = json.loads(read("package.json", 65536))
        if metadata["name"] != "pdfjs-dist" or metadata["version"] != VERSION:
            raise ValueError("Unexpected PDF.js package/version")
        main = read("build/pdf.min.mjs", 4 * 1024 * 1024)
        worker = read("build/pdf.worker.min.mjs", 8 * 1024 * 1024)
        license_bytes = read("LICENSE", 65536)
    script = (ROOT / "portal/pdf_reader_experiment.js").read_text(encoding="utf-8")
    if re.search(r"</?script|<!--", script, re.I):
        raise ValueError("Unsafe inline script")
    digest = base64.b64encode(hashlib.sha256(script.encode()).digest()).decode()
    source = bundle()
    for anchor in ("script-src ", "</body>", "</footer>", ".log,.docx\""):
        if source.count(anchor) != 1:
            raise ValueError("Unexpected bundle anchor: " + anchor)
    if source.count("worker-src blob:;") != 1:
        raise ValueError("Unexpected worker CSP")
    source = source.replace("worker-src blob:;", "worker-src 'self' blob:;", 1)
    source = source.replace("script-src ", "script-src 'self' 'sha256-" + digest + "' ", 1)
    source = source.replace("PDF пока не поддерживается.", "PDF (эксперимент): только текстовый слой, без OCR; до 100 страниц.")
    source = source.replace('.log,.docx"', '.log,.docx,.pdf"')
    source = source.replace("Без аккаунта, сетевых запросов и сторонних библиотек.", "Без аккаунта и внешних сетевых запросов. PDF.js " + VERSION + " (эксперимент).")
    notice = "<details><summary>PDF.js — лицензия Apache 2.0</summary><pre>" + html.escape(license_bytes.decode("utf-8")) + "</pre></details>"
    source = source.replace("</footer>", notice + "</footer>", 1)
    source = source.replace("</body>", "<script>" + script + "</script></body>", 1)
    output.mkdir(parents=True, exist_ok=True)
    (output / "index.html").write_bytes(source.encode("utf-8"))
    (output / "pdf.mjs").write_bytes(main)
    (output / "pdf.worker.mjs").write_bytes(worker)
    (output / "LICENSE.txt").write_bytes(license_bytes)

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("--output", type=Path, default=ROOT / "dist/pdf-workspace")
    args = parser.parse_args()
    build(args.archive, args.output)
