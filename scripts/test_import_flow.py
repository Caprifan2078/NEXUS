import importlib.util
import pathlib
import tempfile
import unittest
import zipfile

spec = importlib.util.spec_from_file_location("import_flow", pathlib.Path(__file__).with_name("import_flow.py"))
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)

class ImportSafety(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = pathlib.Path(self.temp.name)
        self.old = (m.ROOT, m.ARCHIVE)
        self.addCleanup(self.restore)
        m.ROOT = self.root
        m.ARCHIVE = self.root / "nexus-source-0.12.zip"

    def restore(self):
        m.ROOT, m.ARCHIVE = self.old

    def test_existing_tree_is_never_replaced(self):
        flow = self.root / "flow"
        flow.mkdir()
        (flow / "keep").write_text("original")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertEqual((flow / "keep").read_text(), "original")

    def test_wrong_digest_does_not_create_tree(self):
        with zipfile.ZipFile(m.ARCHIVE, "w") as z:
            z.writestr("flow/go.mod", "module test")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_missing_archive_does_not_create_tree(self):
        with self.assertRaises(FileNotFoundError):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_latest_wrong_digest_does_not_create_tree(self):
        (self.root / "nexus-source-0.14.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_ambiguous_selection_rejected(self):
        m.ARCHIVE.write_bytes(b"old")
        (self.root / "nexus-source-0.14.zip").write_bytes(b"new")
        with self.assertRaisesRegex(SystemExit, "exactly one"):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_015_wrong_digest_does_not_create_tree(self):
        (self.root / "nexus-source-0.15.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_multiple_new_snapshots_rejected(self):
        (self.root / "nexus-source-0.14.zip").write_bytes(b"old")
        (self.root / "nexus-source-0.15.zip").write_bytes(b"new")
        with self.assertRaisesRegex(SystemExit, "exactly one"):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_016_wrong_digest_does_not_create_tree(self):
        (self.root / "nexus-source-0.16.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_017_wrong_digest_does_not_create_tree(self):
        (self.root / "nexus-source-0.17.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_018_wrong_digest_does_not_create_tree(self):
        (self.root / "nexus-source-0.18.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_019_wrong_digest_does_not_create_tree(self):
        (self.root / "nexus-source-0.19.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_020_wrong_digest_does_not_create_tree(self):
        (self.root / "nexus-source-0.20.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_021_wrong_digest_does_not_create_tree(self):
        (self.root / "nexus-source-0.21.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_select_latest_snapshot(self):
        self.assertIsNone(m.select_archive())
        p = self.root / "nexus-source-0.23.zip"
        p.write_bytes(b"bad")
        self.assertEqual(m.select_archive(), p)
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_022_wrong_digest(self):
        (self.root / "nexus-source-0.22.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_ambiguous_current_snapshots(self):
        (self.root / "nexus-source-0.22.zip").write_bytes(b"old")
        (self.root / "nexus-source-0.23.zip").write_bytes(b"new")
        with self.assertRaisesRegex(SystemExit, "exactly one"):
            m.select_archive()

    def fixture_archive(self, names):
        import hashlib
        import stat
        p = self.root / "nexus-source-0.28.zip"
        old = m.APPROVED[p.name]
        self.addCleanup(m.APPROVED.__setitem__, p.name, old)
        with zipfile.ZipFile(p, "w") as z:
            for name in names:
                info = zipfile.ZipInfo(name)
                info.create_system = 3
                info.external_attr = (stat.S_IFREG | 0o644) << 16
                z.writestr(info, "module test")
        m.APPROVED[p.name] = (hashlib.sha256(p.read_bytes()).hexdigest(), len(names))

    def test_exact_demo_subfolder_allowed(self):
        names = ["flow/go.mod", "flow/examples/workbench-demo/договор.txt",
                 "flow/examples/workbench-demo/копия.txt",
                 "flow/examples/workbench-demo/план.txt"]
        self.fixture_archive(names)
        m.main()
        for name in names:
            self.assertTrue((self.root / name).is_file())

    def test_unapproved_nested_path_rejected(self):
        self.fixture_archive(["flow/go.mod", "flow/examples/workbench-demo/extra.txt"])
        with self.assertRaisesRegex(SystemExit, "Unexpected source subdirectory"):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_028_wrong_digest(self):
        (self.root / "nexus-source-0.28.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_032_wrong_digest(self):
        (self.root / "nexus-source-0.32.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())

    def test_033_wrong_digest(self):
        (self.root / "nexus-source-0.33.zip").write_bytes(b"bad")
        with self.assertRaises(SystemExit):
            m.main()
        self.assertFalse((self.root / "flow").exists())
