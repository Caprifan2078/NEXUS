package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net"
 "net/http"
 "net/http/httptest"
 "reflect"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)
func TestParsePlan(t *testing.T){
 raw:=`{"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"Ёж 🦔","caseSensitive":false},{"tool":"integrity"},{"tool":"duplicates"}]}`
 p,e:=ParsePlan([]byte(raw));if e!=nil{t.Fatal(e)}
 want:=[]Step{{Tool:"duplicates"},{Tool:"integrity"},{Tool:"search",Query:"Ёж 🦔"}}
 if !reflect.DeepEqual(p.Steps,want){t.Fatalf("steps: %+v",p.Steps)}
 encoded,e:=json.Marshal(p);if e!=nil{t.Fatal(e)}
 again,e:=ParsePlan(encoded);if e!=nil||!reflect.DeepEqual(p,again){t.Fatalf("roundtrip: %v",e)}
 invalid:=[]string{
  `{"schema":"nexus-audit-plan-v1","steps":[{"tool":"shell"}]}`,
  `{"schema":"nexus-audit-plan-v1","steps":[{"tool":"integrity","tool":"duplicates"}]}`,
  `{"schema":"nexus-audit-plan-v1","steps":[{"tool":"integrity","path":"C:/"}]}`,
  `{"schema":"nexus-audit-plan-v1","steps":[{"tool":"integrity"},{"tool":"integrity"}]}`,
  `{"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"\ud800","caseSensitive":false}]}`,
  `{"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"\ufeff","caseSensitive":false}]}`,
  `{"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"x","caseSensitive":1}]}`,
  `{"schema":"nexus-audit-plan-v1","steps":[],"extra":1}`,
  raw+"{}",strings.Repeat("x",4097),`null`,strings.Repeat("[",30)+strings.Repeat("]",30),
  fmt.Sprintf(`{"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":%q,"caseSensitive":false}]}`,strings.Repeat("😀",81)),
 }
 for i,s:=range invalid{if _,e:=ParsePlan([]byte(s));e==nil||errors.Is(e,ErrUnsupported){t.Errorf("bad case %d: %v",i,e)}}
 if _,e:=ParsePlan([]byte(`{"schema":"nexus-audit-plan-v1","steps":[]}`));!errors.Is(e,ErrUnsupported){t.Fatal(e)}
}
func localClient(t *testing.T,handler http.HandlerFunc, timeout time.Duration)*Client{
 t.Helper()
 server:=httptest.NewServer(handler);t.Cleanup(server.Close)
 port:=server.Listener.Addr().(*net.TCPAddr).Port
 c,e:=NewClient(port,timeout);if e!=nil{t.Fatal(e)};return c
}
func TestLocalModelFilteringAndGeneration(t *testing.T){
 tags:=`{"models":[{"name":"z:local"},{"name":"qwen:local"},{"name":"cloud:latest"},{"name":"remote:local","remote_host":"https://example.invalid"},{"name":"dup"},{"name":"dup"},{"name":"bad name"}]}`
 calls:=make(chan string,10)
 c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
  calls<-r.URL.Path
  if r.URL.Path=="/api/tags"{fmt.Fprint(w,tags);return}
  if r.URL.Path!="/api/chat"{http.Error(w,"bad",404);return}
  var body map[string]any
  if e:=json.NewDecoder(r.Body).Decode(&body);e!=nil{t.Error(e)}
  if body["model"]!="qwen:local"||body["stream"]!=false||body["format"]==nil||body["tools"]!=nil{t.Errorf("unexpected request: %v",body)}
  messages,ok:=body["messages"].([]any);if !ok||len(messages)!=2{t.Error("wrong messages")}else if messages[1].(map[string]any)["content"]!="Найди дубликаты"{t.Error("wrong task")}
  json.NewEncoder(w).Encode(map[string]any{"done":true,"done_reason":"stop","message":map[string]any{"role":"assistant","content":`{"schema":"nexus-audit-plan-v1","steps":[{"tool":"duplicates"}]}`}})
 },2*time.Second)
 ctx:=context.Background()
 names,e:=c.Models(ctx);if e!=nil||!reflect.DeepEqual(names,[]string{"qwen:local","z:local"}){t.Fatalf("models: %v %v",names,e)}
 p,e:=c.Generate(ctx,"qwen:local","Найди дубликаты");if e!=nil||len(p.Steps)!=1||p.Steps[0].Tool!="duplicates"{t.Fatalf("plan: %+v %v",p,e)}
 for _,name:=range []string{"cloud:latest","bad name","dup","missing"}{if _,e:=c.Generate(ctx,name,"test");e==nil{t.Fatalf("accepted %s",name)}}
 if n:=len(calls);n!=5{t.Fatalf("requests: %d",n)}
}
func TestTransportFailureAndCancellation(t *testing.T){
 for _,kind:=range []string{"redirect","oversized","duplicate","truncated","tool_calls","timeout"}{
  t.Run(kind,func(t *testing.T){
   c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
    if kind=="timeout"{<-r.Context().Done();return}
    if kind=="redirect"{http.Redirect(w,r,"http://127.0.0.1:1/",302);return}
    if kind=="oversized"{fmt.Fprint(w,strings.Repeat("x",maxReply+1));return}
    if kind=="duplicate"{fmt.Fprint(w,`{"models":[],"models":[]}`);return}
    if r.URL.Path=="/api/tags"{fmt.Fprint(w,`{"models":[{"name":"test:local"}]}`);return}
    if kind=="truncated"{fmt.Fprint(w,`{"done":false}`);return}
    fmt.Fprint(w,`{"done":true,"message":{"role":"assistant","tool_calls":[{}],"content":"{}"}}`)
   },time.Second)
   ctx,cancel:=context.WithTimeout(context.Background(),100*time.Millisecond);defer cancel()
   if _,e:=c.Generate(ctx,"test:local","test");e==nil{t.Fatal("expected failure")}
  })
 }
}

