import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
import zipfile

import package_ai_windows as p

class PackageTests(unittest.TestCase):
    def test_reproducibility_and_exact_allowlist(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            a=p.build(root/"a.zip")
            b=p.build(root/"b.zip")
            self.assertEqual(a.read_bytes(),b.read_bytes())
            with zipfile.ZipFile(a) as z:
                self.assertIsNone(z.testzip())
                self.assertEqual(set(z.namelist()),set(p.FILES)|{"Start-NEXUS-AI.cmd","README.txt","manifest.json"})
                self.assertEqual(len(z.namelist()),len(set(z.namelist())))
                manifest=json.loads(z.read("manifest.json"))
                self.assertEqual(manifest["schema"],"nexus-ai-package-v1")
                self.assertEqual(set(manifest["sha256"]),set(z.namelist())-{"manifest.json"})
                for name,digest in manifest["sha256"].items():
                    self.assertEqual(hashlib.sha256(z.read(name)).hexdigest(),digest)
                self.assertIn(b'pushd "%~dp0"',z.read("Start-NEXUS-AI.cmd"))
                self.assertIn(b"\r\n",z.read("Start-NEXUS-AI.cmd"))

    def test_extracted_workspace_starts_without_repository_or_ollama(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            package=p.build(root/"package.zip")
            extracted=root/"NEXUS test \u041f\u0440\u043e\u0431\u0430"
            with zipfile.ZipFile(package) as z:
                z.extractall(extracted)
            # Run the actual entry point in isolation. No browser launch or model call.
            env=dict(os.environ)
            env["PYTHONPATH"]=str(root/"nonexistent")
            check=subprocess.run([sys.executable,"-E","-s",str(extracted/"scripts/local_planner_workspace.py"),"--help"],
                                 cwd=root,env=env,capture_output=True,timeout=15)
            self.assertEqual(check.returncode,0,check.stderr)
            quality=subprocess.run([sys.executable,"-E","-s",str(extracted/"scripts/planner_quality.py"),"--help"],
                                   cwd=root,env=env,capture_output=True,timeout=15)
            self.assertEqual(quality.returncode,0,quality.stderr)
            self.assertIn(b"--model",quality.stdout)
            self.assertIn(b"--timeout",quality.stdout)
            # Construct the served HTML using only the packaged files.
            script=("import sys; sys.path.insert(0,sys.argv[1]); "
                    "from local_planner_workspace import WorkspaceServer; "
                    "s=WorkspaceServer(None); "
                    "assert b'localPlannerModel' in s.html; "
                    "assert b'localPlannerGenerate' in s.html; "
                    "assert s.server_address[0]=='127.0.0.1'; s.server_close()")
            result=subprocess.run([sys.executable,"-E","-s","-c",script,str(extracted/"scripts")],
                                  cwd=root,env=env,capture_output=True,timeout=15)
            self.assertEqual(result.returncode,0,result.stderr)

    def test_missing_source_fails_before_output(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            with self.assertRaises(ValueError):
                p.build(root/"missing.zip",root=root)
            self.assertFalse((root/"missing.zip").exists())

if __name__=="__main__":
    unittest.main()
