"""Generate the native EXE's embedded page; Python is build-time only."""
import base64
import hashlib
from pathlib import Path
import re
from local_planner_workspace import workspace_html

ROOT=Path(__file__).resolve().parents[1]
OUT=ROOT/"components/localplanner/cmd/nexus-workspace/workspace.html"
def build():
    marker="0"*64
    html=workspace_html(marker).decode("utf-8")
    old='const NEXUS_PLANNER_SESSION="'+marker+'";'
    new="const NEXUS_PLANNER_SESSION=location.pathname.split('/')[2];"
    if html.count(old)!=1:
        raise ValueError("Unexpected session token template")
    scripts=re.findall(r"<script>(.*?)</script>",html,re.S)
    matches=[s for s in scripts if old in s]
    if len(matches)!=1:
        raise ValueError("Unexpected planner script")
    source=matches[0]
    def digest(s):
        return "sha256-"+base64.b64encode(hashlib.sha256(s.encode()).digest()).decode()
    before=digest(source)
    if html.count(before)!=1:
        raise ValueError("Unexpected planner hash")
    html=html.replace(before,digest(source.replace(old,new))).replace(old,new)
    OUT.write_bytes(html.encode("utf-8"))
    return OUT
if __name__=="__main__":
    print(build())
