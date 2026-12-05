"""Verify the actual Windows EXE's embedded payload and run full browser tests."""
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
exe = ROOT / "dist/NEXUS-Desktop-x64.exe"
expected = (ROOT / "dist/NEXUS.html").read_bytes()
with tempfile.TemporaryDirectory(prefix="nexus-exe-") as directory:
    folder = Path(directory) / "Локальный NEXUS"
    for _ in range(2):
        subprocess.run([str(exe), "--extract", str(folder)], check=True, timeout=30)
    files = list(folder.glob("portal-*/NEXUS.html"))
    assert len(files) == 1 and files[0].read_bytes() == expected
    subprocess.run([sys.executable, str(ROOT / "portal/test_browser.py"), str(files[0])], check=True)
    files[0].write_bytes(b"tampered")
    bad = subprocess.run([str(exe), "--extract", str(folder)], timeout=30)
    assert bad.returncode != 0 and files[0].read_bytes() == b"tampered"
print("PASS Windows executable embedded content, integrity and browser regression")
