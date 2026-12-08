package localplanner

import (
 "context"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

func TestChatFailureClassification(t *testing.T){
 for _,tt:=range []struct{name string;err error;status int;hint string}{
  {"deadline",fmt.Errorf("private path: %w",context.DeadlineExceeded),504,"не успела"},
  {"cancel",context.Canceled,502,"Не удалось"},
  {"generic",errors.New("private upstream body"),502,"Не удалось"},
  {"upstream timeout",&localEngineHTTPError{408},504,"не успела"},
  {"gateway timeout",&localEngineHTTPError{504},504,"не успела"},
  {"busy",fmt.Errorf("private: %w",&localEngineHTTPError{429}),429,"занят"},
  {"size",&localEngineHTTPError{413},413,"размер запроса"},
  {"bad request",&localEngineHTTPError{400},502,"отклонил запрос"},
  {"unprocessable",&localEngineHTTPError{422},502,"отклонил запрос"},
  {"unavailable",&localEngineHTTPError{503},503,"временно недоступен"},
  {"internal",&localEngineHTTPError{500},502,"Не удалось"},
  {"redirect",&localEngineHTTPError{302},502,"Не удалось"},
 }{t.Run(tt.name,func(t *testing.T){
  status,message:=chatFailure(tt.err)
  if status!=tt.status||!strings.Contains(message,tt.hint)||strings.Contains(message,"private"){t.Fatal(status,message)}
 })}
}

func TestChatUpstreamFailureThroughWorkspace(t *testing.T){
 for _,engine:=range []string{"ollama","llama"}{
  for _,tt:=range []struct{status,want int;hint string}{
   {400,502,"отклонил запрос"},{408,504,"не успела"},{413,413,"размер запроса"},
   {429,429,"занят"},{503,503,"временно недоступен"},{504,504,"не успела"},{500,502,"Не удалось"},
  }{t.Run(fmt.Sprintf("%s/%d",engine,tt.status),func(t *testing.T){
   c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
    switch r.URL.Path{
    case "/api/tags":fmt.Fprint(w,`{"models":[{"name":"local-gguf"}]}`)
    case "/v1/models":fmt.Fprint(w,`{"data":[{"id":"local-gguf"}]}`)
    case "/api/chat","/v1/chat/completions":http.Error(w,"private upstream body and secret",tt.status)
    default:w.WriteHeader(404)
    }
   },2*time.Second)
   var backend Backend=c;if engine=="llama"{backend=&LlamaClient{transport:c}}
   ws,e:=NewWorkspace([]byte("page"),backend,"local-gguf",2*time.Second);if e!=nil{t.Fatal(e)};defer ws.Close()
   request:=func(route,body string)*httptest.ResponseRecorder{
    req:=httptest.NewRequest("POST",ws.URL+route,strings.NewReader(body))
    req.Header.Set("Content-Type","application/json")
    req.Header.Set("Origin",strings.Split(ws.URL,"/session/")[0])
    req.Header.Set("X-Nexus-Session",strings.Split(ws.URL,"/")[4])
    rec:=httptest.NewRecorder();ws.server.Handler.ServeHTTP(rec,req);return rec
   }
   rec:=request("chat",`{"model":"local-gguf","messages":[{"role":"user","content":"private draft"}]}`)
   if rec.Code!=tt.want||!strings.Contains(rec.Body.String(),tt.hint)||strings.Contains(rec.Body.String(),"private")||strings.Contains(rec.Body.String(),"secret"){t.Fatal(rec.Code,rec.Body.String())}
   // A failed upstream request must not leak the inference slot.
   if next:=request("models","{}");next.Code!=200{t.Fatal(next.Code,next.Body.String())}
  })}
 }
}

func TestLlamaDiscoveryDeadlinePreserved(t *testing.T){
 c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
  time.Sleep(100*time.Millisecond)
  fmt.Fprint(w,`{"data":[{"id":"local-gguf"}]}`)
 },time.Second)
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Millisecond);defer cancel()
 _,e:=(&LlamaClient{transport:c}).Chat(ctx,"local-gguf",[]ChatMessage{{Role:"user",Content:"hello"}})
 if e==nil{t.Fatal("expected deadline")}
 if status,message:=chatFailure(e);status!=504{t.Fatal(status,message,e)}
}
