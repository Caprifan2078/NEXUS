//go:build windows

package localplanner

import (
 "errors"
 "os"
 "runtime"
 "syscall"
 "testing"
 "unsafe"
)

type comparisonMemoryCounters struct{
 Size,PageFaultCount uint32
 PeakWorkingSet,WorkingSet uintptr
 QuotaPeakPagedPool,QuotaPagedPool uintptr
 QuotaPeakNonPagedPool,QuotaNonPagedPool uintptr
 PagefileUsage,PeakPagefileUsage,PrivateUsage uintptr
}
var comparisonGetProcessMemory=syscall.NewLazyDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

// Keep a query-only handle to the same process across measurement phases.
func openComparisonMemory(pid int)(func()(comparisonMemory,error),func(),error){
 if pid<=0||uint64(pid)>uint64(^uint32(0)){return nil,nil,errors.New("invalid process ID")}
 if e:=comparisonGetProcessMemory.Find();e!=nil{return nil,nil,e}
 h,e:=syscall.OpenProcess(0x1000,false,uint32(pid));if e!=nil{return nil,nil,e}
 sample:=func()(comparisonMemory,error){
  c:=comparisonMemoryCounters{Size:uint32(unsafe.Sizeof(comparisonMemoryCounters{}))}
  ok,_,callErr:=comparisonGetProcessMemory.Call(uintptr(h),uintptr(unsafe.Pointer(&c)),uintptr(c.Size))
  runtime.KeepAlive(&c)
  if ok==0{return comparisonMemory{},callErr}
  if c.WorkingSet==0||c.PeakWorkingSet<c.WorkingSet{return comparisonMemory{},errors.New("invalid working set counters")}
  return comparisonMemory{Known:true,WorkingSetBytes:uint64(c.WorkingSet),PeakWorkingSetBytes:uint64(c.PeakWorkingSet),PrivateCommitBytes:uint64(c.PrivateUsage)},nil
 }
 return sample,func(){_ = syscall.CloseHandle(h)},nil
}

func TestComparisonMemoryCurrentProcess(t *testing.T){
 sample,closeHandle,e:=openComparisonMemory(os.Getpid());if e!=nil{t.Fatal(e)};defer closeHandle()
 for i:=0;i<2;i++{m,e:=sample();if e!=nil||!m.Known||m.WorkingSetBytes==0||m.PeakWorkingSetBytes<m.WorkingSetBytes||m.PrivateCommitBytes==0{t.Fatal(m,e)}}
 if _,_,e=openComparisonMemory(0);e==nil{t.Fatal("accepted invalid PID")}
}
