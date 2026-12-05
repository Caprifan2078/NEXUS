"""Bundle the offline portal into a single, CSP-protected HTML file."""
import argparse
import base64
import hashlib
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = (
    '../components/convert/convert_core.js',
    '../components/rename/rename_core.js',
    'duplicate_core.js', 'integrity_core.js', 'text_diff.js', 'docx_reader.js', 'document_search.js', 'notes_core.js', 'notes_file.js', 'knowledge_core.js', 'text_workbench.js', 'json_workbench.js', 'regex_workbench.js', 'inventory_core.js', 'snapshot_diff.js', 'shortcuts.js', 'encoding_workbench.js', 'table_profile.js', 'decimal_workbench.js', 'table_diff.js', 'date_workbench.js', 'uuid_workbench.js', 'color_workbench.js', 'image_workbench.js', 'text_source.js', 'task_router.js', 'portal.js',
)
TAG = re.compile(r'<script src="([^"]+)"></script>')

def bundle():
    html = (ROOT / 'portal/index.html').read_text(encoding='utf-8')
    if tuple(TAG.findall(html)) != SCRIPTS:
        raise ValueError('Unexpected script list or order')
    hashes = []
    def inline(match):
        source = (ROOT / 'portal' / match[1]).read_text(encoding='utf-8')
        if re.search(r'</?script|<!--', source, re.I):
            raise ValueError('Unsafe inline script delimiter: ' + match[1])
        digest = base64.b64encode(hashlib.sha256(source.encode()).digest()).decode()
        hashes.append("'sha256-" + digest + "'")
        return '<script>' + source + '</script>'
    html = TAG.sub(inline, html)
    policy = "script-src 'self' file:"
    if html.count(policy) != 1:
        raise ValueError('Unexpected source CSP')
    return html.replace(policy, 'script-src ' + ' '.join(hashes))

if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, default=ROOT / 'dist/NEXUS.html')
    args = parser.parse_args()
    html = bundle()
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_bytes(html.encode('utf-8'))
    print('Single-file offline portal:', args.output)
