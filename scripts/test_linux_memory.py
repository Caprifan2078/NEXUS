import random
import sys
import unittest
import ollama_plan as p


class LinuxMemoryTests(unittest.TestCase):
    def fixture(self, membership, files, mounts="10 1 0:1 / /cg rw - cgroup2 cgroup rw", host="MemTotal: 1000 kB\nMemAvailable: 800 kB\n"):
        data = {"/proc/meminfo":host, "/proc/self/cgroup":membership, "/proc/self/mountinfo":mounts, **files}
        def read(path):
            if path not in data:
                raise FileNotFoundError(path)
            value = data[path]
            if isinstance(value, Exception):
                raise value
            return value
        return p._linux_memory(read)

    def test_host_invalid(self):
        for host in ("MemTotal: 10 kB", "MemTotal: 10 kB\nMemAvailable: 11 kB", "MemTotal: 10 kB\nMemTotal: 20 kB\nMemAvailable: 4 kB", "MemTotal: 18446744073709551615 kB\nMemAvailable: 4 kB", "MemTotal: 10 MB\nMemAvailable: 4 kB", "MemTotal: 1_000 kB\nMemAvailable: 4 kB"):
            self.assertEqual(self.fixture("",{},host=host),(0,0,False))

    def test_cgroup_fixtures(self):
        mount="10 1 0:1 / /cg rw - cgroup2 cgroup rw"
        cases=[
            ("unlimited","0::/a",mount,{"/cg/a/memory.max":"max"},(1024000,819200,True)),
            ("leaf cap","0::/a",mount,{"/cg/a/memory.max":"500","/cg/a/memory.current":"100"},(500,400,True)),
            ("ancestor cap","0::/a/b",mount,{"/cg/a/b/memory.max":"500","/cg/a/b/memory.current":"100","/cg/a/memory.max":"600","/cg/a/memory.current":"550"},(500,50,True)),
            ("over limit","0::/a",mount,{"/cg/a/memory.max":"500","/cg/a/memory.current":"501"},(500,0,True)),
            ("host tighter","0::/",mount,{"/cg/memory.max":"2000000","/cg/memory.current":"100"},(1024000,819200,True)),
            ("root","0::/",mount,{"/cg/memory.max":"500","/cg/memory.current":"40"},(500,460,True)),
            ("nonroot mount","0::/parent/leaf","10 1 0:1 /parent /cg rw - cgroup2 cgroup rw",{"/cg/leaf/memory.max":"500","/cg/leaf/memory.current":"50"},(500,450,True)),
            ("escaped mount","0::/parent/leaf",r"10 1 0:1 /parent /cg\040space rw - cgroup2 cgroup rw",{"/cg space/leaf/memory.max":"500","/cg space/leaf/memory.current":"50"},(500,450,True)),
            ("broader mount","0::/parent/leaf","11 1 0:1 /parent /narrow rw - cgroup2 cgroup rw\n"+mount,{"/cg/parent/memory.max":"300","/cg/parent/memory.current":"200"},(300,100,True)),
            ("missing usage","0::/a",mount,{"/cg/a/memory.max":"500"},(0,0,False)),
            ("invalid max","0::/a",mount,{"/cg/a/memory.max":"-1"},(0,0,False)),
            ("no mount","0::/a","",{},(0,0,False)),
            ("legacy","5:memory:/a\n0::/a",mount,{},(0,0,False)),
            ("no memory hierarchy","5:cpu:/a","",{},(1024000,819200,True)),
            ("outside mount","0::/ab","10 1 0:1 /a /cg rw - cgroup2 cgroup rw",{},(0,0,False)),
            ("traversal","0::/a/../b",mount,{},(0,0,False)),
            ("duplicate membership","0::/a\n0::/b",mount,{},(0,0,False)),
            ("denied","0::/a",mount,{"/cg/a/memory.max":PermissionError()},(0,0,False)),
            ("overflow","0::/a",mount,{"/cg/a/memory.max":str(1<<64)},(0,0,False)),
        ]
        for name,group,mounts,files,expected in cases:
            with self.subTest(name=name): self.assertEqual(self.fixture(group,files,mounts),expected)

    def test_random_hierarchy(self):
        r=random.Random(20261208)
        for i in range(10000):
            total=r.randrange(1,1<<64);available=r.randrange(total+1);want_total,want_available=total,available;files={}
            for directory in ("/cg/a/b","/cg/a","/cg"):
                if r.randrange(3)==0: files[directory+"/memory.max"]="max";continue
                limit=r.randrange(1,1<<64);used=r.randrange(1<<64)
                files[directory+"/memory.max"]=str(limit);files[directory+"/memory.current"]=str(used)
                want_total=min(want_total,limit);want_available=min(want_available,max(0,limit-used))
            self.assertEqual(p._cgroup_memory(total,available,"0::/a/b","10 1 0:1 / /cg rw - cgroup2 cgroup rw",files.__getitem__),(want_total,want_available),i)

    @unittest.skipUnless(sys.platform=="linux","real Linux only")
    def test_actual_memory(self):
        with open("/proc/meminfo",encoding="ascii") as f: host=p._host_memory(f.read())
        total,available,known=p._linux_memory()
        print("host",host,"effective",(total,available,known))
        if known: self.assertTrue(0<=available<=total<=host[0])
