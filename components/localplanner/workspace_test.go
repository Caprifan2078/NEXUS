package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
type mockWorkspaceBackend struct{}
func(mockWorkspaceBackend)Models(context.Context)([]string,error){return []string{"test:local"},nil}
func(mockWorkspaceBackend)Diagnostics(context.Context)(Diagnostics,error){return Diagnostics{System:System(),Models:[]ModelInfo{{Name:"test:local",SizeBytes:100,Fit:"headroom"}},RuntimeModels:[]RuntimeModelInfo{{Name:"test:local",VRAMBytes:64,VRAMKnown:true,ContextLength:4096,ContextKnown:true}},RuntimeModelsKnown:true,Note:"test"},nil}
func(mockWorkspaceBackend)Benchmark(_ context.Context,model string)(BenchmarkResult,error){if model!="test:local"{return BenchmarkResult{},errors.New("unknown model")};return BenchmarkResult{Model:model,TotalDurationMs:10,LoadDurationMs:2,PromptTokens:12,PromptEvalDurationMs:1,OutputTokens:32,GenerationDurationMs:4,TokensPerSecond:8000},nil}
func(mockWorkspaceBackend)Generate(ctx context.Context,model,task string)(Plan,error){
 switch task{
 case "unsupported":return Plan{},ErrUnsupported
 case "invalid":return Plan{Schema:Schema,Steps:[]Step{{Tool:"shell"}}},nil
 case "failure":return Plan{},errors.New("mock failure")
 }
 return Plan{Schema:Schema,Steps:[]Step{{Tool:"search",Query:"hello"}}},nil
}
func(mockWorkspaceBackend)Chat(_ context.Context,model string,messages []ChatMessage)(ChatReply,error){
 if model!="test:local"||!validChat(messages){return ChatReply{},errors.New("invalid chat")}
 return ChatReply{Text:"chat answer",Truncated:true},nil
}
func TestWorkspace(t *testing.T){
 ws,e:=NewWorkspace([]byte("embedded page"),mockWorkspaceBackend{},"test:local",time.Second);if e!=nil{t.Fatal(e)}
 defer ws.Close();go ws.Serve()
 client:=&http.Client{Timeout:2*time.Second}
 res,e:=client.Get(ws.URL);if e!=nil{t.Fatal(e)}
 data,_:=io.ReadAll(res.Body);res.Body.Close()
 if res.StatusCode!=200||string(data)!="embedded page"||res.Header.Get("Cache-Control")!="no-store"{t.Fatal("invalid page")}
 origin:=strings.Split(ws.URL,"/session/")[0]
 token:=strings.Split(ws.URL,"/")[4]
 post:=func(path,body,orig,secret,host string)(int,[]byte){
  req,e:=http.NewRequest("POST",ws.URL+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
  req.Header.Set("Content-Type","application/json");req.Header.Set("Origin",orig);req.Header.Set("X-Nexus-Session",secret)
  if host!=""{req.Host=host}
  r,e:=client.Do(req);if e!=nil{t.Fatal(e)};defer r.Body.Close()
  b,e:=io.ReadAll(r.Body);if e!=nil{t.Fatal(e)};return r.StatusCode,b
 }
 status,b:=post("models","{}",origin,token,"");if status!=200||!strings.Contains(string(b),"test:local"){t.Fatalf("models %d %s",status,b)}
 status,b=post("diagnostics","{}",origin,token,"");if status!=200||!strings.Contains(string(b),`"fit":"headroom"`)||!strings.Contains(string(b),`"preferred":"test:local"`)||!strings.Contains(string(b),`"vramBytes":64`)||!strings.Contains(string(b),`"contextLength":4096`){t.Fatalf("diagnostics %d %s",status,b)}
 status,b=post("benchmark",`{"model":"test:local"}`,origin,token,"");if status!=200||!strings.Contains(string(b),`"tokensPerSecond":8000`){t.Fatalf("benchmark %d %s",status,b)}
 status,b=post("chat",`{"model":"test:local","messages":[{"role":"user","content":"hello"}]}`,origin,token,"")
 if status!=200||!strings.Contains(string(b),`"text":"chat answer"`)||!strings.Contains(string(b),`"truncated":true`){t.Fatalf("chat %d %s",status,b)}
 for _,test:=range []struct{path,body,origin,token,host string;code int}{
  {"chat",`{"model":"test:local","messages":[{"role":"user","content":"hello"}]}`,origin,"wrong","",403},
  {"chat",`{"model":"test:local","messages":[{"role":"system","content":"hello"}]}`,origin,token,"",400},
  {"chat",`{"model":"test:local","messages":[{"role":"user","content":"a"},{"role":"assistant","content":"b"}]}`,origin,token,"",400},
  {"chat",`{"model":"test:local","messages":[{"role":"user","content":"hello","tool_calls":[]}]}`,origin,token,"",400},
  {"chat",`{"model":"cloud:latest","messages":[{"role":"user","content":"hello"}]}`,origin,token,"",400},
  {"chat",`{"model":"test:local","messages":[{"role":"user","content":"`+strings.Repeat("a",8193)+`"}]}`,origin,token,"",400},
  {"models","{}","https://example.invalid",token,"",403},
  {"benchmark",`{"model":"cloud:latest"}`,origin,token,"",400},
  {"benchmark",`{"model":"test:local","extra":true}`,origin,token,"",400},
  {"models","{}",origin,"wrong","",403},
  {"models","{}",origin,token,"example.invalid",404},
  {"models",`{"x":1}`,origin,token,"",400},
  {"plan",`{"task":"x","task":"y","model":"test:local"}`,origin,token,"",400},
  {"plan",`{"task":"x","model":"cloud:latest"}`,origin,token,"",400},
  {"plan",`{"task":"unsupported","model":"test:local"}`,origin,token,"",422},
  {"plan",`{"task":"invalid","model":"test:local"}`,origin,token,"",502},
  {"plan",`{"task":"failure","model":"test:local"}`,origin,token,"",502},
  {"plan",strings.Repeat("x",16385),origin,token,"",413},
 }{if code,_:=post(test.path,test.body,test.origin,test.token,test.host);code!=test.code{t.Errorf("%s: got %d want %d",test.body[:min(len(test.body),50)],code,test.code)}}
 status,b=post("plan",`{"task":"find hello","model":"test:local"}`,origin,token,"")
 if status!=200{t.Fatalf("plan %d %s",status,b)}
 var envelope struct{Plan json.RawMessage}
 if e=json.Unmarshal(b,&envelope);e!=nil{t.Fatal(e)}
 p,e:=ParsePlan(envelope.Plan);if e!=nil||len(p.Steps)!=1||p.Steps[0].Query!="hello"{t.Fatalf("plan: %+v %v",p,e)}
}

func TestWorkspaceNextRequestDuringResponse(t *testing.T){
 ws,e:=NewWorkspaceWithStore([]byte("page"),mockWorkspaceBackend{},"test:local",time.Second,nil,nil,NewChatStore(t.TempDir()));if e!=nil{t.Fatal(e)}
 defer ws.Close()
 origin:=strings.Split(ws.URL,"/session/")[0];token:=strings.Split(ws.URL,"/")[4]
 request:=func(route,body string)*http.Request{
  req:=httptest.NewRequest("POST",ws.URL+route,strings.NewReader(body))
  req.Header.Set("Content-Type","application/json");req.Header.Set("Origin",origin);req.Header.Set("X-Nexus-Session",token)
  return req
 }
 for _,tc:=range []struct{route,body string;code int}{
  {"models","{}",200},
  {"diagnostics","{}",200},
  {"benchmark",`{"model":"test:local"}`,200},
  {"chat",`{"model":"test:local","messages":[{"role":"user","content":"hello"}]}`,200},
  {"plan",`{"task":"find hello","model":"test:local"}`,200},
  {"plan",`{"task":"unsupported","model":"test:local"}`,422},
  {"plan",`{"task":"invalid","model":"test:local"}`,502},
  {"plan",`{"task":"failure","model":"test:local"}`,502},
  {"chat-store-list","{}",200},
  {"chat-store-load",`{"id":"invalid"}`,400},
 }{t.Run(tc.route+"/"+tc.body,func(t *testing.T){
  rec:=httptest.NewRecorder()
  checked:=false
  writer:=checkingWorkspaceWriter{rec,func(){
   if checked{return};checked=true
   // The next request arrives while the first is publishing its response.
   // Select the same resource group to exercise actual handler wiring.
   route:="models";if strings.HasPrefix(tc.route,"chat-store-"){route="chat-store-list"}
   next:=httptest.NewRecorder();ws.server.Handler.ServeHTTP(next,request(route,"{}"))
   if next.Code!=200{t.Fatalf("next request rejected: %d %s",next.Code,next.Body.String())}
  }}
  ws.server.Handler.ServeHTTP(writer,request(tc.route,tc.body))
  if !checked||rec.Code!=tc.code{t.Fatal(checked,rec.Code,rec.Body.String())}
 })}
}
