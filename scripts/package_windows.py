"""Build a user-facing Windows ZIP from an already built Flow source tree."""
import argparse
import os
import subprocess
from pathlib import Path
import tempfile
import unittest
import zipfile

LAUNCHERS = ("start-workbench.cmd", "start-workspace.cmd", "start-hub.cmd")
EXE = Path("dist/NEXUS-Flow-Windows-x64.exe")

def package(flow, output):
    flow, output = Path(flow).resolve(), Path(output).resolve()
    if output.is_relative_to(flow):
        raise ValueError("Output must be outside the Flow directory")
    if not (flow / EXE).is_file():
        raise ValueError("Windows executable is missing")
    launcher = next((name for name in LAUNCHERS if (flow / name).is_file()), None)
    if launcher is None:
        raise ValueError("No supported Windows GUI launcher found; inspect Flow source")
    files = sorted(flow.rglob("*"))
    if any(p.is_symlink() for p in files):
        raise ValueError("Unexpected symbolic link in Flow")
    start = (
        '@echo off\r\nsetlocal\r\n'
        'pushd "%~dp0app" || goto failed\r\n'
        'call "' + launcher + '"\r\n'
        'set "RESULT=%ERRORLEVEL%"\r\n'
        'popd\r\n'
        'if not "%RESULT%"=="0" goto failed\r\n'
        'exit /b 0\r\n'
        ':failed\r\n'
        'echo NEXUS could not start. Extract the entire ZIP and try again.\r\n'
        'pause\r\nexit /b 1\r\n'
    )
    readme = (
        'NEXUS Flow — Windows x64\r\n\r\n'
        '1. Распакуйте весь ZIP в обычную папку.\r\n'
        '2. Откройте START NEXUS.cmd двойным щелчком.\r\n'
        '3. Если браузер не открылся, следуйте подсказке в консоли.\r\n'
        'Не перемещайте отдельные файлы из app. Это служебная папка.\r\n'
        'Если запуск не удался, сохраните текст ошибки.\r\n'
        'Это альфа-версия, а не установщик.\r\n'
    )
    output.parent.mkdir(parents=True, exist_ok=True)
    # Write into a temporary file before replacing the output.
    with tempfile.TemporaryDirectory(dir=output.parent) as tmp:
        staging = Path(tmp) / 'package.zip'
        with zipfile.ZipFile(staging, 'w', compression=zipfile.ZIP_DEFLATED) as z:
            z.writestr('START NEXUS.cmd', start.encode('ascii'))
            z.writestr('READ ME.txt', readme.encode('utf-8-sig'))
            for p in files:
                if p.is_file():
                    z.write(p, 'app/' + p.relative_to(flow).as_posix())
        with zipfile.ZipFile(staging) as z:
            if z.testzip() is not None:
                raise ValueError("ZIP integrity failure")
        staging.replace(output)
    return launcher

class PackageTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.flow = self.root / 'Flow with spaces'
        self.flow.mkdir()
        (self.flow / 'dist').mkdir()
        (self.flow / EXE).write_bytes(b'MZ fixture only')
        (self.flow / 'start-workspace.cmd').write_text('@echo off')
        self.out = self.root / 'NEXUS Windows.zip'

    def test_layout_and_priority(self):
        (self.flow / 'start-workbench.cmd').write_text('@echo off')
        (self.flow / 'пример.html').write_text('fixture')
        self.assertEqual(package(self.flow, self.out), 'start-workbench.cmd')
        with zipfile.ZipFile(self.out) as z:
            self.assertIsNone(z.testzip())
            self.assertEqual({n.split('/')[0] for n in z.namelist()},
                             {'START NEXUS.cmd', 'READ ME.txt', 'app'})
            start = z.read('START NEXUS.cmd')
            self.assertIn(b'pushd "%~dp0app"', start)
            self.assertIn(b'call "start-workbench.cmd"', start)
            self.assertIn('app/пример.html', z.namelist())
            self.assertEqual(z.read('app/' + EXE.as_posix()), b'MZ fixture only')

    def test_workspace_fallback(self):
        self.assertEqual(package(self.flow, self.out), 'start-workspace.cmd')

    @unittest.skipUnless(os.name == "nt", "Windows cmd integration")
    def test_double_click_entrypoint(self):
        (self.flow / 'start-workspace.cmd').write_bytes(
            b'@echo off\r\nif not exist dist\\NEXUS-Flow-Windows-x64.exe exit /b 9\r\n'
            b'echo ok>started.txt\r\nexit /b 0\r\n')
        package(self.flow, self.out)
        target = self.root / 'Extracted NEXUS'
        with zipfile.ZipFile(self.out) as z:
            z.extractall(target)
        result = subprocess.run(
            ['cmd.exe', '/d', '/c', 'call', 'START NEXUS.cmd'], cwd=target,
            input=b'\r\n', capture_output=True, timeout=15)
        self.assertEqual(result.returncode, 0, result.stdout)
        self.assertEqual((target / 'app' / 'started.txt').read_text().strip(), 'ok')

    def test_missing_executable(self):
        (self.flow / EXE).unlink()
        with self.assertRaisesRegex(ValueError, 'executable'):
            package(self.flow, self.out)
        self.assertFalse(self.out.exists())

    def test_missing_launcher(self):
        (self.flow / 'start-workspace.cmd').unlink()
        with self.assertRaisesRegex(ValueError, 'launcher'):
            package(self.flow, self.out)
        self.assertFalse(self.out.exists())

    def test_output_inside_source(self):
        with self.assertRaisesRegex(ValueError, 'outside'):
            package(self.flow, self.flow / 'output.zip')

if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--self-test', action='store_true')
    parser.add_argument('--flow', default='flow')
    parser.add_argument('--output', default='NEXUS-Windows-x64.zip')
    args = parser.parse_args()
    if args.self_test:
        unittest.main(argv=['package_windows'], verbosity=2)
    else:
        print('Packaged launcher:', package(args.flow, args.output))
