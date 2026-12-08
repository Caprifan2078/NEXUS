//go:build linux

package localplanner

import("fmt";"math/rand";"os";"strconv";"testing")
func TestRandomCgroupBudgets(t *testing.T){
 r:=rand.New(rand.NewSource(20261208));const mounts="10 1 0:1 / /cg rw - cgroup2 cgroup rw"
 for i:=0;i<10000;i++{
  total:=r.Uint64()|1;available:=r.Uint64()%total;wantTotal,wantAvailable:=total,available
  files:=map[string]string{}
  for _,dir:=range []string{"/cg/a/b","/cg/a","/cg"}{
   if r.Intn(3)==0{files[dir+"/memory.max"]="max";continue}
   limit:=r.Uint64()|1;used:=r.Uint64();files[dir+"/memory.max"]=strconv.FormatUint(limit,10);files[dir+"/memory.current"]=strconv.FormatUint(used,10)
   if limit<wantTotal{wantTotal=limit};if used>=limit{wantAvailable=0}else if limit-used<wantAvailable{wantAvailable=limit-used}
  }
  read:=func(p string)([]byte,error){v,ok:=files[p];if !ok{return nil,os.ErrNotExist};return []byte(v),nil}
  a,b,ok:=constrainedMemory(total,available,"0::/a/b",mounts,read);if !ok||a!=wantTotal||b!=wantAvailable||b>a{t.Fatal(fmt.Sprintf("seed=20261208 i=%d",i),a,b,ok,wantTotal,wantAvailable)}
 }
}
func BenchmarkHostMemoryOnly(b *testing.B){for i:=0;i<b.N;i++{raw,_:=os.ReadFile("/proc/meminfo");_,_,_=parseHostMemory(string(raw))}}
func BenchmarkEffectiveMemory(b *testing.B){for i:=0;i<b.N;i++{_,_,_=physicalMemory()}}
