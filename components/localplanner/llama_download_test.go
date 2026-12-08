package localplanner

import(
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "strings"
 "testing"
)
type downloadFixture func(*http.Request)(*http.Response,error)
func(f downloadFixture)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestReleaseURLPolicy(t *testing.T){
 for _,s:=range []string{pinnedLlamaURL,"https://release-assets.githubusercontent.com/x","https://objects.githubusercontent.com/x"}{u,e:=url.Parse(s);if e!=nil||!allowedReleaseURL(u){t.Fatal(s,e)}}
 for _,s:=range []string{"http://github.com/ggml-org/llama.cpp/releases/download/x/y","https://github.com.evil.example/ggml-org/llama.cpp/releases/download/x/y","https://github.com/other/releases/download/x/y","https://user@github.com/ggml-org/llama.cpp/releases/download/x/y","https://github.com:443/ggml-org/llama.cpp/releases/download/x/y","https://127.0.0.1/x"}{u,_:=url.Parse(s);if allowedReleaseURL(u){t.Fatal("accepted",s)}}
}
func TestDownloadCheckedZIP(t *testing.T){
 data:="fixture archive";sha:=fmt.Sprintf("%x",sha256.Sum256([]byte(data)))
 for _,mode:=range []string{"ok","hash","length","oversize","status","redirect","cancel"}{
  t.Run(mode,func(t *testing.T){
   dir:=t.TempDir();ctx,cancel:=context.WithCancel(context.Background());defer cancel()
   client:=&http.Client{CheckRedirect:checkReleaseRedirect,Transport:downloadFixture(func(r *http.Request)(*http.Response,error){
    if r.URL.Host!="github.com"{t.Fatal("unexpected network host")}
    res:=&http.Response{StatusCode:200,ContentLength:int64(len(data)),Header:make(http.Header),Body:io.NopCloser(strings.NewReader(data)),Request:r}
    switch mode{
    case "length":res.ContentLength++
    case "oversize":res.ContentLength=-1;res.Body=io.NopCloser(strings.NewReader(strings.Repeat("x",100)))
    case "status":res.StatusCode=500
    case "redirect":res.StatusCode=302;res.Header.Set("Location","https://evil.example/x")
    case "cancel":cancel()
    }
    return res,nil
   })}
   digest:=sha;if mode=="hash"{digest=strings.Repeat("0",64)}
   file,e:=downloadCheckedZIP(ctx,client,pinnedLlamaURL,digest,64,dir)
   if mode=="ok"{if e!=nil{t.Fatal(e)};raw,e:=os.ReadFile(file);if e!=nil||string(raw)!=data{t.Fatal(e)};_ = os.Remove(file)}else if e==nil{t.Fatal("bad download accepted")}
   entries,e:=os.ReadDir(dir);if e!=nil||len(entries)!=0{t.Fatal("temporary files leaked",entries,e)}
  })
 }
}
