package main

import (
 "context"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "time"
 "nexus.local/localplanner"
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
 if !executable{return chooseModelFile()}
 switch dialogMessage("Выберите источник llama.cpp.\n\nДа — выбрать уже установленный llama-server.exe.\nНет — установить движок (загрузить проверяемый пакет или выбрать ZIP).\nОтмена — вернуться.","NEXUS — движок",0x00010123){
 case 6:return pickStartupFile("Выберите доверенный llama-server.exe","llama-server.exe\x00llama-server.exe\x00\x00")
 case 7:
  choice:=dialogMessage("Да — скачать фиксированную версию "+localplanner.PinnedLlamaVersion+" (Windows x64 CPU) с GitHub и проверить SHA-256. Потребуется интернет, до 512 МиБ загрузки.\nНет — выбрать ранее скачанный доверенный ZIP.\nОтмена — вернуться.\n\nНи один пакет не запускается без следующего подтверждения модели.","NEXUS — установка",0x00010123)
  if choice==6{
   profile,e:=startupProfilePath();if e!=nil{return "",e}
   ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel()
   exe,e:=localplanner.DownloadPinnedLlama(ctx,filepath.Join(filepath.Dir(profile),"engines"))
   if e!=nil{showStartupError("Не удалось скачать или проверить движок: "+e.Error());return "",nil}
   return exe,nil
  }
  if choice!=7{return "",nil}
  archive,e:=pickStartupFile("Выберите доверенный ZIP-пакет llama.cpp","ZIP (*.zip)\x00*.zip\x00\x00");if e!=nil||archive==""{return "",e}
  if dialogMessage("Установить движок из выбранного архива?\n\n"+archive+"\n\nТолько доверенный официальный Windows x64 CPU пакет. Будет создана новая папка; предыдущие версии не изменятся. Архив не запускается автоматически.","NEXUS — установка",0x00010124)!=6{return "",nil}
  profile,e:=startupProfilePath();if e!=nil{return "",e}
  ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
  exe,e:=localplanner.InstallLlamaZIP(ctx,archive,filepath.Join(filepath.Dir(profile),"engines"))
  if e!=nil{showStartupError("Не удалось установить пакет llama.cpp: "+e.Error());return "",nil}
  return exe,nil
 case 2:return "",nil
 default:return "",errors.New("engine source dialog failed")
 }
}
func chooseModelFile()(string,error){
 switch dialogMessage("Выберите источник модели.\n\nДа — каталог Qwen (загрузка или проверка уже сохранённых весов).\nНет — выбрать собственный локальный GGUF.\nОтмена — вернуться.","NEXUS — модель",0x00010123){
 case 6:
  models:=localplanner.CatalogModels()
  profile,e:=startupProfilePath();if e!=nil{return "",e}
  root:=filepath.Join(filepath.Dir(profile),"models")
  for _,model:=range models{
   status:=fmt.Sprintf("%s · %s\nФайл: около %.2f ГБ (лимит %.2f ГБ)\nЛицензия: %s\n%s",model.Name,model.Quantization,model.ApproxGB,float64(model.MaxBytes)/1e9,model.License,model.MemoryNote)
   status+="\n\nДа — проверить сохранённые веса или скачать эту модель.\nНет — следующая модель.\nОтмена — вернуться.\n\nНужен интернет, если проверенных весов нет. Загрузка может занять несколько минут; повторное использование проверяет SHA-256. При отмене или обрыве подтверждённая часть сохраняется для следующего запуска (если источник поддерживает ETag)."
   switch dialogMessage(status,"NEXUS — каталог моделей",0x00010123){
   case 6:
    file,e:=downloadWithWindowsProgress(model,root)
    if e!=nil{showStartupError("Не удалось получить модель: "+e.Error());return "",nil}
    return file,nil
   case 7:continue
   case 2:return "",nil
   default:return "",errors.New("model choice dialog failed")
   }
  }
  return "",nil
 case 7:return pickStartupFile("Выберите локальную модель GGUF","Модели GGUF (*.gguf)\x00*.gguf\x00\x00")
 case 2:return "",nil
 default:return "",errors.New("model source dialog failed")
 }
}
func pickStartupFile(title,filter string)(string,error){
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
func describeGGUF(selection startupSelection)(startupSelection,string,error){
 info,e:=localplanner.InspectManagedGGUF(selection.executable,selection.gguf)
 if e!=nil{return startupSelection{},"",e}
 selection.executable,selection.gguf=info.Executable,info.Model
 text:=fmt.Sprintf("Движок: %s\n\nМодель: %s\nРазмер файла: %.2f ГиБ\nGGUF v%d · тензоров: %d\nРежим: CPU, контекст 8192 токенов.",info.Executable,info.Model,float64(info.SizeBytes)/(1<<30),info.Version,info.Tensors)
 if info.MemoryKnown{
  text+=fmt.Sprintf("\nRAM доступно: %.2f из %.2f ГиБ.",float64(info.MemoryAvailable)/(1<<30),float64(info.MemoryTotal)/(1<<30))
  switch info.Fit{
  case "headroom":text+="\nРазмер файла не превышает половины доступной RAM."
  case "tight":text+="\nЗапас RAM ограничен."
  case "pressure":text+="\nВНИМАНИЕ: высокий риск нехватки RAM."
  default:text+="\nОценка запаса памяти недоступна."
  }
 }else{text+="\nДоступная RAM неизвестна."}
 text+="\n\nЭто оценка по размеру файла, а не гарантия запуска. KV-кэш и рабочие буферы требуют дополнительной памяти. Используйте только доверенные файлы."
 return selection,text,nil
}
func chooseEngine()(startupSelection,error){
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 options:=startupOptions{
  recent:func()(startupSelection,bool,error){
   path,e:=startupProfilePath();if e!=nil{return startupSelection{},false,nil}
   saved,e:=readStartupProfile(path);if os.IsNotExist(e){return startupSelection{},false,nil}
   if e!=nil{showStartupError("Сохранённые настройки GGUF недоступны. Выберите файлы заново.");return startupSelection{},false,nil}
   selected,description,e:=describeGGUF(saved)
   if e!=nil{showStartupError("Сохранённая модель или движок недоступны. Выберите файлы заново.");return startupSelection{},false,nil}
   switch dialogMessage(description+"\n\nДа — запустить эти файлы.\nНет — забыть сохранённые пути и выбрать другие.\nОтмена — вернуться к выбору движка.","NEXUS — предыдущая модель",0x00010123){
   case 6:return selected,true,nil
   case 7:if e=os.Remove(path);e!=nil&&!os.IsNotExist(e){showStartupError("Не удалось удалить сохранённые пути.")};return startupSelection{},false,nil
   case 2:return startupSelection{cancelled:true},false,nil
   default:return startupSelection{},false,errors.New("profile selection dialog failed")
   }
  },
  confirm:func(selection startupSelection)(startupSelection,bool,error){
   selected,description,e:=describeGGUF(selection)
   if e!=nil{showStartupError("Выбранные файлы не прошли проверку. Выберите доверенный llama-server.exe и корректный GGUF.");return startupSelection{},false,nil}
   switch dialogMessage(description+"\n\nДа — запустить и запомнить пути после успешной загрузки.\nНет — запустить без сохранения.\nОтмена — вернуться к выбору движка.","NEXUS — подтверждение GGUF",0x00010123){
   case 6:selected.remember=true;return selected,true,nil
   case 7:return selected,true,nil
   case 2:return startupSelection{},false,nil
   default:return startupSelection{},false,errors.New("GGUF confirmation dialog failed")
   }
  },
 }
 return selectStartupWithOptions(windowsStartupDialogs{},options)
}
func showStartupError(text string){
 dialogMessage(text,"NEXUS — ошибка запуска",0x00010010)
}