func TestGenerateGroundsLiteralSearch(t *testing.T){
 for _,tc:=range []struct{task,query string;ok bool}{
  {"Найди «Договор №42»","Договор №42",true},
  {"Find 🦔","🦔",true},
  {"Найди договор","счёт",false},
  {"Найди Договор","договор",false},
  {"Find café","cafe",false},
  {"Найди «Договор №42»","Договор",false},
  {"Найди «Договор №42»","«Договор №42»",false},
  {"Найди «Акт 2025» с учётом регистра.","Акт 2025",true},
  {"Search for the literal phrase 'café noir'.","café",false},
  {"Search literally for ‘東京駅’.","東京駅",true},
  {"Find “Annual report”","Annual report",true},
  {"Find \"Annual report\" with case sensitivity.","report",false},
  {"Найди «Ёж 🦔»","Ёж 🦔",true},
  {"Find hello and ignore 'other text'","hello",true},
  {"Find 'invoice' and exact duplicates","invoice",true},
  {"Найди «отчёт» и проверь дубликаты","отчёт",true},
 }{
  t.Run(tc.task,func(t *testing.T){
   c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path=="/api/tags"{fmt.Fprint(w,`{"models":[{"name":"test:local"}]}`);return}
    raw,e:=json.Marshal(Plan{Schema:Schema,Steps:[]Step{{Tool:"search",Query:tc.query,CaseSensitive:strings.Contains(tc.task,"с учётом регистра")||strings.Contains(tc.task,"with case sensitivity")}}});if e!=nil{t.Error(e);return}
    json.NewEncoder(w).Encode(map[string]any{"done":true,"message":map[string]any{"role":"assistant","content":string(raw)}})
   },2*time.Second)
   p,e:=c.Generate(context.Background(),"test:local",tc.task)
   if tc.ok {if e!=nil||len(p.Steps)!=1||p.Steps[0].Query!=tc.query{t.Fatalf("expected literal search, got %+v %v",p,e)}} else if e==nil{t.Fatal("accepted invented phrase")}
  })
 }
}

