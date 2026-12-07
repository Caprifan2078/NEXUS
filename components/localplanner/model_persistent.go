package localplanner

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
)
var partialID=regexp.MustCompile("^[a-z0-9-]{1,40}$")
var errInvalidPartialManifest=errors.New("invalid partial manifest")

func partialManifestPrefix(entry catalogEntry)string{
 return entry.source+"\n"+entry.digest+"\n"+strconv.FormatInt(entry.exactBytes,10)+"\n"
}
func readPartialManifest(path string,entry catalogEntry)(string,error){
 f,e:=openRegularPartial(path,os.O_RDONLY);if e!=nil{return "",e};defer f.Close()
 info,e:=f.Stat();if e!=nil{return "",e};if info.Size()>2048{return "",errInvalidPartialManifest}
 raw,e:=io.ReadAll(io.LimitReader(f,2049));if e!=nil{return "",e};if int64(len(raw))!=info.Size(){return "",errors.New("partial manifest changed during read")}
 prefix:=partialManifestPrefix(entry)
 if !strings.HasPrefix(string(raw),prefix){return "",fmt.Errorf("%w: belongs to another revision",errInvalidPartialManifest)}
 tag:=strings.TrimPrefix(string(raw),prefix)
 if strongModelETag(http.Header{"Etag":[]string{tag}})!=tag||tag==""{return "",fmt.Errorf("%w: invalid validator",errInvalidPartialManifest)}
 return tag,nil
}
// Reject links and nonregular files. The cache belongs to the current OS user.
func openRegularPartial(path string,flags int)(*os.File,error){
 info,e:=os.Lstat(path);if e!=nil{return nil,e}
 if !info.Mode().IsRegular(){return nil,errors.New("unsafe partial file")}
 f,e:=os.OpenFile(path,flags,0600);if e!=nil{return nil,e}
 opened,e:=f.Stat();if e!=nil||!os.SameFile(info,opened){f.Close();return nil,errors.New("partial file changed")}
 return f,nil
}
func removeRegularPartial(path string)error{
 info,e:=os.Lstat(path);if os.IsNotExist(e){return nil};if e!=nil{return e}
 if !info.Mode().IsRegular(){return errors.New("unsafe partial file")}
 return os.Remove(path)
}
func resetPartial(part,meta string)error{
 if e:=removeRegularPartial(part);e!=nil{return e}
 return removeRegularPartial(meta)
}
func writePartialManifest(path string,entry catalogEntry,tag string)error{
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return e}
 _,e=f.WriteString(partialManifestPrefix(entry)+tag)
 if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce}
 if e!=nil{_ = removeRegularPartial(path)}
 return e
}

