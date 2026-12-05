"""Build the separate, offline PDF experiment from a pinned npm tarball.

No dependency installation or arbitrary archive extraction. The regular bundle
remains unchanged and has no PDF.js runtime dependency.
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

def build(archive):
    with tarfile.open(archive, "r:gz") as tar:
        def read(name, limit):
            member = tar.getmember("package/" + name)
            if not member.isfile() or not 0 < member.size <= limit:
                raise ValueError("Invalid npm member: " + name)
            return tar.extractfile(member).read()
        metadata = json.loads(read("package.json", 65536))
        if metadata["name"] != "pdfjs-dist" or metadata["version"] != VERSION:
            raise ValueError("Unexpected PDF.js package/version")
        main = read("legacy/build/pdf.min.mjs", 4 * 1024 * 1024)
        worker = read("legacy/build/pdf.worker.min.mjs", 8 * 1024 * 1024)
        license_text = read("LICENSE", 65536).decode("utf-8")
    script = (
        "const NEXUS_PDF_MAIN=" + json.dumps(base64.b64encode(main).decode()) + ";\n"
        "const NEXUS_PDF_WORKER=" + json.dumps(base64.b64encode(worker).decode()) + ";\n"
        + (ROOT / "portal/pdf_reader_experiment.js").read_text(encoding="utf-8")
    )
    if re.search(r"</?script|<!--", script, re.I):
        raise ValueError("Unsafe inline script")
    digest = base64.b64encode(hashlib.sha256(script.encode()).digest()).decode()
    source = bundle()
    source = source.replace("script-src ", "worker-src blob:; script-src blob: 'sha256-" + digest + "' ", 1)
    source = source.replace("PDF пока не поддерживается.", "PDF (эксперимент): только текстовый слой, без OCR; до 100 страниц.")
    source = source.replace('.log,.docx"', '.log,.docx,.pdf"')
    source = source.replace("Без аккаунта, сетевых запросов и сторонних библиотек.", "Без аккаунта и сетевых запросов. PDF.js " + VERSION + " (эксперимент).")
    notice = "<details><summary>PDF.js — лицензия Apache 2.0</summary><pre>" + html.escape(license_text) + "</pre></details>"
    source = source.replace("</footer>", notice + "</footer>", 1)
    source = source.replace("</body>", "<script>" + script + "</script></body>", 1)
    return source

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("--output", type=Path, default=ROOT / "dist/NEXUS-PDF-experiment.html")
    args = parser.parse_args()
    output = build(args.archive)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_bytes(output.encode("utf-8"))
