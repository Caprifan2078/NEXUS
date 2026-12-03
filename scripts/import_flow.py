"""Import only a reviewed Flow snapshot; never overwrite a source tree."""
import hashlib
import io
import pathlib
import shutil
import stat
import sys
import tempfile
import zipfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
ARCHIVE = ROOT / 'nexus-source-0.12.zip'
EXPECTED = '402bdf74e6f63ce1ba100b2d5aa659afe368e94c1b41d8fd31b923cd83b6b9e8'
APPROVED = {
    'nexus-source-0.12.zip': (EXPECTED, 56),
    'nexus-source-0.14.zip': ('6fc04da34ef9917d8f2479d2b8a513640c44e2c60cc4f9228424e9e4f4b9b7cf', 61),
    'nexus-source-0.15.zip': ('e304a84932ecbc55ec43edfe9333becee6829c944254ca1bda98755168601534', 64),
    'nexus-source-0.16.zip': ('5ea448f4dbf0ed180f4e670272cefd5529ae80722117799c6ab855f394a8ca8c', 66),
    'nexus-source-0.17.zip': ('5d291eeee10b44a50a35de4acd55473f138221886bdf39e8d15f264fcc36a3e0', 68),
    'nexus-source-0.18.zip': ('48650531e37a27bfc3b261465a4b0c896d322b0eae6d2130de60ccd0937337d9', 71),
    'nexus-source-0.19.zip': ('c8a44e001dffd89a9dd5dd85766e4f647d880ff5578674dc763f1197d6443b2e', 76),
    'nexus-source-0.20.zip': ('3e8208db9329dca5656f9bdacfddebb3748abbc287435b3dc280334405d07558', 80),
    'nexus-source-0.21.zip': ('bbb83c0f153a0aeafc06f7cce46369ef8af95967b0043489dba85e7e83a023cd', 86),
    'nexus-source-0.22.zip': ('2b41cbfae42009754626d93b9ffdfe3cde5ea2327b4fdb7372af57997aef03bd', 89),
    'nexus-source-0.23.zip': ('6a30c8863f995d864ad315b1e1edd22d9b1f35f9867ea6760f0e2170881950e0', 92),
    'nexus-source-0.24.zip': ('df8a801ea45b48a51a11a9ae27848f5ba64b44704d0282f23fbf11f57abf9efc', 105),
    'nexus-source-0.25.zip': ('d34bc78617012d6b5ada2454404ad6bf3dcf0d50f080a2e502a71b835e90f04b', 106),
    'nexus-source-0.26.zip': ('ecf42d587603df1e32b164a70f93330e5c788b624ff063bae8684b8c416633fb', 109),
    'nexus-source-0.27.zip': ('5dedc24ca200bd9265ff684f07e1029b15236785c55010344c1535c44cce2b2e', 114),
    'nexus-source-0.28.zip': ('da995554c8992d6256575c01e7f2b980967ec1a2186efcbfb66007266232696b', 119),
    'nexus-source-0.32.zip': ('626c910f85e36ad4746dbbe994d38a32962663ee0e4412343d7e13ac83b24786', 131),
    'nexus-source-0.33.zip': ('f275d3ad823fc38c9cd3b30b80733373a1ec22ba34d0f6cf72486278953d30bc', 134),
}
MAX_ARCHIVE = 2 * 1024 * 1024
MAX_TOTAL = 4 * 1024 * 1024


def select_archive():
    available = [ROOT / name for name in APPROVED if (ROOT / name).exists()]
    if len(available) > 1:
        raise SystemExit('Select exactly one approved source archive')
    return available[0] if available else None


def main():
    if (ROOT / 'flow').exists() or (ROOT / 'flow').is_symlink():
        raise SystemExit('Refusing to overwrite flow/')
    selected = select_archive() or ARCHIVE
    expected, count = APPROVED[selected.name]
    with selected.open('rb') as f:
        data = f.read(MAX_ARCHIVE + 1)
    if len(data) > MAX_ARCHIVE or hashlib.sha256(data).hexdigest() != expected:
        raise SystemExit('Unexpected source archive digest or size')
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        entries = z.infolist()
        if len(entries) != count or sum(i.file_size for i in entries) > MAX_TOTAL:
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
                demo = len(parts) == 4 and parts[1:3] == ['examples', 'workbench-demo'] and parts[3] in ('договор.txt', 'копия.txt', 'план.txt')
                if len(parts) > 2 and not demo and (len(parts) != 3 or parts[1] not in ('examples', 'control90', 'searchrank')):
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
    print(f'Verified and imported {count} files into flow/')

if __name__ == '__main__':
    if sys.argv[1:] == ['--select']:
        selected = select_archive()
        if selected is not None:
            print(selected.name)
    elif not sys.argv[1:]:
        main()
    else:
        raise SystemExit('usage: import_flow.py [--select]')
