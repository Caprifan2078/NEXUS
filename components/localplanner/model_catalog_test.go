package localplanner

import(
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestCatalogModelPolicy(t *testing.T){
 for _,entry:=range catalog{
  u,e:=url.Parse(entry.source);if e!=nil||!allowedModelURL(u)||len(entry.digest)!=64||entry.MaxBytes<=0||entry.exactBytes>entry.MaxBytes{t.Fatal(entry,e)}
 }
 for _,raw:=range []string{"http://huggingface.co/Qwen/a/resolve/b","https://huggingface.co/other/a/resolve/b","https://cas-bridge.xethub.hf.co.evil.example/a","https://huggingface.co:443/Qwen/a/resolve/b","https://user@huggingface.co/Qwen/a/resolve/b"}{
  u,_:=url.Parse(raw);if allowedModelURL(u){t.Fatal(raw)}
 }
 if _,e:=DownloadCatalogGGUF(context.Background(),"unknown",t.TempDir());e==nil{t.Fatal("unknown model accepted")}
}
func TestCatalogCacheAndDownload(t *testing.T){
 raw:=fixtureGGUF("catalog fixture")
 entry:=catalogEntry{CatalogModel:CatalogModel{ID:"test",MaxBytes:1024},source:catalog[0].source,digest:fmt.Sprintf("%x",sha256.Sum256(raw)),filename:"model.gguf",exactBytes:int64(len(raw))}
 root:=t.TempDir();calls:=0
 client:=&http.Client{Transport:downloadFixture(func(r *http.Request)(*http.Response,error){
  calls++;return &http.Response{StatusCode:200,ContentLength:int64(len(raw)),Header:make(http.Header),Body:io.NopCloser(bytes.NewReader(raw)),Request:r},nil
 })}
 ctx:=context.Background()
 first,e:=downloadModelFile(ctx,client,entry,root);if e!=nil||calls!=1{t.Fatal(first,e,calls)}
 again,e:=downloadModelFile(ctx,client,entry,root);if e!=nil||again!=first||calls!=1{t.Fatal(again,e,calls)}
 if e=os.WriteFile(first,[]byte("corrupt"),0600);e!=nil{t.Fatal(e)}
 repaired,e:=downloadModelFile(ctx,client,entry,root);if e!=nil||repaired==first||calls!=2{t.Fatal(repaired,e,calls)}
 if !verifyCatalogFile(ctx,repaired,entry){t.Fatal("bad replacement")}
 old,e:=os.ReadFile(first);if e!=nil||string(old)!="corrupt"{t.Fatal("old cache overwritten")}
 bad:=entry;bad.ID="bad";bad.digest=strings.Repeat("0",64)
 if _,e=downloadModelFile(ctx,client,bad,root);e==nil{t.Fatal("hash mismatch accepted")}
 dirs,e:=os.ReadDir(root);if e!=nil||len(dirs)!=2{t.Fatal("leaked staging",dirs,e)}
 for _,d:=range dirs{if !filepath.IsAbs(filepath.Join(root,d.Name())){t.Fatal(d.Name())}}
 canceled,cancel:=context.WithCancel(ctx);cancel()
 if _,e=downloadModelFile(canceled,client,entry,root);e==nil{t.Fatal("cancel ignored")}
}