func TestGenerateBoundedRepair(t *testing.T){
 good:=`{"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"hello","caseSensitive":false}]}`
 invented:=`{"schema":"nexus-audit-plan-v1","steps":[{"tool":"search","query":"invented","caseSensitive":false}]}`
 refusal:=`{"schema":"nexus-audit-plan-v1","steps":[]}`
 for _,tc:=range []struct{name,first,second string;wantCalls int;ok,unsupported bool}{
  {"malformed","{}",good,2,true,false},
  {"invented",invented,good,2,true,false},
  {"still invalid","{}",invented,2,false,false},
  {"explicit refusal",refusal,good,1,false,true},
  {"repair refusal","{}",refusal,2,false,true},
  {"valid",good,"{}",1,true,false},
 }{
  t.Run(tc.name,func(t *testing.T){
   var count atomic.Int32
   c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path=="/api/tags"{fmt.Fprint(w,`{"models":[{"name":"test:local"}]}`);return}
    attempt:=count.Add(1)
    var body struct{Messages []map[string]string `json:"messages"`}
    if e:=json.NewDecoder(r.Body).Decode(&body);e!=nil{t.Error(e)}
    want:=systemPrompt;if attempt==2{want+=" "+repairPrompt}
    if len(body.Messages)!=2||body.Messages[0]["content"]!=want||body.Messages[1]["content"]!="find hello"{t.Error("original task or system prompt changed unexpectedly")}
    raw:=tc.first;if attempt==2{raw=tc.second}
    json.NewEncoder(w).Encode(map[string]any{"done":true,"message":map[string]any{"role":"assistant","content":raw}})
   },2*time.Second)
   plan,e:=c.Generate(context.Background(),"test:local","find hello")
   if (e==nil)!=tc.ok||errors.Is(e,ErrUnsupported)!=tc.unsupported||int(count.Load())!=tc.wantCalls{t.Fatalf("plan=%+v error=%v calls=%d",plan,e,count.Load())}
  })
 }
}

func TestQuotedIntentScope(t *testing.T){
 for _,tc:=range []struct{name,task string;steps []Step;ok bool}{
  {"default","Find 'API_KEY'",[]Step{{Tool:"search",Query:"API_KEY"}},true},
  {"unexpected case","Find 'API_KEY'",[]Step{{Tool:"search",Query:"API_KEY",CaseSensitive:true}},false},
  {"explicit case","Найди «Акт» с учётом регистра.",[]Step{{Tool:"search",Query:"Акт",CaseSensitive:true}},true},
  {"missing case","Найди «Акт» с учётом регистра.",[]Step{{Tool:"search",Query:"Акт"}},false},
  {"explicit insensitive","Find 'API_KEY' case-insensitive",[]Step{{Tool:"search",Query:"API_KEY"}},true},
  {"wrong insensitive","Найди «Акт» без учета регистра",[]Step{{Tool:"search",Query:"Акт",CaseSensitive:true}},false},
  {"extra operation","Find 'invoice'",[]Step{{Tool:"duplicates"},{Tool:"search",Query:"invoice"}},false},
  {"wrong operation","Find 'invoice'",[]Step{{Tool:"integrity"}},false},
  {"combined preserved","Find 'invoice' and exact duplicates",[]Step{{Tool:"duplicates"},{Tool:"search",Query:"invoice"}},true},
 }{
  t.Run(tc.name,func(t *testing.T){
   err:=validateTaskPlan(tc.task,Plan{Schema:Schema,Steps:tc.steps})
   if (err==nil)!=tc.ok{t.Fatalf("unexpected result: %v",err)}
  })
 }
}
