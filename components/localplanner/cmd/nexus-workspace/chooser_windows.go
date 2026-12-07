package main

import (
 "errors"
 "fmt"
 "runtime"
 "syscall"
 "unicode/utf16"
 "unsafe"
)

var (
 user32=syscall.NewLazyDLL("user32.dll")
 messageBox=user32.NewProc("MessageBoxW")
 comdlg32=syscall.NewLazyDLL("comdlg32.dll")
 getOpenFileName=comdlg32.NewProc("GetOpenFileNameW")
 commonDialogError=comdlg32.NewProc("CommDlgExtendedError")
)

// OPENFILENAMEW includes the reserved fields required by modern Windows.
type openFileNameW struct{
 size uint32
 owner,instance uintptr
 filter,customFilter *uint16
 maxCustomFilter,filterIndex uint32
 file *uint16
 maxFile uint32
 fileTitle *uint16
 maxFileTitle uint32
 initialDir,title *uint16
 flags uint32
 fileOffset,fileExtension uint16
 defExt *uint16
 customData,hook uintptr
 templateName *uint16
 reserved uintptr
 reservedFlags,flagsEx uint32
}

func dialogMessage(text,title string,flags uintptr)uintptr{
 t,_:=syscall.UTF16PtrFromString(text);h,_:=syscall.UTF16PtrFromString(title)
 result,_,_:=messageBox.Call(0,uintptr(unsafe.Pointer(t)),uintptr(unsafe.Pointer(h)),flags)
 runtime.KeepAlive(t);runtime.KeepAlive(h)
 return result
}
type windowsStartupDialogs struct{}
func(windowsStartupDialogs)engine()(engineChoice,error){
 // MB_YESNOCANCEL | MB_ICONQUESTION | MB_DEFBUTTON2 | MB_SETFOREGROUND.
 switch dialogMessage("Выберите локальный движок.\n\nДа — открыть GGUF через llama.cpp (без Ollama).\nНет — использовать Ollama.\nОтмена — выйти.\n\nДля GGUF потребуется установленный доверенный llama-server.exe и файл модели.","NEXUS — запуск",0x00010123){
 case 6:return chooseGGUF,nil
 case 7:return chooseOllama,nil
 case 2:return chooseCancel,nil
 default:return chooseCancel,errors.New("engine selection dialog failed")
 }
}
func(windowsStartupDialogs)file(executable bool)(string,error){
 title,filter:="Выберите локальную модель GGUF","Модели GGUF (*.gguf)\x00*.gguf\x00\x00"
 if executable{title="Выберите доверенный llama-server.exe";filter="llama-server.exe\x00llama-server.exe\x00\x00"}
 buf:=make([]uint16,32768)
 filterBuf:=utf16.Encode([]rune(filter))
 titlePtr,_:=syscall.UTF16PtrFromString(title)
 data:=openFileNameW{
  size:uint32(unsafe.Sizeof(openFileNameW{})),filter:&filterBuf[0],filterIndex:1,
  file:&buf[0],maxFile:uint32(len(buf)),title:titlePtr,
  // OFN_EXPLORER | OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST |
  // OFN_NOCHANGEDIR | OFN_DONTADDTORECENT | OFN_NODEREFERENCELINKS.
  flags:0x00080000|0x00001000|0x00000800|0x00000008|0x02000000|0x00100000,
 }
 result,_,_:=getOpenFileName.Call(uintptr(unsafe.Pointer(&data)))
 runtime.KeepAlive(data);runtime.KeepAlive(filterBuf);runtime.KeepAlive(titlePtr)
 if result==0{
  code,_,_:=commonDialogError.Call()
  if code!=0{return "",fmt.Errorf("file dialog failed (0x%x)",code)}
  return "",nil
 }
 selected:=syscall.UTF16ToString(buf)
 if selected==""{return "",errors.New("empty selected path")}
 return selected,nil
}
func chooseEngine()(startupSelection,error){
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 return selectStartup(windowsStartupDialogs{})
}
func showStartupError(text string){
 dialogMessage(text,"NEXUS — ошибка запуска",0x00010010)
}
