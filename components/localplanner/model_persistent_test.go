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

func TestPersistentCompletePrefixAndManifest(t *testing.T){
 raw:=fixtureGGUF("complete prefix")
 entry:=catalogEntry{CatalogModel:CatalogModel{ID:"test",MaxBytes:1024},source:catalog[0].source,digest:fmt.Sprintf("%x",sha256.Sum256(raw)),filename:"model.gguf",exactBytes:int64(len(raw))}
 for _,mode:=range []string{"complete","manifest changed","oversized","missing manifest"}{
  t.Run(mode,func(t *testing.T){
   root:=t.TempDir();dir:=filepath.Join(root,".partial-"+entry.ID+"-"+entry.digest)
   if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
   data:=raw;if mode=="oversized"{data=append(append([]byte{},raw...),0)}
   if e:=os.WriteFile(filepath.Join(dir,"model.part"),data,0600);e!=nil{t.Fatal(e)}
   if mode!="missing manifest"{
    manifest:=entry;if mode=="manifest changed"{manifest.source+="x"}
    if e:=writePartialManifest(filepath.Join(dir,"manifest"),manifest,"\"rev\"");e!=nil{t.Fatal(e)}
   }
   requests:=0
   client:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
    requests++;if req.Header.Get("Range")!=""{t.Fatal("invalid prefix reused")}
    return &http.Response{StatusCode:200,ContentLength:int64(len(raw)),Header:make(http.Header),Body:io.NopCloser(bytes.NewReader(raw)),Request:req},nil
   })}
   file,e:=downloadPersistentModel(context.Background(),client,entry,root,nil)
   want:=1;if mode=="complete"{want=0}
   if e!=nil||requests!=want||!verifyCatalogFile(context.Background(),file,entry){t.Fatal(file,e,requests)}
  })
 }
}

func TestPersistentRangeHTTPFailurePolicy(t *testing.T){
 raw:=fixtureGGUF("temporary range failure")
 entry:=catalogEntry{CatalogModel:CatalogModel{ID:"test",MaxBytes:1024},source:catalog[0].source,digest:fmt.Sprintf("%x",sha256.Sum256(raw)),filename:"model.gguf",exactBytes:int64(len(raw))}
 tag:="\"revision\"";offset:=len(raw)/2
 for _,tc:=range []struct{status int;keep bool}{{408,true},{429,true},{500,true},{502,true},{503,true},{504,true},{200,false},{404,false},{412,false},{416,false}}{
  t.Run(fmt.Sprint(tc.status),func(t *testing.T){
   root:=t.TempDir();dir:=filepath.Join(root,".partial-"+entry.ID+"-"+entry.digest)
   if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
   part:=filepath.Join(dir,"model.part");meta:=filepath.Join(dir,"manifest")
   if e:=os.WriteFile(part,raw[:offset],0600);e!=nil{t.Fatal(e)}
   if e:=writePartialManifest(meta,entry,tag);e!=nil{t.Fatal(e)}
   calls:=0
   failed:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
    calls++;if req.Header.Get("Range")!=fmt.Sprintf("bytes=%d-",offset)||req.Header.Get("If-Range")!=tag{t.Fatal("range headers missing")}
    return &http.Response{StatusCode:tc.status,Header:make(http.Header),Body:io.NopCloser(strings.NewReader("untrusted body")),Request:req},nil
   })}
   if file,e:=downloadPersistentModel(context.Background(),failed,entry,root,nil);e==nil||file!=""||calls!=1{t.Fatal("unexpected publication or retry",file,e,calls)}
   if !tc.keep{
    for _,p:=range []string{part,meta}{if _,e:=os.Stat(p);!os.IsNotExist(e){t.Fatal("invalid partial retained",p,e)}}
    return
   }
   got,e:=os.ReadFile(part);if e!=nil||!bytes.Equal(got,raw[:offset]){t.Fatal("partial was lost or modified",e)}
   if gotTag,e:=readPartialManifest(meta,entry);e!=nil||gotTag!=tag{t.Fatal("manifest lost",e)}
   successful:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
    calls++;if req.Header.Get("Range")!=fmt.Sprintf("bytes=%d-",offset)||req.Header.Get("If-Range")!=tag{t.Fatal("retry restarted full download")}
    h:=make(http.Header);h.Set("ETag",tag);h.Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",offset,len(raw)-1,len(raw)))
    return &http.Response{StatusCode:206,ContentLength:int64(len(raw)-offset),Header:h,Body:io.NopCloser(bytes.NewReader(raw[offset:])),Request:req},nil
   })}
   file,e:=downloadPersistentModel(context.Background(),successful,entry,root,nil)
   if e!=nil||calls!=2||!verifyCatalogFile(context.Background(),file,entry){t.Fatal("resume failed",file,e,calls)}
  })
 }
}
