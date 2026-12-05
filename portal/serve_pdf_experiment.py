"""Serve only the generated PDF workspace on a random loopback port.

Requires Python 3; no upload, arbitrary file paths, directory listings or API.
For experimental use only. Close the terminal to stop the server.
"""
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
import threading
import webbrowser

ROOT = Path(__file__).resolve().parents[1]
ASSETS = {
    "/": ("index.html", "text/html; charset=utf-8", 2 << 20),
    "/pdf.mjs": ("pdf.mjs", "text/javascript; charset=utf-8", 4 << 20),
    "/pdf.worker.mjs": ("pdf.worker.mjs", "text/javascript; charset=utf-8", 8 << 20),
    "/LICENSE.txt": ("LICENSE.txt", "text/plain; charset=utf-8", 65536),
}

@contextmanager
def serve(folder):
    folder = Path(folder).resolve()
    data = {}
    for url, (name, mime, limit) in ASSETS.items():
        path = folder / name
        if not path.is_file() or path.is_symlink() or path.stat().st_size > limit:
            raise ValueError("Invalid asset: " + name)
        data[url] = (path.read_bytes(), mime)
    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *_):
            pass
        def do_GET(self):
            if self.headers.get("Host") != self.server.expected_host:
                self.send_error(403)
                return
            if self.path not in data:
                self.send_error(404)
                return
            body, mime = data[self.path]
            self.send_response(200)
            self.send_header("Content-Type", mime)
            self.send_header("Content-Length", str(len(body)))
            self.send_header("Cache-Control", "no-store")
            self.send_header("X-Content-Type-Options", "nosniff")
            self.send_header("X-Frame-Options", "DENY")
            self.send_header("Referrer-Policy", "no-referrer")
            if self.path.endswith(".mjs"):
                self.send_header("Content-Security-Policy", "default-src 'none'; script-src 'self'; connect-src 'none'; worker-src 'none'; object-src 'none'")
            self.end_headers()
            self.wfile.write(body)
    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    server.expected_host = "127.0.0.1:" + str(server.server_port)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield "http://" + server.expected_host + "/"
    finally:
        server.shutdown()
        server.server_close()
        thread.join(timeout=3)

if __name__ == "__main__":
    import argparse
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--folder", type=Path, default=ROOT / "dist/pdf-workspace")
    args = parser.parse_args()
    with serve(args.folder) as url:
        print("Open NEXUS PDF: " + url, flush=True)
        webbrowser.open(url)
        try:
            threading.Event().wait()
        except KeyboardInterrupt:
            pass
