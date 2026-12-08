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
type brokenSuffix struct{reader *bytes.Reader}
func(b *brokenSuffix)Read(p []byte)(int,error){n,e:=b.reader.Read(p);if e==io.EOF{return n,io.ErrUnexpectedEOF};return n,e}
func(b *brokenSuffix)Close()error{return nil}

func TestModelRangeRecovery(t *testing.T){
 raw:=fixtureGGUF("resume fixture")
 entry:=catalogEntry{CatalogModel:CatalogModel{ID:"test",MaxBytes:1024},source:catalog[0].source,digest:fmt.Sprintf("%x",sha256.Sum256(raw)),filename:"model.gguf",exactBytes:int64(len(raw))}
 for _,mode:=range []string{"ok","weak","missing","changed","full","bad-range","bad-total","bad-length","bad-hash","again-broken","cancel"}{
  t.Run(mode,func(t *testing.T){
   ctx,cancel:=context.WithCancel(context.Background());defer cancel()
   root:=t.TempDir();calls:=0;offset:=len(raw)/2;tag:="\"version-1\""
   events:=[]ModelDownloadProgress{}
   client:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
    calls++;h:=make(http.Header);h.Set("ETag",tag)
    res:=&http.Response{StatusCode:200,ContentLength:int64(len(raw)),Header:h,Request:req}
    if calls==1{
     if req.Header.Get("Range")!=""{t.Fatal("unexpected initial range")}
     if mode=="weak"{h.Set("ETag","W/"+tag)};if mode=="missing"{h.Del("ETag")}
     res.Body=&brokenSuffix{bytes.NewReader(raw[:offset])}
     return res,nil
    }
    if calls!=2||req.Header.Get("Range")!=fmt.Sprintf("bytes=%d-",offset)||req.Header.Get("If-Range")!=tag{t.Fatal("invalid resume headers")}
    suffix:=append([]byte(nil),raw[offset:]...)
    res.StatusCode=206;res.ContentLength=int64(len(suffix));h.Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",offset,len(raw)-1,len(raw)))
    switch mode{
    case "changed":h.Set("ETag","\"version-2\"")
    case "full":res.StatusCode=200;res.ContentLength=int64(len(raw));suffix=raw
    case "bad-range":h.Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",offset-1,len(raw)-1,len(raw)))
    case "bad-total":h.Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",offset,len(raw)-1,len(raw)+1))
    case "bad-length":res.ContentLength++
    case "bad-hash":suffix[len(suffix)-1]^=1
    }
    res.Body=io.NopCloser(bytes.NewReader(suffix));if mode=="again-broken"{res.Body=&brokenSuffix{bytes.NewReader(suffix[:1])}}
    return res,nil
   })}
   file,e:=downloadModelFileProgress(ctx,client,entry,root,func(p ModelDownloadProgress){
    events=append(events,p);if mode=="cancel"&&p.Phase=="resuming"{cancel()}
   })
   if mode=="ok"{
    if e!=nil||calls!=2||!verifyCatalogFile(ctx,file,entry){t.Fatal(file,e,calls)}
    found:=false;for _,p:=range events{if p.Phase=="resuming"&&p.Bytes==int64(offset){found=true}}
    if !found{t.Fatal("resume progress missing")}
   }else{
    if e==nil{t.Fatal("bad resume accepted")}
    if mode=="weak"||mode=="missing"{if calls!=1{t.Fatal("retried without validator")}}
    if mode=="bad-hash"&&!strings.Contains(e.Error(),"SHA-256"){t.Fatal(e)}
    dirs,e:=os.ReadDir(root);if e!=nil||len(dirs)!=0{t.Fatal("staging leaked",dirs,e)}
    for _,p:=range events{if p.Phase=="complete"{t.Fatal("bad resume marked complete")}}
   }
  })
 }
}
