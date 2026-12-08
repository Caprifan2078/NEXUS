package localplanner

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "time"
)

type CatalogModel struct{
 ID,Name,Quantization,License,MemoryNote string
 ApproxGB float64
 MaxBytes int64
}
type catalogEntry struct{
 CatalogModel
 source,digest,filename string
 exactBytes int64
}
var catalog=[]catalogEntry{
 {CatalogModel{"qwen25-05b","Qwen2.5 0.5B Instruct","Q4_K_M","Apache-2.0","Минимальная нагрузка; простые вопросы и короткие тексты. Качество сложных задач ограничено.",0.4914,500000000},"https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/df5bf01389a39c743ab467d734bf501681e041c5/qwen2.5-0.5b-instruct-q4_k_m.gguf","74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db","qwen2.5-0.5b-instruct-q4_k_m.gguf",491400032},
 {CatalogModel{"qwen25-15b","Qwen2.5 1.5B Instruct","Q4_K_M","Apache-2.0","Компромисс по размеру и возможностям; скорость зависит от CPU и RAM.",1.12,1150000000},"https://huggingface.co/Qwen/Qwen2.5-1.5B-Instruct-GGUF/resolve/dd26da440ef0330c47919d1ecae0966d24022222/qwen2.5-1.5b-instruct-q4_k_m.gguf","6a1a2eb6d15622bf3c96857206351ba97e1af16c30d7a74ee38970e434e9407e","qwen2.5-1.5b-instruct-q4_k_m.gguf",1117320736},
 {CatalogModel{"qwen3-4b","Qwen3 4B","Q4_K_M","Apache-2.0","Более тяжёлый вариант; reasoning может расходовать лимит ответа. Нужен запас памяти сверх размера файла.",2.4973,2500000000},"https://huggingface.co/Qwen/Qwen3-4B-GGUF/resolve/a9a60d009fa7ff9606305047c2bf77ac25dbec49/Qwen3-4B-Q4_K_M.gguf","7485fe6f11af29433bc51cab58009521f205840f5b4ae3a32fa7f92e8534fdf5","Qwen3-4B-Q4_K_M.gguf",2497280256},
}
func CatalogModels()[]CatalogModel{
 out:=make([]CatalogModel,0,len(catalog))
 _,available,known:=physicalMemory()
 for _,entry:=range catalog{
  item:=entry.CatalogModel
  if known{
   item.MemoryNote+=fmt.Sprintf("\nДоступно RAM: %.2f ГиБ. ",float64(available)/(1<<30))
   switch assessModel(uint64(entry.MaxBytes),available,known){
   case "headroom":item.MemoryNote+="Размер файла меньше половины доступной памяти."
   case "tight":item.MemoryNote+="Запас памяти ограничен."
   case "pressure":item.MemoryNote+="ВНИМАНИЕ: возможна нехватка памяти."
   default:item.MemoryNote+="Точная оценка недоступна."
   }
   item.MemoryNote+=" Это не гарантия запуска."
  }
  item.MemoryNote+=catalogEvidenceNote(entry.ID,entry.digest,PinnedLlamaVersion,available,known)
  out=append(out,item)
 }
 return out
}
func allowedModelURL(u *url.URL)bool{
 if u==nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||u.Fragment!=""{return false}
 switch strings.ToLower(u.Hostname()){
 case "huggingface.co":return strings.HasPrefix(u.Path,"/Qwen/")&&strings.Contains(u.Path,"/resolve/")
 case "cdn-lfs.huggingface.co","cdn-lfs.hf.co","cdn-lfs-us-1.hf.co","cdn-lfs-eu-1.hf.co","cas-bridge.xethub.hf.co","transfer.xethub.hf.co","transfer.xethub-eu.hf.co","us.aws.cdn.hf.co","us.gcp.cdn.hf.co":return true
 default:return false
 }
}
type modelRedirectError struct{host string}
func(e *modelRedirectError)Error()string{return "unapproved model redirect host: "+e.host}
func checkModelRedirect(req *http.Request,via []*http.Request)error{
 if len(via)>4{return errors.New("model redirect limit exceeded")}
 if !allowedModelURL(req.URL){
  host:=req.URL.Hostname()
  // Never report signed URLs, paths, query strings or user information.
  if len(host)>253||strings.IndexFunc(host,func(r rune)bool{return !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='.'||r=='-')})>=0{host="[invalid]"}
  return &modelRedirectError{host:host}
 }
 return nil
}
func modelConnectionError(e error)error{
 var redirect *modelRedirectError
 if errors.As(e,&redirect){return redirect}
 if errors.Is(e,context.Canceled){return errors.New("model download canceled")}
 if errors.Is(e,context.DeadlineExceeded){return errors.New("model download timed out")}
 var dns *net.DNSError
 if errors.As(e,&dns){return errors.New("model download DNS resolution failed")}
 var ne net.Error
 if errors.As(e,&ne)&&ne.Timeout(){return errors.New("model download timed out")}
 return errors.New("model download connection failed")
}
func verifyCatalogFile(ctx context.Context,file string,entry catalogEntry)bool{
 return verifyCatalogFileProgress(ctx,file,entry,nil)
}
func verifyCatalogFileProgress(ctx context.Context,file string,entry catalogEntry,progress func(ModelDownloadProgress))bool{
 f,e:=os.Open(file);if e!=nil{return false};defer f.Close()
 stat,e:=f.Stat();if e!=nil||!stat.Mode().IsRegular()||stat.Size()<=24||stat.Size()>entry.MaxBytes||entry.exactBytes>0&&stat.Size()!=entry.exactBytes{return false}
 h:=sha256.New()
 counter:=newModelProgressWriter(h,"checking-cache",stat.Size(),progress)
 n,e:=io.Copy(counter,io.LimitReader(engineContextReader{ctx,f},entry.MaxBytes+1));counter.emit()
 if e!=nil||n!=stat.Size()||hex.EncodeToString(h.Sum(nil))!=entry.digest{return false}
 _,e=readGGUFHeader(file)
 return e==nil
}
func downloadModelFile(ctx context.Context,client *http.Client,entry catalogEntry,root string)(string,error){
 return downloadModelFileProgress(ctx,client,entry,root,nil)
}
func downloadModelFileProgress(ctx context.Context,client *http.Client,entry catalogEntry,root string,progress func(ModelDownloadProgress))(string,error){
 if ctx.Err()!=nil{return "",ctx.Err()}
 if e:=os.MkdirAll(root,0700);e!=nil{return "",e}
 if cached,e:=findCatalogCache(ctx,entry,root,progress);e!=nil||cached!=""{return cached,e}
 notifyModelProgress(progress,ModelDownloadProgress{Phase:"connecting"})
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,entry.source,nil)
 if e!=nil||!allowedModelURL(req.URL){return "",errors.New("invalid model download source")}
 req.Header.Set("Accept-Encoding","identity")
 response,e:=client.Do(req);if e!=nil{return "",modelConnectionError(e)};defer response.Body.Close()
 if response.StatusCode!=200{return "",fmt.Errorf("model download HTTP status %d",response.StatusCode)}
 if response.ContentLength>entry.MaxBytes||entry.exactBytes>0&&response.ContentLength>=0&&response.ContentLength!=entry.exactBytes||response.Header.Get("Content-Encoding")!=""&&response.Header.Get("Content-Encoding")!="identity"{return "",errors.New("unexpected model response")}
 stage,e:=os.MkdirTemp(root,".model-download-");if e!=nil{return "",e}
 success:=false;defer func(){if !success{_ = os.RemoveAll(stage)}}()
 dest:=filepath.Join(stage,entry.filename)
 out,e:=os.OpenFile(dest,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return "",e}
 h:=sha256.New()
 total:=response.ContentLength;if total<=0{total=entry.exactBytes}
 counter:=newModelProgressWriter(io.MultiWriter(out,h),"downloading",total,progress)
 n,copyErr:=io.Copy(counter,io.LimitReader(engineContextReader{ctx,response.Body},entry.MaxBytes+1));counter.emit()
 // One bounded retry, only when the received representation has a strong
 // validator and the pinned model has an exact length. Never append a 200.
 if ctx.Err()==nil&&counter.writeErr==nil&&n>0&&n<entry.exactBytes&&total==entry.exactBytes{
  if tag:=strongModelETag(response.Header);tag!=""{
   _ = response.Body.Close()
   more,retryErr:=resumeModelTransfer(ctx,client,entry,n,tag,counter)
   n+=more;copyErr=retryErr;counter.emit()
  }
 }
 if ctx.Err()!=nil{_ = out.Close();return "",ctx.Err()}
 if copyErr!=nil{_ = out.Close();if counter.writeErr!=nil{return "",errors.New("model write failed; check free disk space and permissions")};return "",errors.New("model download interrupted; verified range retry unavailable or unsuccessful")}
 if n<=24||n>entry.MaxBytes||entry.exactBytes>0&&n!=entry.exactBytes||response.ContentLength>=0&&n!=response.ContentLength{_ = out.Close();return "",errors.New("model length mismatch")}
 notifyModelProgress(progress,ModelDownloadProgress{Phase:"verifying",Bytes:n,Total:n})
 if hex.EncodeToString(h.Sum(nil))!=entry.digest{_ = out.Close();return "",errors.New("model SHA-256 mismatch")}
 syncErr:=out.Sync();closeErr:=out.Close()
 if syncErr!=nil||closeErr!=nil{return "",errors.New("model write failed; check free disk space and permissions")}
 if _,e=readGGUFHeader(dest);e!=nil{return "",e}
 if e=ctx.Err();e!=nil{return "",e}
 // A unique directory name prevents replacing a previously downloaded model.
 final:=filepath.Join(root,entry.ID+"-"+strings.TrimPrefix(filepath.Base(stage),".model-download-"))
 if _,e=os.Lstat(final);!os.IsNotExist(e){return "",errors.New("model cache name collision")}
 if e=os.Rename(stage,final);e!=nil{return "",e}
 success=true;notifyModelProgress(progress,ModelDownloadProgress{Phase:"complete",Bytes:n,Total:n});return filepath.Join(final,entry.filename),nil
}
func DownloadCatalogGGUF(ctx context.Context,id,root string)(string,error){
 return DownloadCatalogGGUFWithProgress(ctx,id,root,nil)
}
func DownloadCatalogGGUFWithProgress(ctx context.Context,id,root string,progress func(ModelDownloadProgress))(string,error){
 for _,entry:=range catalog{
  if entry.ID!=id{continue}
  transport:=http.DefaultTransport.(*http.Transport).Clone();transport.Proxy=nil;transport.DisableCompression=true;defer transport.CloseIdleConnections()
  client:=&http.Client{Transport:transport,Timeout:29*time.Minute,CheckRedirect:checkModelRedirect}
  return downloadPersistentModel(ctx,client,entry,root,progress)
 }
 return "",errors.New("unknown catalog model")
}

