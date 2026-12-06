"""Create a reproducible Windows launch package for the optional AI workspace."""
import argparse
import hashlib
import json
from pathlib import Path
import stat
import zipfile

ROOT=Path(__file__).resolve().parents[1]
FILES=(
    "scripts/ollama_plan.py","scripts/local_planner_workspace.py","scripts/planner_quality.py",
    "portal/bundle.py","portal/index.html","portal/local_planner.js",
    "portal/duplicate_core.js","portal/integrity_core.js","portal/text_diff.js",
    "portal/docx_reader.js","portal/document_search.js","portal/notes_core.js",
    "portal/audit_workflow.js","portal/audit_plan.js","portal/portal.js",
    "components/convert/convert_core.js","components/rename/rename_core.js",
)
LAUNCHER="""@echo off
setlocal
pushd "%~dp0" || exit /b 1
where py.exe >nul 2>nul
if errorlevel 1 goto python
py -3 -E -s -c "import sys; sys.exit(0 if sys.version_info >= (3,10) else 1)" >nul 2>nul
if errorlevel 1 goto python
py -3 -E -s scripts\\local_planner_workspace.py
goto done
:python
where python.exe >nul 2>nul
if errorlevel 1 goto missing
python -E -s -c "import sys; sys.exit(0 if sys.version_info >= (3,10) else 1)" >nul 2>nul
if errorlevel 1 goto missing
python -E -s scripts\\local_planner_workspace.py
goto done
:missing
echo Python 3.10 or newer is required. Install it from python.org.
popd
pause
exit /b 2
:done
set "NEXUS_RC=%ERRORLEVEL%"
popd
if not "%NEXUS_RC%"=="0" pause
exit /b %NEXUS_RC%
"""
README="""NEXUS - optional local AI workspace for Windows

1. Extract the entire ZIP into a new folder.
2. Install Python 3.10+ and Ollama separately if needed.
3. Disable Ollama cloud features and install a local model of your choice.
4. Double-click Start-NEXUS-AI.cmd. Keep its console open while using the app.
5. In the audit panel, refresh the model list, select a model and enter a task.
6. Review and apply the generated plan, select files, and explicitly run it.
7. Close the server with Ctrl+C in its console when finished.

No automatic downloads, installation, administrator access or model execution
on launch. The browser opens on a random loopback port. Do not share its URL.
The package includes source code, not Python, Ollama or model weights.
This optional workspace is distinct from the standalone offline Windows EXE.
The model sees task text, not selected files. Restrict Ollama network access
if needed. Model outputs can be wrong: always review the plan.
If the browser does not open, use the local URL printed in the console.
Optional quality benchmark (from the extracted folder, in cmd):
  py -3 -E -s scripts\\planner_quality.py --model MODEL > quality.json
Replace MODEL with an exact installed local model. This runs 18 synthetic
inference tasks; no selected files are read and no plans are executed.
"""
def build(output,root=ROOT):
    root=Path(root).resolve()
    entries={}
    for name in FILES:
        path=root/name
        if not path.is_file() or path.is_symlink() or not path.resolve().is_relative_to(root):
            raise ValueError("Missing or unsafe source: "+name)
        # Normalize text line endings for byte-identical Windows/Linux archives.
        entries[name]=path.read_text(encoding="utf-8").encode("utf-8")
    entries["Start-NEXUS-AI.cmd"]=LAUNCHER.replace("\n","\r\n").encode("ascii")
    entries["README.txt"]=README.encode("utf-8")
    manifest={name:hashlib.sha256(data).hexdigest() for name,data in sorted(entries.items())}
    entries["manifest.json"]=(json.dumps({"schema":"nexus-ai-package-v1","sha256":manifest},indent=2,sort_keys=True)+"\n").encode()
    output=Path(output)
    output.parent.mkdir(parents=True,exist_ok=True)
    with zipfile.ZipFile(output,"w",compression=zipfile.ZIP_STORED) as z:
        for name,data in sorted(entries.items()):
            info=zipfile.ZipInfo(name,date_time=(2020,1,1,0,0,0))
            info.create_system=3
            info.external_attr=(stat.S_IFREG|0o644)<<16
            z.writestr(info,data)
    return output

if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output",type=Path,default=ROOT/"dist/NEXUS-AI-Windows.zip")
    args=parser.parse_args()
    print(build(args.output))
