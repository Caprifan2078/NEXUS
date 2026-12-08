package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "reflect"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestManagedChatBudget(t *testing.T){
 for _,tt:=range []struct{
  name string
  contextSize,countStatus,countBody,max,status int
 }{
  {"external",0,200,0,1024,200},
  {"normal",8192,200,42,1024,200},
  {"dense",8192,200,7439,752,200},
  {"last-token",4096,200,4094,1,200},
  {"full",4096,200,4095,0,413},
  {"overflow",4096,200,7439,0,413},
  {"unsupported",8192,404,0,1024,200},
  {"method-unavailable",8192,405,0,1024,200},
  {"not-implemented",8192,501,0,1024,200},
  {"malformed",8192,200,0,0,502},
  {"unauthorized",8192,401,0,0,502},
  {"busy",8192,429,0,0,429},
  {"unavailable",8192,503,0,0,503},
  {"redirect",8192,302,0,0,502},
  {"bad-request",8192,400,0,0,502},
 }{t.Run(tt.name,func(t *testing.T){
  var mu sync.Mutex
  var routes []string
  var generated map[string]any
  var counted map[string]any
  c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
   mu.Lock();defer mu.Unlock()
   routes=append(routes,r.URL.Path)
   if r.Header.Get("Authorization")!="Bearer test-secret"{t.Error("missing authorization")}
   switch r.URL.Path{
   case "/v1/models":
    fmt.Fprint(w,`{"data":[{"id":"local-gguf"}]}`)
   case "/v1/chat/completions/input_tokens":
    if e:=json.NewDecoder(r.Body).Decode(&counted);e!=nil{t.Error(e)}
    if tt.countStatus==302{w.Header().Set("Location","http://127.0.0.1:1/")}
    w.WriteHeader(tt.countStatus)
    if tt.countStatus==200{fmt.Fprintf(w,`{"object":"response.input_tokens","input_tokens":%d}`,tt.countBody)}else{fmt.Fprint(w,"private error")}
   case "/v1/chat/completions":
    if e:=json.NewDecoder(r.Body).Decode(&generated);e!=nil{t.Error(e)}
    fmt.Fprint(w,`{"model":"local-gguf","choices":[{"finish_reason":"length","message":{"role":"assistant","content":"Ответ"}}]}`)
   default:t.Error("unexpected route",r.URL.Path);w.WriteHeader(404)
   }
  },time.Second);c.apiKey="test-secret"
  client:=&LlamaClient{transport:c,managedContext:tt.contextSize}
  messages:=[]ChatMessage{{Role:"user",Content:"Запомни код W17"},{Role:"assistant",Content:"W17"},{Role:"user",Content:"Какой код?"}}
  reply,e:=client.Chat(context.Background(),"local-gguf",messages)
  if tt.status==200{if e!=nil||reply.Text!="Ответ"||!reply.Truncated{t.Fatal(reply,e)}}else{
   if e==nil{t.Fatal("expected failure")}
   status,description:=chatFailure(e)
   if status!=tt.status||strings.Contains(description,"private"){t.Fatal(status,description)}
  }
  mu.Lock();defer mu.Unlock()
  want:=[]string{"/v1/models"}
  if tt.contextSize!=0{want=append(want,"/v1/chat/completions/input_tokens")}
  if tt.status==200{want=append(want,"/v1/chat/completions")}
  if !reflect.DeepEqual(routes,want){t.Fatal(routes,want)}
  check:=func(body map[string]any,max int){
   raw,_:=json.Marshal(body["messages"]);var actual []ChatMessage
   if e:=json.Unmarshal(raw,&actual);e!=nil||len(body)!=4||body["model"]!="local-gguf"||body["stream"]!=false||body["max_tokens"]!=float64(max)||!reflect.DeepEqual(actual,messages){t.Fatal(body,e)}
  }
  if tt.contextSize!=0{check(counted,1024)}
  if tt.status==200{check(generated,tt.max)}
 })}
}

func TestManagedChatBudgetDeadline(t *testing.T){
 var mu sync.Mutex;generated:=false
 c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/v1/models":fmt.Fprint(w,`{"data":[{"id":"local-gguf"}]}`)
  case "/v1/chat/completions/input_tokens":select{case <-r.Context().Done():case <-time.After(500*time.Millisecond):}
  default:mu.Lock();generated=true;mu.Unlock();w.WriteHeader(500)
  }
 },time.Second)
 ctx,cancel:=context.WithTimeout(context.Background(),100*time.Millisecond);defer cancel()
 _,e:=(&LlamaClient{transport:c,managedContext:8192}).Chat(ctx,"local-gguf",[]ChatMessage{{Role:"user",Content:"hello"}})
 if !errors.Is(e,context.DeadlineExceeded){t.Fatal(e)}
 mu.Lock();defer mu.Unlock();if generated{t.Fatal("inference after deadline")}
}
