//go:build windows

package localplanner

import (
 "syscall"
 "runtime"
 "unsafe"
)
type memoryStatusEx struct{
 Length uint32
 Load uint32
 TotalPhys uint64
 AvailPhys uint64
 TotalPage uint64
 AvailPage uint64
 TotalVirtual uint64
 AvailVirtual uint64
 AvailExtendedVirtual uint64
}
var globalMemoryStatusEx=syscall.NewLazyDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")
func physicalMemory()(uint64,uint64,bool){
 status:=memoryStatusEx{}
 status.Length=uint32(unsafe.Sizeof(status))
 result,_,_:=globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&status)))
 runtime.KeepAlive(&status)
 if result==0||status.TotalPhys==0||status.AvailPhys>status.TotalPhys{return 0,0,false}
 return status.TotalPhys,status.AvailPhys,true
}
