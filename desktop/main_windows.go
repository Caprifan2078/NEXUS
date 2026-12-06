package main

import (
 _ "embed"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "unsafe"
)

//go:embed NEXUS.html
var payload []byte

func openHTML(path string) error {
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 ole:=syscall.NewLazyDLL("ole32.dll")
 hr,_,_:=ole.NewProc("CoInitializeEx").Call(0,2|4)
 if uint32(hr)==0||uint32(hr)==1{defer ole.NewProc("CoUninitialize").Call()}
 verb,_:=syscall.UTF16PtrFromString("open")
 target,err:=syscall.UTF16PtrFromString(path);if err!=nil{return err}
 result,_,_:=syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0,uintptr(unsafe.Pointer(verb)),uintptr(unsafe.Pointer(target)),0,0,1)
 if result<=32{return fmt.Errorf("Windows cannot open HTML (code %d)",result)}
 return nil
}
func showError(err error){
 title,_:=syscall.UTF16PtrFromString("NEXUS")
 message,_:=syscall.UTF16PtrFromString("Не удалось запустить NEXUS. Проверьте браузер по умолчанию и доступ к локальному кэшу.\n\n"+err.Error())
 syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0,uintptr(unsafe.Pointer(message)),uintptr(unsafe.Pointer(title)),0x10)
}
func main(){
 if len(os.Args)==3&&os.Args[1]=="--extract"{
  if _,err:=materialize(os.Args[2],payload);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
  return
 }
 if len(os.Args)!=1{os.Exit(2)}
 root,err:=os.UserCacheDir()
 if err==nil{var path string;path,err=materialize(filepath.Join(root,"NEXUS","desktop"),payload);if err==nil{err=openHTML(path)}}
 if err!=nil{showError(err);os.Exit(1)}
}
