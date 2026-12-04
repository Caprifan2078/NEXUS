package main
import("context";"encoding/json";"fmt";"net/http";"net/http/httptest";"strings";"testing";"time";"unicode/utf8")
func TestValidation(t *testing.T){
 for _,x:=range []string{"http://127.0.0.1:11434","http://[::1]:11434"}{if _,e:=NewOllama(x);e!=nil{t.Fatal(e)}}
 for _,x:=range []string{"https://127.0.0.1:11434","http://example.com:11434","http://0.0.0.0:11434","http://127.0.0.1"}{if _,e:=NewOllama(x);e==nil{t.Fatalf("accepted %s",x)}}
 if _,e:=parseIDs("123, 456,123");e!=nil{t.Fatal(e)}
 for _,x:=range []string{"","abc","-123","1,nope"}{if _,e:=parseIDs(x);e==nil{t.Fatalf("accepted %s",x)}}
 if !validToken("12345:ABC_def-12345678901234567890")||validToken("bad/token"){t.Fatal("token validation")}
 if validModel("remote:cloud"){t.Fatal("cloud model accepted")}
}
func TestUpdatesAndPrivateChatDiscovery(t *testing.T){
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if (r.URL.Query().Get("offset")!="7"&&r.URL.Query().Get("offset")!="0")||r.URL.Query().Get("timeout")!="1"{t.Errorf("query %v",r.URL.Query())}
  w.Header().Set("Content-Type","application/json")
  fmt.Fprint(w,`{"ok":true,"result":[{"update_id":7,"message":{"chat":{"id":123,"type":"private"},"text":"secret"}},{"update_id":8,"message":{"chat":{"id":456,"type":"group"},"text":"group"}}]}`)
 }));defer s.Close()
 tg:=telegramTest(s.URL,"token",s.Client());u,e:=tg.updates(context.Background(),7,1);if e!=nil||len(u)!=2{t.Fatalf("%v %v",u,e)}
 ids,e:=tg.Discover(context.Background());if e!=nil||len(ids)!=1||ids[0]!=123{t.Fatalf("%v %v",ids,e)}
}
func TestUnauthorizedAndGroupIgnored(t *testing.T){
 sends,calls:=0,0
 ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if strings.HasSuffix(r.URL.Path,"/sendMessage"){sends++};w.Header().Set("Content-Type","application/json");fmt.Fprint(w,`{"ok":true,"result":true}`)}));defer ts.Close()
 os:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){calls++;w.Header().Set("Content-Type","application/json");fmt.Fprint(w,`{"models":[{"name":"qwen3:4b"}]}`)}));defer os.Close()
 b:=NewBridge(telegramTest(ts.URL,"token",ts.Client()),ollamaTest(os.URL,os.Client()),map[int64]bool{123:true},"qwen3:4b")
 _=b.handle(context.Background(),Update{Message:&Message{Chat:Chat{999,"private"},Text:"hello"}})
 _=b.handle(context.Background(),Update{Message:&Message{Chat:Chat{123,"group"},Text:"hello"}})
 if sends!=0||calls!=0{t.Fatalf("unauthorized calls: telegram=%d model=%d",sends,calls)}
}
func TestModelSelectionAndBoundedNoToolChat(t *testing.T){
 var got chatReq;var sent []string
 ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasSuffix(r.URL.Path,"/sendMessage"){var m map[string]any;_=json.NewDecoder(r.Body).Decode(&m);sent=append(sent,m["text"].(string))}
  w.Header().Set("Content-Type","application/json");fmt.Fprint(w,`{"ok":true,"result":true}`)
 }));defer ts.Close()
 os:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json")
  if r.URL.Path=="/api/tags"{fmt.Fprint(w,`{"models":[{"name":"qwen3:4b"},{"name":"gemma3:4b"},{"name":"remote:cloud"}]}`);return}
  _=json.NewDecoder(r.Body).Decode(&got);fmt.Fprint(w,`{"done":true,"message":{"role":"assistant","content":"Ответ"}}`)
 }));defer os.Close()
 b:=NewBridge(telegramTest(ts.URL,"token",ts.Client()),ollamaTest(os.URL,os.Client()),map[int64]bool{123:true},"qwen3:4b")
 _=b.handle(context.Background(),Update{Message:&Message{Chat:Chat{123,"private"},Text:"/model gemma3:4b"}})
 for i:=0;i<8;i++{if e:=b.handle(context.Background(),Update{Message:&Message{Chat:Chat{123,"private"},Text:fmt.Sprintf("вопрос %d",i)}});e!=nil{t.Fatal(e)}}
 if b.model(123)!="gemma3:4b"||len(b.history[123])!=maxHistory{t.Fatal("model selection/history")}
 if got.Model!="gemma3:4b"||got.Stream||got.Tools!=nil||len(got.Messages)!=maxHistory+2{t.Fatalf("unsafe chat request: %+v",got)}
}
func TestCompareAtMostThreeModels(t *testing.T){
 calls:=[]string{};sends:=0
 ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){sends++;w.Header().Set("Content-Type","application/json");fmt.Fprint(w,`{"ok":true,"result":true}`)}));defer ts.Close()
 os:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");if r.URL.Path=="/api/tags"{fmt.Fprint(w,`{"models":[{"name":"a:1"},{"name":"b:1"},{"name":"c:1"},{"name":"d:1"}]}`);return};var x chatReq;_=json.NewDecoder(r.Body).Decode(&x);calls=append(calls,x.Model);fmt.Fprint(w,`{"done":true,"message":{"role":"assistant","content":"ok"}}`)}));defer os.Close()
 b:=NewBridge(telegramTest(ts.URL,"token",ts.Client()),ollamaTest(os.URL,os.Client()),map[int64]bool{1:true},"d:1")
 if e:=b.compare(context.Background(),1,"same question");e!=nil{t.Fatal(e)}
 if strings.Join(calls,",")!="d:1,a:1,b:1"||sends!=5{t.Fatalf("calls=%v sends=%d",calls,sends)}
}
func TestTextSplittingAndWebhookGuard(t *testing.T){
 original:=strings.Repeat("ёж🙂\n",1200);parts:=splitText(original);if len(parts)<2{t.Fatal("not split")}
 joined:="";for _,p:=range parts{if utf8.RuneCountInString(p)>maxChunk||!utf8.ValidString(p){t.Fatal("invalid chunk")};joined+=p}
 if strings.TrimSpace(joined)!=strings.TrimSpace(original){t.Fatal("text changed")}
 calls:=0;tgS:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){calls++;w.Header().Set("Content-Type","application/json");if strings.HasSuffix(r.URL.Path,"/getMe"){fmt.Fprint(w,`{"ok":true,"result":{"is_bot":true}}`)}else{fmt.Fprint(w,`{"ok":true,"result":{"url":"https://example.test/hook"}}`)}}));defer tgS.Close()
 oS:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");fmt.Fprint(w,`{"models":[{"name":"qwen3:4b"}]}`)}));defer oS.Close()
 b:=NewBridge(telegramTest(tgS.URL,"token",tgS.Client()),ollamaTest(oS.URL,oS.Client()),map[int64]bool{1:true},"qwen3:4b")
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
 if e:=b.Run(ctx);e==nil||!strings.Contains(e.Error(),"webhook"){t.Fatalf("expected webhook guard: %v",e)}
 if calls!=2{t.Fatalf("unexpected Telegram calls: %d",calls)}
}

