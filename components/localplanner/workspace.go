package localplanner

import (
 "context"
 "crypto/rand"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net"
 "net/http"
 "strings"
 "time"
)

type Backend interface {
 Models(context.Context)([]string,error)
 Diagnostics(context.Context)(Diagnostics,error)
 Benchmark(context.Context,string)(BenchmarkResult,error)
 Generate(context.Context,string,string)(Plan,error)
}
type Workspace struct{
 URL string
 listener net.Listener
 server *http.Server
}
func (w *Workspace) Serve()error{e:=w.server.Serve(w.listener);if errors.Is(e,http.ErrServerClosed){return nil};return e}
func (w *Workspace) Close()error{return w.server.Close()}

// Start binds only loopback, and serves the embedded page and authenticated endpoints.
func NewWorkspace(html []byte, backend Backend, preferred string, timeout time.Duration,pdf ...*PDFExtractor)(*Workspace,error){
 var reader *PDFExtractor;if len(pdf)>0{reader=pdf[0]}
 return NewWorkspaceWithEngines(html,backend,preferred,timeout,reader,nil)
}
func NewWorkspaceWithEngines(html []byte,backend Backend,preferred string,timeout time.Duration,reader *PDFExtractor,ocr *OCRExtractor)(*Workspace,error){
 return NewWorkspaceWithStore(html,backend,preferred,timeout,reader,ocr,nil)
}
func NewWorkspaceWithStore(html []byte,backend Backend,preferred string,timeout time.Duration,reader *PDFExtractor,ocr *OCRExtractor,store *ChatStore)(*Workspace,error){
 if len(html)==0||len(html)>4<<20||backend==nil||timeout<time.Second||timeout>600*time.Second||preferred!=""&&!validName(preferred){return nil,errors.New("invalid workspace settings")}
 var secret [32]byte
 if _,e:=rand.Read(secret[:]);e!=nil{return nil,e}
 token:=hex.EncodeToString(secret[:])
 listener,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return nil,e}
 host:=listener.Addr().String();origin:="http://"+host;path:="/session/"+token+"/"
 slots:=make(chan struct{},1)
 pdfSlots:=make(chan struct{},1)
 ocrSlots:=make(chan struct{},1)
 storeSlots:=make(chan struct{},1)
 page:=append([]byte(nil),html...)
 handler:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("Referrer-Policy","no-referrer")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("X-Frame-Options","DENY")
  w.Header().Set("Cross-Origin-Resource-Policy","same-origin")
  w.Header().Set("Connection","close")
  send:=func(status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
  fail:=func(status int,msg string){send(status,map[string]string{"error":msg})}
  if r.Host!=host||r.URL.RawQuery!=""||r.URL.RawPath!=""||r.URL.ForceQuery{fail(404,"Not found");return}
  if r.Method=="GET"&&r.URL.Path==path{w.Header().Set("Content-Type","text/html; charset=utf-8");_,_=w.Write(page);return}
  if r.Method!="POST"||(r.URL.Path!=path+"models"&&r.URL.Path!=path+"diagnostics"&&r.URL.Path!=path+"benchmark"&&r.URL.Path!=path+"plan"&&r.URL.Path!=path+"chat"&&r.URL.Path!=path+"pull"&&r.URL.Path!=path+"pdf-status"&&r.URL.Path!=path+"pdf-text"&&r.URL.Path!=path+"ocr-status"&&r.URL.Path!=path+"ocr-text"&&r.URL.Path!=path+"embed"&&r.URL.Path!=path+"embed-status"&&r.URL.Path!=path+"engine"&&r.URL.Path!=path+"chat-store-list"&&r.URL.Path!=path+"chat-store-save"&&r.URL.Path!=path+"chat-store-load"&&r.URL.Path!=path+"chat-store-remove"&&r.URL.Path!=path+"chat-store-recovery"&&r.URL.Path!=path+"chat-store-recovery-save"){fail(404,"Not found");return}
  header:=func(k,v string)bool{a:=r.Header.Values(k);return len(a)==1&&subtle.ConstantTimeCompare([]byte(a[0]),[]byte(v))==1}
  if !header("Origin",origin)||!header("X-Nexus-Session",token){fail(403,"Invalid local session");return}
  if r.URL.Path==path+"ocr-text"{
   if !header("Content-Type","application/octet-stream")||len(r.TransferEncoding)!=0{fail(415,"Expected raster image");return}
   if ocr==nil{fail(503,"Локальный OCR не установлен.");return}
   langs:=r.Header.Values("X-Nexus-OCR-Language");if len(langs)!=1||!ocr.Supports(langs[0]){fail(400,"Язык OCR недоступен.");return}
   if r.ContentLength<8||r.ContentLength>MaxOCRBytes{fail(413,"Лимит изображения: 8 МиБ.");return}
   select{case ocrSlots<-struct{}{}:defer func(){<-ocrSlots}();default:fail(429,"OCR уже выполняется.");return}
   data,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,MaxOCRBytes));if e!=nil||int64(len(data))!=r.ContentLength{fail(400,"Некорректное изображение.");return}
   if e=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(75*time.Second));e!=nil{fail(503,"OCR недоступен.");return}
   result,e:=ocr.Extract(r.Context(),data,langs[0]);if e!=nil{fail(422,"Не удалось распознать изображение. Проверьте формат, размеры и установку языка.");return}
   send(200,map[string]string{"text":result});return
  }
  if r.URL.Path==path+"pdf-text"{
   if !header("Content-Type","application/pdf")||len(r.TransferEncoding)!=0{fail(415,"Expected PDF");return}
   if reader==nil{fail(503,"Локальный движок PDF не установлен.");return}
   if r.ContentLength<5||r.ContentLength>MaxPDFBytes{fail(413,"Лимит PDF: 8 МиБ.");return}
   select{case pdfSlots<-struct{}{}:defer func(){<-pdfSlots}();default:fail(429,"PDF уже обрабатывается.");return}
   data,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,MaxPDFBytes));if e!=nil||int64(len(data))!=r.ContentLength{fail(400,"Некорректный PDF.");return}
   if e=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(45*time.Second));e!=nil{fail(503,"PDF недоступен.");return}
   result,e:=reader.Extract(r.Context(),data)
   if e!=nil{fail(422,"Не удалось извлечь текст. Проверьте формат, ограничения и защиту PDF.");return}
   send(200,map[string]string{"text":result});return
  }
  if !header("Content-Type","application/json")||len(r.TransferEncoding)!=0{fail(415,"Expected JSON");return}
  if strings.HasPrefix(r.URL.Path,path+"chat-store-"){
   if store==nil{fail(404,"Local chat storage unavailable");return}
   select{case storeSlots<-struct{}{}:defer func(){<-storeSlots}();default:fail(429,"Хранилище занято.");return}
   limit:=int64(16<<10);if r.URL.Path==path+"chat-store-save"{limit=MaxStoredChatBytes};if r.URL.Path==path+"chat-store-recovery-save"{limit=recoveryLimit}
   if r.ContentLength<1||r.ContentLength>limit{fail(413,"Request too large");return}
   data,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,limit));if e!=nil||int64(len(data))!=r.ContentLength{fail(400,"Invalid body");return}
   if r.URL.Path==path+"chat-store-recovery-save"{
    revision,chat,e:=parseRecoveryRequest(data);if e!=nil{fail(400,"Некорректная запись восстановления.");return}
    result,e:=store.SetRecovery(revision,chat)
    if e!=nil{fail(409,"Запись восстановления не сохранена: конфликт версий, блокировка или ошибка диска. Скачайте резервную копию.");return}
    send(200,map[string]string{"revision":result.Revision});return
   }
   if r.URL.Path==path+"chat-store-save"{
    item,e:=store.Save(data);if e!=nil{if errors.Is(e,ErrInvalidChatSnapshot){fail(400,"Некорректный диалог.");return};fail(409,"Не удалось сохранить снимок. Проверьте место на диске и лимит 20 снимков.");return};send(200,item);return
   }
   value,e:=strictValue(data,int(limit));if e!=nil{fail(400,"Некорректный JSON.");return}
   switch r.URL.Path{
   case path+"chat-store-recovery":
    if _,ok:=object(value);!ok{fail(400,"Invalid request");return}
    result,e:=store.Recovery();if e!=nil{fail(409,"Не удалось проверить записи восстановления.");return};send(200,result)
   case path+"chat-store-list":
    if _,ok:=object(value);!ok{fail(400,"Invalid request");return}
    items,e:=store.List();if e!=nil{fail(503,"Локальное хранилище недоступно.");return};send(200,map[string]any{"items":items})
   case path+"chat-store-remove":
    m,ok:=object(value,"id");if !ok{fail(400,"Invalid request");return}
    id,ok:=m["id"].(string);if !ok||!validSnapshotID(id){fail(400,"Invalid snapshot ID");return}
    if e:=store.Remove(id);e!=nil{fail(409,"Не удалось удалить снимок.");return};send(200,map[string]bool{"removed":true})
   case path+"chat-store-load":
    m,ok:=object(value,"id");if !ok{fail(400,"Invalid request");return}
    id,ok:=m["id"].(string);if !ok||!validSnapshotID(id){fail(400,"Invalid snapshot ID");return}
    raw,e:=store.Load(id);if e!=nil{fail(422,"Снимок недоступен или повреждён.");return};send(200,json.RawMessage(raw))
   }
   return
  }
  if r.ContentLength<1||r.ContentLength>16<<10{fail(413,"Request too large");return}
  data,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,16<<10));if e!=nil||int64(len(data))!=r.ContentLength{fail(400,"Invalid body");return}
  value,e:=strictValue(data,16<<10);if e!=nil{fail(400,"Некорректный JSON.");return}
  if r.URL.Path==path+"ocr-status"{
   if _,ok:=object(value);!ok{fail(400,"Invalid request");return}
   langs:=[]string{};if ocr!=nil{for _,lang:=range []string{"rus+eng","rus","eng"}{if ocr.Supports(lang){langs=append(langs,lang)}}}
   send(200,map[string]any{"available":len(langs)>0,"languages":langs});return
  }
  if r.URL.Path==path+"pdf-status"{
   if _,ok:=object(value);!ok{fail(400,"Invalid request");return}
   send(200,map[string]bool{"available":reader!=nil});return
  }
  if r.URL.Path==path+"engine"{
   if _,ok:=object(value);!ok{fail(400,"Invalid request");return}
   engine:="ollama";managed:=false;if llama,ok:=backend.(*LlamaClient);ok{engine="llama.cpp";managed=llama.managedDone!=nil}
   send(200,map[string]any{"engine":engine,"managed":managed,"chatStore":store!=nil});return
  }
  if r.URL.Path==path+"embed-status"{
   if _,ok:=object(value);!ok{fail(400,"Invalid request");return}
   _,ok:=backend.(interface{Embed(context.Context,[]string)(EmbeddingResult,error)})
   send(200,map[string]bool{"available":ok});return
  }
  embedding:=r.URL.Path==path+"embed"
  var inputs []string
  discovery:=r.URL.Path==path+"models"
  diagnostics:=r.URL.Path==path+"diagnostics"
  benchmark:=r.URL.Path==path+"benchmark"
  chat:=r.URL.Path==path+"chat"
  pull:=r.URL.Path==path+"pull"
  var task,model string
  var messages []ChatMessage
  if embedding{
   inputs,e=parseEmbeddingRequest(value);if e!=nil{fail(400,"Некорректные фрагменты.");return}
  }else if discovery||diagnostics{
   if _,ok:=object(value);!ok{fail(400,"Invalid discovery request");return}
  }else if pull{
   m,ok:=object(value,"model");if !ok{fail(400,"Некорректная модель.");return}
   model,ok=m["model"].(string);if !ok||!allowedPull(model){fail(400,"Модель отсутствует в каталоге.");return}
  }else if chat{
   model,messages,e=parseChatRequest(value);if e!=nil{fail(400,"Некорректный диалог.");return}
  }else if benchmark{
   m,ok:=object(value,"model");if !ok{fail(400,"Некорректная модель.");return}
   var valid bool;model,valid=m["model"].(string);if !valid||!validName(model){fail(400,"Некорректная модель.");return}
  }else{
   m,ok:=object(value,"task","model");if !ok{fail(400,"Некорректная задача.");return}
   var valid bool;task,valid=m["task"].(string);if !valid||jsTrim(task)==""||len(task)>MaxTask||strings.ContainsRune(task,0){fail(400,"Некорректная задача.");return}
   model,valid=m["model"].(string);if !valid||!validName(model){fail(400,"Некорректная модель.");return}
  }
  select{case slots<-struct{}{}:defer func(){<-slots}();default:fail(429,"Модель ещё обрабатывает запрос.");return}
  // Keep the slot until the upstream request ends, even if the browser aborts.
  // Ollama may continue inference after transport cancellation.
  duration:=timeout;if (discovery||diagnostics)&&duration>5*time.Second{duration=5*time.Second}
  if pull{
   duration=PullTimeout
   if e:=http.NewResponseController(w).SetWriteDeadline(time.Now().Add(duration+15*time.Second));e!=nil{fail(503,"Загрузка моделей недоступна.");return}
  }
  ctx,cancel:=context.WithTimeout(r.Context(),duration);defer cancel()
  if embedding{
   engine,ok:=backend.(interface{Embed(context.Context,[]string)(EmbeddingResult,error)})
   if !ok{fail(501,"Смысловой поиск недоступен.");return}
   result,e:=engine.Embed(ctx,inputs)
   if e!=nil{fail(502,"Не удалось получить эмбеддинги. Проверьте локальный BGE-M3 и Ollama.");return}
   send(200,result);return
  }
  if pull{
   loader,ok:=backend.(interface{Pull(context.Context,string)error})
   if !ok{fail(501,"Загрузка моделей недоступна.");return}
   if e:=loader.Pull(ctx,model);e!=nil{fail(502,"Не удалось подтвердить установку. Проверьте Ollama, интернет и свободное место.");return}
   send(200,map[string]string{"model":model,"status":"installed"});return
  }
  if discovery||diagnostics{
   if diagnostics{
    result,e:=backend.Diagnostics(ctx)
    if e==nil{for _,item:=range result.Models{if item.Name==preferred{result.Preferred=preferred;break}}}
    if e!=nil{fail(503,"Не удалось проверить оборудование и локальные модели.");return}
    send(200,result);return
   }
   names,e:=backend.Models(ctx);if e!=nil{fail(503,"Ollama недоступна. Запустите локальный сервер и обновите список.");return}
   if names==nil{names=[]string{}}
   var selected any
   for _,name:=range names{if name==preferred{selected=name}}
   send(200,map[string]any{"models":names,"preferred":selected});return
  }
  if chat{
   chatBackend,ok:=backend.(interface{Chat(context.Context,string,[]ChatMessage)(ChatReply,error)})
   if !ok{fail(501,"Чат недоступен в этой сборке.");return}
   result,e:=chatBackend.Chat(ctx,model,messages)
   if e!=nil||!validChatReply(result.Text){fail(502,"Не удалось получить ответ локальной модели.");return}
   send(200,result);return
  }
  if benchmark{
   result,e:=backend.Benchmark(ctx,model)
   if e!=nil{fail(502,"Не удалось измерить производительность локальной модели.");return}
   send(200,result);return
  }
  plan,e:=backend.Generate(ctx,model,task)
  if errors.Is(e,ErrUnsupported){fail(422,"Модель не предложила поддерживаемый план.");return}
  if e!=nil{fail(502,"Не удалось получить корректный план локальной модели.");return}
  raw,e:=json.Marshal(plan);if e!=nil{fail(502,"Некорректный план.");return}
  normalized,e:=ParsePlan(raw);if e!=nil{fail(502,"Некорректный план.");return}
  send(200,map[string]any{"plan":normalized})
 })
 server:=&http.Server{Handler:handler,ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:timeout+15*time.Second,IdleTimeout:10*time.Second,MaxHeaderBytes:16<<10}
 return &Workspace{URL:origin+path,listener:listener,server:server},nil
}
