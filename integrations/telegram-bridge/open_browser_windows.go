package main

import (
 "fmt"
 "runtime"
 "syscall"
 "unsafe"
)

// address is constructed exclusively from the bound IPv4 loopback listener.
func openLocalBrowser(address string) error {
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 ole:=syscall.NewLazyDLL("ole32.dll")
 hr,_,_:=ole.NewProc("CoInitializeEx").Call(0,2|4)
 if uint32(hr)==0||uint32(hr)==1{defer ole.NewProc("CoUninitialize").Call()}
 verb,_:=syscall.UTF16PtrFromString("open")
 target,err:=syscall.UTF16PtrFromString(address);if err!=nil{return err}
 result,_,_:=syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0,uintptr(unsafe.Pointer(verb)),uintptr(unsafe.Pointer(target)),0,0,1)
 runtime.KeepAlive(verb)
 runtime.KeepAlive(target)
 if result<=32{return fmt.Errorf("browser launch failed (%d)",result)}
 return nil
}
