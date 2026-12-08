//go:build linux

package localplanner

import (
 "os"
 "testing"
)

func TestHostMemoryParsing(t *testing.T){
 for _,tt:=range []struct{raw string;total,avail uint64;known bool}{
  {"MemTotal: 10 kB\nMemAvailable: 4 kB\n",10240,4096,true},
  {"MemTotal: 10 kB\nMemAvailable: 0 kB\n",10240,0,true},
  {"MemTotal: 10 kB\n",0,0,false},
  {"MemTotal: 10 kB\nMemAvailable: 11 kB\n",0,0,false},
  {"MemTotal: 10 kB\nMemTotal: 20 kB\nMemAvailable: 4 kB\n",0,0,false},
  {"MemTotal: 18446744073709551615 kB\nMemAvailable: 4 kB\n",0,0,false},
  {"MemTotal: 10 MB\nMemAvailable: 4 kB\n",0,0,false},
 }{a,b,c:=parseHostMemory(tt.raw);if a!=tt.total||b!=tt.avail||c!=tt.known{t.Fatal(tt,a,b,c)}}
}
func TestCgroupMemoryBudget(t *testing.T){
 const mounts="10 1 0:1 / /cg rw - cgroup2 cgroup rw\n"
 for _,tt:=range []struct{name,group,mounts string;files map[string]string;total,avail uint64;known bool}{
  {"unlimited","0::/a",mounts,map[string]string{"/cg/a/memory.max":"max"},1000,800,true},
  {"leaf cap","0::/a",mounts,map[string]string{"/cg/a/memory.max":"500","/cg/a/memory.current":"100"},500,400,true},
  {"ancestor cap","0::/a/b",mounts,map[string]string{"/cg/a/b/memory.max":"500","/cg/a/b/memory.current":"100","/cg/a/memory.max":"600","/cg/a/memory.current":"550"},500,50,true},
  {"over limit","0::/a",mounts,map[string]string{"/cg/a/memory.max":"500","/cg/a/memory.current":"501"},500,0,true},
  {"host tighter","0::/",mounts,map[string]string{"/cg/memory.max":"2000","/cg/memory.current":"100"},1000,800,true},
  {"namespace root","0::/",mounts,map[string]string{"/cg/memory.max":"500","/cg/memory.current":"40"},500,460,true},
  {"nonroot mount","0::/parent/leaf","10 1 0:1 /parent /cg rw - cgroup2 cgroup rw",map[string]string{"/cg/leaf/memory.max":"500","/cg/leaf/memory.current":"50"},500,450,true},
  {"escaped mount","0::/parent/leaf",`10 1 0:1 /parent /cg\040space rw - cgroup2 cgroup rw`,map[string]string{"/cg space/leaf/memory.max":"500","/cg space/leaf/memory.current":"50"},500,450,true},
  {"broader mount","0::/parent/leaf","11 1 0:1 /parent /narrow rw - cgroup2 cgroup rw\n"+mounts,map[string]string{"/cg/parent/memory.max":"300","/cg/parent/memory.current":"200"},300,100,true},
  {"missing usage","0::/a",mounts,map[string]string{"/cg/a/memory.max":"500"},0,0,false},
  {"invalid max","0::/a",mounts,map[string]string{"/cg/a/memory.max":"-1"},0,0,false},
  {"no mount","0::/a","",nil,0,0,false},
  {"legacy memory","5:memory:/a\n0::/a",mounts,nil,0,0,false},
  {"no memory hierarchy","5:cpu:/a","",nil,1000,800,true},
  {"outside mount","0::/ab","10 1 0:1 /a /cg rw - cgroup2 cgroup rw",nil,0,0,false},
  {"traversal","0::/a/../b",mounts,nil,0,0,false},
  {"duplicate membership","0::/a\n0::/b",mounts,nil,0,0,false},
  {"denied","0::/a",mounts,map[string]string{"/cg/a/memory.max":"DENIED"},0,0,false},
 }{t.Run(tt.name,func(t *testing.T){
  read:=func(p string)([]byte,error){v,ok:=tt.files[p];if !ok{return nil,os.ErrNotExist};if v=="DENIED"{return nil,os.ErrPermission};return []byte(v),nil}
  a,b,c:=constrainedMemory(1000,800,tt.group,tt.mounts,read);if a!=tt.total||b!=tt.avail||c!=tt.known{t.Fatal(a,b,c,tt)}
 })}
}
func TestActualMemoryBudget(t *testing.T){
 raw,e:=os.ReadFile("/proc/meminfo");if e!=nil{t.Skip(e)}
 total,available,known:=parseHostMemory(string(raw));if !known{t.Skip("host memory unavailable")}
 a,b,c:=physicalMemory();t.Logf("host total=%d available=%d; effective total=%d available=%d known=%v",total,available,a,b,c)
 if c&&(a>total||b>a){t.Fatal("invalid effective memory budget")}
}
