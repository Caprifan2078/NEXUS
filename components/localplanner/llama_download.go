package localplanner

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "io"
 "net/http"
 "net/url"
 "os"
 "strings"
 "time"
)

// Explicitly pinned upstream Windows CPU release. Source:
// https://github.com/ggml-org/llama.cpp/attestations/74548823
const PinnedLlamaVersion="b12894"
const pinnedLlamaURL="https://github.com/ggml-org/llama.cpp/releases/download/b12894/llama-b12894-bin-win-cpu-x64.zip"
const pinnedLlamaSHA="98ce6d0a8b081afd9fc5b89f2af9ead030fc4ea9d54957eddd778e573c7ae52f"

func allowedReleaseURL(u *url.URL)bool{
 if u==nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||u.Fragment!=""{return false}
 switch strings.ToLower(u.Hostname()){
 case "github.com":return strings.HasPrefix(u.Path,"/ggml-org/llama.cpp/releases/download/")
 case "release-assets.githubusercontent.com","objects.githubusercontent.com":return true
 default:return false
 }
}
func checkReleaseRedirect(req *http.Request,via []*http.Request)error{
 if len(via)>4||!allowedReleaseURL(req.URL){return errors.New("unapproved release redirect")}
 return nil
}
func downloadCheckedZIP(ctx context.Context,client *http.Client,source,digest string,limit int64,dir string)(string,error){
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,source,nil)
 if e!=nil||!allowedReleaseURL(req.URL)||limit<=0{return "",errors.New("invalid download settings")}
 req.Header.Set("Accept","application/octet-stream");req.Header.Set("Accept-Encoding","identity")
 response,e:=client.Do(req);if e!=nil{return "",errors.New("release download failed")};defer response.Body.Close()
 if response.StatusCode!=http.StatusOK||response.ContentLength>limit||response.Header.Get("Content-Encoding")!=""&&response.Header.Get("Content-Encoding")!="identity"{return "",errors.New("unexpected release response")}
 f,e:=os.CreateTemp(dir,".llama-download-*.zip");if e!=nil{return "",e}
 name:=f.Name();success:=false;defer func(){_ = f.Close();if !success{_ = os.Remove(name)}}()
 h:=sha256.New()
 n,e:=io.Copy(io.MultiWriter(f,h),io.LimitReader(engineContextReader{ctx,response.Body},limit+1))
 if e!=nil||n<=0||n>limit||response.ContentLength>=0&&n!=response.ContentLength||hex.EncodeToString(h.Sum(nil))!=digest{return "",errors.New("release size or SHA-256 mismatch")}
 if e=f.Sync();e!=nil{return "",e};if e=f.Close();e!=nil{return "",e}
 if e=ctx.Err();e!=nil{return "",e}
 success=true;return name,nil
}
func DownloadPinnedLlama(ctx context.Context,root string)(string,error){
 if e:=ctx.Err();e!=nil{return "",e}
 if e:=os.MkdirAll(root,0700);e!=nil{return "",e}
 transport:=http.DefaultTransport.(*http.Transport).Clone();transport.Proxy=nil;transport.DisableCompression=true;defer transport.CloseIdleConnections()
 client:=&http.Client{Transport:transport,Timeout:6*time.Minute,CheckRedirect:checkReleaseRedirect}
 file,e:=downloadCheckedZIP(ctx,client,pinnedLlamaURL,pinnedLlamaSHA,maxEngineZIP,root);if e!=nil{return "",e}
 defer os.Remove(file)
 return InstallLlamaZIP(ctx,file,root)
}