func TestLocalTransportNeverUsesProxy(t *testing.T){
 o,e:=NewOllama("http://127.0.0.1:11434");if e!=nil{t.Fatal(e)};tr,ok:=o.http.Transport.(*http.Transport);if !ok||tr.Proxy!=nil{t.Fatal("local model transport must not use a proxy")}
}

func TestEmojiAndHistoryBudget(t *testing.T){
 original:=strings.Repeat("🙂",4000);parts:=splitText(original);if len(parts)<3||strings.Join(parts,"")!=original{t.Fatal("emoji split changed text")}
 for _,p:=range parts{units:=0;for _,r:=range p{units++;if r>0xffff{units++}};if units>maxChunk{t.Fatal("UTF-16 budget exceeded")}}
 h:=[]Msg{{"user","old"},{"assistant",strings.Repeat("а",12000)},{"user","новый"},{"assistant","ответ"}}
 got:=recentHistory(h,20);if len(got)!=2||got[0].Content!="новый"{t.Fatalf("history %v",got)}
 if len(recentHistory(h,2))!=0||len(recentHistory(h[:3],20000))!=0{t.Fatal("partial turn retained")}
 for i:=0;i<1000;i++{h=recentHistory(append(h,Msg{"user",strings.Repeat("я",200)},Msg{"assistant",strings.Repeat("б",2000)}),maxContextChars)}
 n:=0;for _,m:=range h{n+=utf8.RuneCountInString(m.Content)};if n>maxContextChars||len(h)>maxHistory||len(h)%2!=0{t.Fatal("history stress bound")}
}
