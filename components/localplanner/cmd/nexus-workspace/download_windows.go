package main

import(
 "context"
 "errors"
 "fmt"
 "runtime"
 "sync"
 "syscall"
 "time"
 "unsafe"
 "nexus.local/localplanner"
)

// IProgressDialog: Windows Shell native progress window. COM stays on
// this OS thread; network and disk work stays in a separate Go goroutine.
type progressGUID struct{D1 uint32;D2,D3 uint16;D4 [8]byte}
var progressClass=progressGUID{0xf8383852,0xfcd3,0x11d1,[8]byte{0xa6,0xb9,0,0x60,0x97,0xdf,0x5b,0xd4}}
var progressInterface=progressGUID{0xebbc7c04,0x315e,0x11d2,[8]byte{0xb6,0x2f,0,0x60,0x97,0xdf,0x5b,0xd4}}
type shellProgress struct{vtbl *[13]uintptr}
func(p *shellProgress)call(index int,args ...uintptr)uintptr{
 all:=append([]uintptr{uintptr(unsafe.Pointer(p))},args...)
 result,_,_:=syscall.SyscallN(p.vtbl[index],all...)
 runtime.KeepAlive(p)
 return result
}
func(p *shellProgress)setText(index int,text string)uintptr{
 value,_:=syscall.UTF16PtrFromString(text)
 var result uintptr
 if index==11{result=p.call(index,uintptr(unsafe.Pointer(value)),0)}else{result=p.call(index,uintptr(unsafe.Pointer(value)))}
 runtime.KeepAlive(value);return result
}
func(p *shellProgress)setLine(line uintptr,text string){
 value,_:=syscall.UTF16PtrFromString(text);p.call(10,line,uintptr(unsafe.Pointer(value)),0,0);runtime.KeepAlive(value)
}
func comFailed(hr uintptr)bool{return int32(hr)<0}
func downloadWithWindowsProgress(model localplanner.CatalogModel,root string)(string,error){
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 ole:=syscall.NewLazyDLL("ole32.dll")
 initialize:=ole.NewProc("CoInitializeEx");uninitialize:=ole.NewProc("CoUninitialize");create:=ole.NewProc("CoCreateInstance")
 hr,_,_:=initialize.Call(0,2) // COINIT_APARTMENTTHREADED
 if comFailed(hr){return "",errors.New("не удалось инициализировать окно загрузки; выберите локальный GGUF")}
 defer uninitialize.Call()
 var dialog *shellProgress
 hr,_,_=create.Call(uintptr(unsafe.Pointer(&progressClass)),0,1,uintptr(unsafe.Pointer(&progressInterface)),uintptr(unsafe.Pointer(&dialog)))
 if comFailed(hr)||dialog==nil{return "",errors.New("не удалось создать окно загрузки; выберите локальный GGUF")}
 defer dialog.call(2)
 if comFailed(dialog.setText(5,"NEXUS — загрузка модели"))||comFailed(dialog.setText(11,"Остановка загрузки; подтверждённая частичная запись будет сохранена…")){return "",errors.New("не удалось настроить окно загрузки")}
 // NOTIME | NOMINIMIZE. A separate Shell thread displays the dialog.
 if comFailed(dialog.call(3,0,0,0x0c,0)){return "",errors.New("не удалось открыть окно загрузки")}
 defer dialog.call(4)
 dialog.setLine(1,model.Name)
 dialog.setLine(2,"Проверяем локальный кэш…")
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Minute);defer cancel()
 var mu sync.Mutex
 latest:=localplanner.ModelDownloadProgress{Phase:"checking-cache"}
 type outcome struct{file string;err error}
 done:=make(chan outcome,1)
 go func(){
  file,e:=localplanner.DownloadCatalogGGUFWithProgress(ctx,model.ID,root,func(p localplanner.ModelDownloadProgress){mu.Lock();latest=p;mu.Unlock()})
  done<-outcome{file,e}
 }()
 ticker:=time.NewTicker(150*time.Millisecond);defer ticker.Stop()
 canceled:=false
 for{
  select{
  case result:=<-done:
   if canceled{return "",context.Canceled}
   return result.file,result.err
  case <-ticker.C:
   if !canceled&&dialog.call(7)!=0{canceled=true;cancel()}
   if canceled{continue}
   mu.Lock();p:=latest;mu.Unlock()
   phase:="Проверяем локальный кэш…"
   switch p.Phase{
   case "connecting":phase="Подключаемся к официальному источнику…"
   case "downloading":phase="Скачиваем веса модели…"
   case "resuming":phase="Восстанавливаем соединение и докачиваем модель…"
   case "checking-partial":phase="Проверяем ранее скачанные байты…"
   case "verifying":phase="Проверяем целостность и сохраняем…"
   case "complete":phase="Модель проверена."
   }
   dialog.setLine(2,phase)
   // Scale to 0..1000 to avoid DWORD overflow on large weights.
   if p.Total>0{
    n:=p.Bytes;if n<0{n=0};if n>p.Total{n=p.Total}
    dialog.call(8,uintptr(n*1000/p.Total),1000)
    dialog.setLine(3,fmt.Sprintf("%.1f / %.1f МБ · %.1f МБ/с",float64(p.Bytes)/1e6,float64(p.Total)/1e6,p.BytesPerSecond/1e6))
   }else{
    dialog.call(8,0,1000)
    dialog.setLine(3,fmt.Sprintf("%.1f МБ · общий размер неизвестен",float64(p.Bytes)/1e6))
   }
  }
 }
}
