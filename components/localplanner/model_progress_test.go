package localplanner

import(
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "os"
 "strings"
 "testing"
)
type interruptedModelBody struct{sent bool}
func(b *interruptedModelBody)Read(p []byte)(int,error){
 if b.sent{return 0,io.ErrUnexpectedEOF}
 b.sent=true;return copy(p,[]byte("GGUF unfinished data")),nil
}
func(b *interruptedModelBody)Close()error{return nil}

func TestModelProgressAndInterruptedTransfer(t *testing.T){
 raw:=fixtureGGUF("progress fixture")
 entry:=catalogEntry{CatalogModel:CatalogModel{ID:"test",MaxBytes:1024},source:catalog[0].source,digest:fmt.Sprintf("%x",sha256.Sum256(raw)),filename:"model.gguf",exactBytes:int64(len(raw))}
 for _,mode:=range []string{"ok","interrupted","cancel","hash"}{
  t.Run(mode,func(t *testing.T){
   root:=t.TempDir();ctx,cancel:=context.WithCancel(context.Background());defer cancel()
   events:=[]ModelDownloadProgress{}
   target:=entry;if mode=="hash"{target.digest=strings.Repeat("0",64)}
   client:=&http.Client{Transport:downloadFixture(func(r *http.Request)(*http.Response,error){
    var body io.ReadCloser=io.NopCloser(bytes.NewReader(raw));if mode=="interrupted"{body=&interruptedModelBody{}}
    return &http.Response{StatusCode:200,ContentLength:int64(len(raw)),Header:make(http.Header),Body:body,Request:r},nil
   })}
   file,e:=downloadModelFileProgress(ctx,client,target,root,func(p ModelDownloadProgress){
    events=append(events,p)
    if mode=="cancel"&&p.Phase=="downloading"{cancel()}
   })
   if mode=="ok"{
    if e!=nil||!verifyCatalogFile(ctx,file,entry){t.Fatal(file,e)}
    last:=events[len(events)-1];if last.Phase!="complete"||last.Bytes!=int64(len(raw)){t.Fatal(events)}
    seen:=false;for _,p:=range events{if p.Phase=="downloading"&&p.Bytes==int64(len(raw))&&p.Total==int64(len(raw)){seen=true}}
    if !seen{t.Fatal("missing byte progress",events)}
    events=nil
    if _,e=downloadModelFileProgress(ctx,client,entry,root,func(p ModelDownloadProgress){events=append(events,p)});e!=nil{t.Fatal(e)}
    if events[0].Phase!="checking-cache"||events[len(events)-1].Phase!="complete"{t.Fatal(events)}
   }else{
    if e==nil{t.Fatal("bad transfer accepted")}
    if mode=="interrupted"&&!strings.Contains(e.Error(),"interrupted"){t.Fatal(e)}
    if mode=="hash"&&!strings.Contains(e.Error(),"SHA-256"){t.Fatal(e)}
    entries,e:=os.ReadDir(root);if e!=nil||len(entries)!=0{t.Fatal("temporary download leaked",entries,e)}
    for _,p:=range events{if p.Phase=="complete"{t.Fatal("bad transfer reported complete")}}
   }
  })
 }
}
