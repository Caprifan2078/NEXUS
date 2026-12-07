//go:build linux || windows
package localplanner

import(
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestPersistentModelAcrossCalls(t *testing.T){
 raw:=fixtureGGUF("persistent fixture")
 entry:=catalogEntry{CatalogModel:CatalogModel{ID:"test",MaxBytes:1024},source:catalog[0].source,digest:fmt.Sprintf("%x",sha256.Sum256(raw)),filename:"model.gguf",exactBytes:int64(len(raw))}
 tag:="\"revision\"";offset:=len(raw)/2
 for _,mode:=range []string{"ok","changed","corrupt-prefix","no-tag","lock","cancel"}{
  t.Run(mode,func(t *testing.T){
   root:=t.TempDir()
   dir:=filepath.Join(root,".partial-"+entry.ID+"-"+entry.digest)
   calls:=0
   firstCtx,cancel:=context.WithCancel(context.Background());defer cancel()
   first:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
    calls++
    if calls>1{return nil,io.ErrUnexpectedEOF}
    h:=make(http.Header);if mode!="no-tag"{h.Set("ETag",tag)}
    return &http.Response{StatusCode:200,ContentLength:int64(len(raw)),Header:h,Body:&brokenSuffix{bytes.NewReader(raw[:offset])},Request:req},nil
   })}
   if _,e:=downloadPersistentModel(firstCtx,first,entry,root,func(p ModelDownloadProgress){if mode=="cancel"&&p.Bytes==int64(offset){cancel()}});e==nil{t.Fatal("partial published")}
   part:=filepath.Join(dir,"model.part")
   if mode=="no-tag"{if _,e:=os.Stat(part);!os.IsNotExist(e){t.Fatal("unvalidated partial retained")};return}
   info,e:=os.Stat(part);if e!=nil||info.Size()!=int64(offset){t.Fatal("prefix not retained",info,e)}
   if mode=="corrupt-prefix"{f,e:=os.OpenFile(part,os.O_RDWR,0600);if e!=nil{t.Fatal(e)};_,e=f.WriteAt([]byte("X"),25);f.Close();if e!=nil{t.Fatal(e)}}
   if mode=="lock"{
    unlock,e:=lockRecoveryFile(filepath.Join(dir,".lock"));if e!=nil{t.Fatal(e)};defer unlock()
    if _,e=downloadPersistentModel(context.Background(),first,entry,root,nil);e==nil{t.Fatal("competing downloader accepted")};return
   }
   requests:=0
   second:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
    requests++
    if req.Header.Get("Range")!=fmt.Sprintf("bytes=%d-",offset)||req.Header.Get("If-Range")!=tag{t.Fatal("missing resume headers")}
    h:=make(http.Header);h.Set("ETag",tag);if mode=="changed"{h.Set("ETag","\"changed\"")}
    h.Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",offset,len(raw)-1,len(raw)))
    return &http.Response{StatusCode:206,ContentLength:int64(len(raw)-offset),Header:h,Body:io.NopCloser(bytes.NewReader(raw[offset:])),Request:req},nil
   })}
   file,e:=downloadPersistentModel(context.Background(),second,entry,root,nil)
   if mode=="changed"||mode=="corrupt-prefix"{
    if e==nil||requests!=1{t.Fatal("bad partial accepted",e)}
    if mode=="corrupt-prefix"&&!strings.Contains(e.Error(),"SHA-256"){t.Fatal(e)}
    if _,e=os.Stat(part);!os.IsNotExist(e){t.Fatal("bad partial not discarded")};return
   }
   if e!=nil||requests!=1||!verifyCatalogFile(context.Background(),file,entry){t.Fatal(file,e,requests)}
   again,e:=downloadPersistentModel(context.Background(),second,entry,root,nil)
   if e!=nil||again!=file||requests!=1{t.Fatal("cache reuse failed",again,e,requests)}
  })
 }
}
