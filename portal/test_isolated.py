"""Run the standalone artifact from a path with spaces and Cyrillic."""
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix="nexus-") as directory:
    folder = Path(directory) / "Локальный NEXUS"
    folder.mkdir()
    target = folder / "NEXUS.html"
    shutil.copyfile(ROOT / "dist/NEXUS.html", target)
    subprocess.run([sys.executable, str(ROOT / "portal/test_browser.py"), str(target)], check=True)
