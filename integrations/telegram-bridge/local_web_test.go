package main

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestLocalWeb(t *testing.T){
 calls:=0
 w,err:=newLocalWeb("127.0.0.1:12345","<meta content='"+tokenMarker+"'>",func(context.Context)([]string,error){return []string{"test:latest"},nil},func(_ context.Context,model,question string,route bool)(string,error){
  calls++;if route{return "notes; forbidden",nil};return "<svg onload=alert(1)>",nil
 })
 if err!=nil{t.Fatal(err)}
 req:=func(method,path,host,origin,token,ctype,body string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,"http://127.0.0.1:12345"+path,strings.NewReader(body));r.Host=host
  r.Header.Set("Origin",origin);r.Header.Set("X-Nexus-Token",token);r.Header.Set("Content-Type",ctype)
  rr:=httptest.NewRecorder();w.ServeHTTP(rr,r);return rr
 }
 host:=w.host;origin:="http://"+host;good:="application/json"
 body:= "{\"model\":\"test:latest\",\"question\":\"Привет\"}"
 for _,tc:=range []struct{name,method,path,host,origin,token,ctype,body string;status int}{
  {"host","POST","/api/ask","evil.test",origin,w.token,good,body,403},
  {"origin","POST","/api/ask",host,"https://evil.test",w.token,good,body,403},
  {"no origin","POST","/api/ask",host,"",w.token,good,body,403},
  {"token","POST","/api/ask",host,origin,"wrong",good,body,403},
  {"method","GET","/api/ask",host,origin,w.token,good,body,405},
  {"type","POST","/api/ask",host,origin,w.token,"text/plain",body,415},
  {"invalid utf8","POST","/api/ask",host,origin,w.token,good,"{\"model\":\"test:latest\",\"question\":\"\xff\"}",400},
  {"unknown","POST","/api/ask",host,origin,w.token,good,"{\"other\":1}",400},
  {"trailing","POST","/api/ask",host,origin,w.token,good,body+" {}",400},
  {"oversized","POST","/api/ask",host,origin,w.token,good,strings.Repeat("x",22000),400},
  {"cloud","POST","/api/ask",host,origin,w.token,good,"{\"model\":\"remote:cloud\",\"question\":\"x\"}",400},
  {"not installed","POST","/api/ask",host,origin,w.token,good,"{\"model\":\"other\",\"question\":\"x\"}",400},
  {"route limit","POST","/api/route",host,origin,w.token,good,"{\"model\":\"test:latest\",\"question\":\""+strings.Repeat("я",301)+"\"}",400},
  {"unknown endpoint","POST","/api/shell",host,origin,w.token,good,body,404},
 }{t.Run(tc.name,func(t *testing.T){if rr:=req(tc.method,tc.path,tc.host,tc.origin,tc.token,tc.ctype,tc.body);rr.Code!=tc.status{t.Fatalf("%d: %s",rr.Code,rr.Body)}})}
 if calls!=0{t.Fatal("rejected request called model")}
 rr:=req("GET","/",host,"","","","");if rr.Code!=200||!strings.Contains(rr.Body.String(),w.token)||strings.Contains(rr.Body.String(),tokenMarker){t.Fatal("page token")}
 rr=req("POST","/api/models",host,origin,w.token,good,"{}");if rr.Code!=200||!strings.Contains(rr.Body.String(),"test:latest"){t.Fatal(rr.Body)}
 rr=req("POST","/api/route",host,origin,w.token,good,body);if rr.Code!=200||!strings.Contains(rr.Body.String(),"manual"){t.Fatal(rr.Body)}
 rr=req("POST","/api/ask",host,origin,w.token,good,body);var out map[string]string;if rr.Code!=200||json.Unmarshal(rr.Body.Bytes(),&out)!=nil||out["answer"]!="<svg onload=alert(1)>"{t.Fatal(rr.Body)}
 w.slot<-struct{}{};rr=req("POST","/api/ask",host,origin,w.token,good,body);<-w.slot
 if rr.Code!=http.StatusTooManyRequests||calls!=2{t.Fatal(rr.Code,calls)}
}

func TestPDFAssetAllowlist(t *testing.T){
 w,err:=newLocalWeb("127.0.0.1:12345","<meta content='"+tokenMarker+"'>",nil,nil)
 if err!=nil{t.Fatal(err)}
 get:=func(method,path,host string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,"http://127.0.0.1:12345"+path,nil);r.Host=host
  rr:=httptest.NewRecorder();w.ServeHTTP(rr,r);return rr
 }
 if get("GET","/pdf.mjs",w.host).Code!=404{t.Fatal("disabled asset exposed")}
 w.pdfMain,w.pdfWorker,w.pdfLicense="main fixture","worker fixture","license fixture"
 for _,tc:=range []struct{path,body string}{{"/pdf.mjs","main fixture"},{"/pdf.worker.mjs","worker fixture"},{"/LICENSE.txt","license fixture"}}{
  rr:=get("GET",tc.path,w.host)
  if rr.Code!=200||rr.Body.String()!=tc.body||!strings.Contains(rr.Header().Get("Content-Security-Policy"),"connect-src 'none'"){t.Fatal(tc.path,rr.Code,rr.Body)}
  if get("POST",tc.path,w.host).Code!=404||get("GET",tc.path,"evil.test").Code!=403{t.Fatal("asset access check")}
 }
 if get("GET","/secret",w.host).Code!=404{t.Fatal("unexpected file access")}
}

func TestSemanticWeb(t *testing.T){
 w,err:=newLocalWeb("127.0.0.1:12345","<meta content='"+tokenMarker+"'>",func(context.Context)([]string,error){return []string{"embed:latest"},nil},nil)
 if err!=nil{t.Fatal(err)}
 calls:=0
 w.semantic=func(_ context.Context,model,question string,candidates []string)([]semanticHit,error){
  calls++;if model!="embed:latest"||question!="q"||len(candidates)!=2{t.Fatal("unexpected inputs")}
  return []semanticHit{{1,0.9},{0,0.1}},nil
 }
 req:=func(origin,token,body string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest("POST","http://"+w.host+"/api/semantic",strings.NewReader(body))
  r.Header.Set("Origin",origin);r.Header.Set("X-Nexus-Token",token);r.Header.Set("Content-Type","application/json")
  rr:=httptest.NewRecorder();w.ServeHTTP(rr,r);return rr
 }
 origin:="http://"+w.host
 good:="{\"model\":\"embed:latest\",\"question\":\"q\",\"candidates\":[\"a\",\"b\"]}"
 if req("http://evil.test",w.token,good).Code!=403||req(origin,"wrong",good).Code!=403{t.Fatal("unauthorized embedding")}
 for _,bad:=range []string{"{}",good+" {}",strings.Replace(good,"embed:latest","remote:cloud",1),strings.Replace(good,"embed:latest","missing",1),strings.Replace(good,"\"a\",\"b\"","\"\"",1),strings.Repeat("x",70000)}{
  if req(origin,w.token,bad).Code!=400{t.Fatal("bad request accepted")}
 }
 w.slot<-struct{}{};if req(origin,w.token,good).Code!=429{t.Fatal("busy")};<-w.slot
 if calls!=0{t.Fatal("rejected request called model")}
 rr:=req(origin,w.token,good)
 var result struct{Hits []semanticHit}
 if rr.Code!=200||json.Unmarshal(rr.Body.Bytes(),&result)!=nil||len(result.Hits)!=2||result.Hits[0].Index!=1||calls!=1{t.Fatal(rr.Code,rr.Body,calls)}
}
