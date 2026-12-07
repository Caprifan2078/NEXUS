package localplanner

import(
 "context"
 "errors"
 "fmt"
 "io"
 "net/http"
)
// A strong validator is a single quoted, bounded ASCII opaque tag. Reject
// weak validators, controls, whitespace, and combined header values.
func strongModelETag(h http.Header)string{
 values:=h.Values("ETag");if len(values)!=1{return ""}
 s:=values[0]
 if len(s)<3||len(s)>256||s[0]!='"'||s[len(s)-1]!='"'{return ""}
 for _,c:=range s[1:len(s)-1]{if c<0x21||c>0x7e||c=='"'{return ""}}
 return s
}
var errUnverifiedModelRange=errors.New("unverified range response")
func resumeModelTransfer(ctx context.Context,client *http.Client,entry catalogEntry,offset int64,tag string,counter *modelProgressWriter)(int64,error){
 if ctx.Err()!=nil{return 0,ctx.Err()}
 total:=entry.exactBytes
 if offset<=0||offset>=total||total>entry.MaxBytes||counter.bytes!=offset||counter.writeErr!=nil{return 0,errors.New("invalid resume offset")}
 counter.phase="resuming";counter.emit()
 req,e:=http.NewRequestWithContext(ctx,http.MethodGet,entry.source,nil)
 if e!=nil||!allowedModelURL(req.URL){return 0,errors.New("invalid resume source")}
 req.Header.Set("Accept-Encoding","identity")
 req.Header.Set("Range",fmt.Sprintf("bytes=%d-",offset));req.Header.Set("If-Range",tag)
 res,e:=client.Do(req);if e!=nil{return 0,modelConnectionError(e)};defer res.Body.Close()
 // A temporary HTTP failure says nothing about the previously verified
 // representation. Do not append its body or discard the saved prefix.
 if res.StatusCode==http.StatusRequestTimeout||res.StatusCode==http.StatusTooManyRequests||res.StatusCode>=500&&res.StatusCode<=599{return 0,fmt.Errorf("temporary model range HTTP status %d",res.StatusCode)}
 expected:=total-offset
 ranges:=res.Header.Values("Content-Range")
 if res.StatusCode!=http.StatusPartialContent||strongModelETag(res.Header)!=tag||len(ranges)!=1||ranges[0]!=fmt.Sprintf("bytes %d-%d/%d",offset,total-1,total)||res.ContentLength>=0&&res.ContentLength!=expected||res.Header.Get("Content-Encoding")!=""&&res.Header.Get("Content-Encoding")!="identity"{return 0,errUnverifiedModelRange}
 n,e:=io.Copy(counter,io.LimitReader(engineContextReader{ctx,res.Body},expected+1))
 if e!=nil{return n,e}
 if n!=expected{return n,errors.New("incomplete range")}
 return n,nil
}