func findCatalogCache(ctx context.Context,entry catalogEntry,root string,progress func(ModelDownloadProgress))(string,error){
 // Cache directories never overwrite old files, including damaged copies.
 // Read in bounded batches rather than silently ignoring entries after 1024.
 f,e:=os.Open(root);if e!=nil{return "",e};defer f.Close()
 const maxEntries=4096
 scanned:=0
 for {
  if e=ctx.Err();e!=nil{return "",e}
  dirs,readErr:=f.ReadDir(64)
  if readErr!=nil&&readErr!=io.EOF{return "",readErr}
  for _,d:=range dirs{
   if e=ctx.Err();e!=nil{return "",e}
   if scanned==maxEntries{return "",errors.New("model cache directory limit exceeded; select a smaller cache directory")};scanned++
   if !d.IsDir()||!strings.HasPrefix(d.Name(),entry.ID+"-"){continue}
   file:=filepath.Join(root,d.Name(),entry.filename)
   info,e:=os.Lstat(file);if e==nil&&info.Mode().IsRegular()&&verifyCatalogFileProgress(ctx,file,entry,progress){if ctx.Err()!=nil{return "",ctx.Err()};notifyModelProgress(progress,ModelDownloadProgress{Phase:"complete",Bytes:info.Size(),Total:info.Size()});return file,nil}
  }
  if readErr==io.EOF{return "",ctx.Err()}
 }
}
