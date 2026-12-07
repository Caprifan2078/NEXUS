package localplanner

import (
 "context"
 "encoding/json"
 "net/http"
 "testing"
 "time"
)
func TestLlamaChatContract(t *testing.T){
 for _,mode:=range []string{"stop","length","wrong-model","tools","functions","empty","multiple","invalid-alias","redirect"}{
  t.Run(mode,func(t *testing.T){
   calls:=0
   transport:=localClient(t,func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path=="/v1/models"{
     alias:="local-gguf";if mode=="invalid-alias"{alias="../../model.gguf"}
     data:=[]any{map[string]any{"id":alias}}
     if mode=="multiple"{data=append(data,map[string]any{"id":"second"})}
     json.NewEncoder(w).Encode(map[string]any{"data":data});return
    }
    if r.URL.Path!="/v1/chat/completions"{t.Error("wrong endpoint");w.WriteHeader(404);return}
    calls++
    var req map[string]any
    if e:=json.NewDecoder(r.Body).Decode(&req);e!=nil||len(req)!=4||req["model"]!="local-gguf"||req["stream"]!=false||req["max_tokens"]!=float64(1024){t.Error("wrong request",req,e)}
    if mode=="redirect"{http.Redirect(w,r,"http://127.0.0.1:1/",302);return}
    message:=map[string]any{"role":"assistant","content":"Ответ"}
    reason:="stop";model:="local-gguf"
    switch mode{
    case "length":reason="length"
    case "wrong-model":model="other"
    case "tools":message["tool_calls"]=[]any{map[string]any{"id":"x"}}
    case "functions":message["function_call"]=map[string]any{"name":"bad"}
    case "empty":message["content"]=""
    }
    json.NewEncoder(w).Encode(map[string]any{"model":model,"choices":[]any{map[string]any{"finish_reason":reason,"message":message}}})
   },2*time.Second)
   client:=&LlamaClient{transport:transport}
   ctx:=context.Background()
   if _,e:=client.Chat(ctx,"other",[]ChatMessage{{Role:"user",Content:"hello"}});e==nil{t.Fatal("unselected model accepted")}
   if calls!=0{t.Fatal("unexpected inference")}
   reply,e:=client.Chat(ctx,"local-gguf",[]ChatMessage{{Role:"user",Content:"hello"}})
   success:=mode=="stop"||mode=="length"
   if (e==nil)!=success{t.Fatalf("mode %s: %v",mode,e)}
   if success&&(reply.Text!="Ответ"||reply.Truncated!=(mode=="length")){t.Fatal(reply)}
   if (mode=="multiple"||mode=="invalid-alias")&&calls!=0{t.Fatal("sent text to invalid inventory")}
  })
 }
}