func downloadPersistentModel(ctx context.Context,client *http.Client,entry catalogEntry,root string,progress func(ModelDownloadProgress))(string,error){
 if e:=ctx.Err();e!=nil{return "",e}
 decoded,e:=hex.DecodeString(entry.digest)
 if !partialID.MatchString(entry.ID)||e!=nil||len(decoded)!=32||entry.exactBytes<=24||entry.exactBytes>entry.MaxBytes||filepath.Base(entry.filename)!=entry.filename||strings.ContainsAny(entry.filename,"\\/:"){return "",errors.New("invalid pinned model manifest")}
 if e=os.MkdirAll(root,0700);e!=nil{return "",e}
 if info,e:=os.Lstat(root);e!=nil||!info.IsDir()||info.Mode()&os.ModeSymlink!=0{return "",errors.New("unsafe model cache")}
 dir:=filepath.Join(root,".partial-"+entry.ID+"-"+entry.digest)
 if e=os.MkdirAll(dir,0700);e!=nil{return "",e}
 if info,e:=os.Lstat(dir);e!=nil||!info.IsDir()||info.Mode()&os.ModeSymlink!=0{return "",errors.New("unsafe partial directory")}
 unlock,e:=lockRecoveryFile(filepath.Join(dir,".lock"));if e!=nil{return "",errors.New("model download already active or cache lock unavailable")};defer unlock()
 part,meta:=filepath.Join(dir,"model.part"),filepath.Join(dir,"manifest")
 if cached,e:=findCatalogCache(ctx,entry,root,progress);e!=nil||cached!=""{
  if cached!=""{_ = resetPartial(part,meta)}
  return cached,e
 }
 tag,metaErr:=readPartialManifest(meta,entry)
 // Missing or demonstrably invalid metadata can be reset; transient I/O
 // or permission failures must never delete a potentially valid prefix.
 if metaErr!=nil&&!os.IsNotExist(metaErr)&&!errors.Is(metaErr,errInvalidPartialManifest){return "",errors.New("cannot read partial manifest; check access and retry")}
 var out *os.File
 var offset int64
 if metaErr==nil{
  out,e=openRegularPartial(part,os.O_RDWR)
  if e==nil{
   info,statErr:=out.Stat()
   if statErr!=nil{out.Close();return "",errors.New("cannot inspect partial model; check access and retry")}
   if info.Size()>0&&info.Size()<=entry.exactBytes{offset=info.Size()}else{out.Close();out=nil}
  }else if !os.IsNotExist(e){return "",errors.New("cannot open partial model; check access and retry")}
 }
 if offset==0{
  if e=resetPartial(part,meta);e!=nil{return "",e}
  tag=""
 }
 h:=sha256.New()
 var counter *modelProgressWriter
 discard:=false
 // Preserve only a bounded, validator-backed prefix. The full hash is
 // always recomputed on the next launch, including after an unclean exit.
 defer func(){
  if out!=nil{_ = out.Close()}
  if discard||tag==""{_ = resetPartial(part,meta)}
 }()
 if offset>0{
  prefix:=newModelProgressWriter(h,"checking-partial",offset,progress)
  n,e:=io.Copy(prefix,io.LimitReader(engineContextReader{ctx,out},offset));prefix.emit()
  if e!=nil||n!=offset{return "",errors.New("partial read interrupted")}
  if _,e=out.Seek(offset,io.SeekStart);e!=nil{return "",e}
  counter=newModelProgressWriter(io.MultiWriter(out,h),"resuming",entry.exactBytes,nil)
  counter.progress=progress;counter.bytes=offset;counter.speedBase=offset;counter.emit()
 }else{
  notifyModelProgress(progress,ModelDownloadProgress{Phase:"connecting"})
  req,e:=http.NewRequestWithContext(ctx,http.MethodGet,entry.source,nil);if e!=nil||!allowedModelURL(req.URL){return "",errors.New("invalid model source")}
  req.Header.Set("Accept-Encoding","identity")
  res,e:=client.Do(req);if e!=nil{return "",modelConnectionError(e)}
  if res.StatusCode!=200||res.ContentLength>=0&&res.ContentLength!=entry.exactBytes||res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{res.Body.Close();return "",errors.New("unexpected model response")}
  tag=strongModelETag(res.Header)
  if tag!=""{if e=writePartialManifest(meta,entry,tag);e!=nil{res.Body.Close();return "",e}}
  out,e=os.OpenFile(part,os.O_CREATE|os.O_EXCL|os.O_RDWR,0600);if e!=nil{res.Body.Close();return "",e}
  counter=newModelProgressWriter(io.MultiWriter(out,h),"downloading",entry.exactBytes,progress)
  _,e=io.Copy(counter,io.LimitReader(engineContextReader{ctx,res.Body},entry.exactBytes+1));_ = res.Body.Close();counter.emit()
  if counter.writeErr!=nil{discard=!rollbackModelWrite(out,counter,tag);return "",errors.New("model write failed; check disk space")}
  if counter.bytes>entry.exactBytes{discard=true;return "",errors.New("model length mismatch")}
  if ctx.Err()!=nil{_ = out.Sync();return "",ctx.Err()}
  if e!=nil&&counter.bytes==entry.exactBytes{discard=true;return "",errors.New("model transfer incomplete")}
  if counter.bytes<entry.exactBytes&&tag==""{return "",errors.New("model download interrupted; no resumable validator")}
 }
 if counter.bytes<entry.exactBytes{
  if counter.bytes==0{discard=true;return "",errors.New("empty model transfer")}
  _,e=resumeModelTransfer(ctx,client,entry,counter.bytes,tag,counter);counter.emit()
  if counter.writeErr!=nil{discard=!rollbackModelWrite(out,counter,tag);return "",errors.New("model write failed; check disk space")}
  if counter.bytes>entry.exactBytes||errors.Is(e,errUnverifiedModelRange){discard=true;return "",errors.New("partial rejected; select the model again to restart")}
  if e!=nil{_ = out.Sync();if ctx.Err()!=nil{return "",ctx.Err()};return "",errors.New("model transfer interrupted; partial retained for next launch")}
 }
 if ctx.Err()!=nil{_ = out.Sync();return "",ctx.Err()}
 if counter.bytes!=entry.exactBytes{discard=true;return "",errors.New("model length mismatch")}
 notifyModelProgress(progress,ModelDownloadProgress{Phase:"verifying",Bytes:counter.bytes,Total:entry.exactBytes})
 if hex.EncodeToString(h.Sum(nil))!=entry.digest{discard=true;return "",errors.New("model SHA-256 mismatch; partial discarded")}
 if e=out.Sync();e!=nil{return "",errors.New("model disk sync failed")}
 if e=out.Close();e!=nil{return "",e};out=nil
 if _,e=readGGUFHeader(part);e!=nil{discard=true;return "",e}
 if e=ctx.Err();e!=nil{return "",e}
 final,e:=os.MkdirTemp(root,entry.ID+"-");if e!=nil{return "",e}
 dest:=filepath.Join(final,entry.filename)
 if e=os.Rename(part,dest);e!=nil{_ = os.Remove(final);return "",fmt.Errorf("model publication failed")}
 _ = removeRegularPartial(meta)
 notifyModelProgress(progress,ModelDownloadProgress{Phase:"complete",Bytes:entry.exactBytes,Total:entry.exactBytes})
 return dest,nil
}
