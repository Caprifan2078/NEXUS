"""Import only the reviewed Flow 0.12 snapshot; never overwrite a source tree."""
import hashlib
import io
import pathlib
import shutil
import stat
import tempfile
import zipfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
ARCHIVE = ROOT / 'nexus-source-0.12.zip'
EXPECTED = '402bdf74e6f63ce1ba100b2d5aa659afe368e94c1b41d8fd31b923cd83b6b9e8'
MAX_ARCHIVE = 2 * 1024 * 1024
MAX_TOTAL = 4 * 1024 * 1024


def main():
    if (ROOT / 'flow').exists() or (ROOT / 'flow').is_symlink():
        raise SystemExit('Refusing to overwrite flow/')
    with ARCHIVE.open('rb') as f:
        data = f.read(MAX_ARCHIVE + 1)
    if len(data) > MAX_ARCHIVE or hashlib.sha256(data).hexdigest() != EXPECTED:
        raise SystemExit('Unexpected source archive digest or size')
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        entries = z.infolist()
        if len(entries) != 56 or sum(i.file_size for i in entries) > MAX_TOTAL:
            raise SystemExit('Unexpected archive contents')
        seen = set()
        with tempfile.TemporaryDirectory(prefix='.flow-import-', dir=ROOT) as td:
            stage = pathlib.Path(td) / 'flow'
            for i in entries:
                parts = i.filename.split('/')
                mode = i.external_attr >> 16
                if (parts[0] != 'flow' or len(parts) < 2 or
                    any(p in ('', '.', '..') or '\\' in p or ':' in p for p in parts) or
                    i.filename.casefold() in seen or not stat.S_ISREG(mode)):
                    raise SystemExit('Unexpected archive entry')
                seen.add(i.filename.casefold())
                if len(parts) > 2 and (len(parts) != 3 or parts[1] not in ('examples', 'control90')):
                    raise SystemExit('Unexpected source subdirectory')
                target = stage.joinpath(*parts[1:])
                target.parent.mkdir(parents=True, exist_ok=True)
                with z.open(i) as src, target.open('xb') as dst:
                    shutil.copyfileobj(src, dst)
                if target.suffix == '.sh':
                    target.chmod(0o755)
            if not (stage / 'go.mod').is_file():
                raise SystemExit('Missing Go module')
            stage.rename(ROOT / 'flow')
    print('Verified and imported 56 files into flow/')

if __name__ == '__main__':
    main()
