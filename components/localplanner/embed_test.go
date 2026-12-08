package localplanner

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)
func TestEmbeddingContract(t *testing.T){
 for _,mode:=range []string{"ok","remote","missing","changed","zero","dimension","wrong model"}{
  t.Run(mode,func(t *testing.T){
   var calls atomic.Int32
   c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path=="/api/tags"{
     if mode=="missing"{fmt.Fprint(w,"{\"models\":[]}");return}
     digest:=strings.Repeat("a",64)
     if mode=="changed"&&calls.Load()>0{digest=strings.Repeat("b",64)}
     m:=map[string]any{"name":embeddingModel,"digest":digest}
     if mode=="remote"{m["remote_host"]="https://example.invalid"}
     json.NewEncoder(w).Encode(map[string]any{"models":[]any{m}});return
    }
    if r.URL.Path!="/api/embed"{t.Error("wrong endpoint");w.WriteHeader(404);return}
    calls.Add(1)
    var body map[string]any
    if e:=json.NewDecoder(r.Body).Decode(&body);e!=nil||body["model"]!=embeddingModel||body["truncate"]!=false{t.Error("wrong request",body,e)}
    inputs,ok:=body["input"].([]any);if !ok||len(inputs)!=1||inputs[0]!="машина"{t.Error("wrong input",inputs)}
    dim:=1024;if mode=="dimension"{dim=3}
    vector:=make([]float64,dim);if mode!="zero"{vector[0]=1}
    name:=embeddingModel;if mode=="wrong model"{name="other"}
    json.NewEncoder(w).Encode(map[string]any{"model":name,"embeddings":[][]float64{vector}})
   },2*time.Second)
   ctx:=context.Background()
   if _,e:=c.Embed(ctx,[]string{strings.Repeat("x",4801)});e==nil{t.Fatal("oversized input accepted")}
   if calls.Load()!=0{t.Fatal("unexpected inference")}
   result,e:=c.Embed(ctx,[]string{"машина"})
   if (e==nil)!=(mode=="ok"){t.Fatalf("mode %s, error %v",mode,e)}
   if mode=="ok"&&(len(result.Vectors)!=1||len(result.Vectors[0])!=1024||result.Digest!=strings.Repeat("a",64)){t.Fatal("invalid result")}
   if (mode=="missing"||mode=="remote")&&calls.Load()!=0{t.Fatal("sent text to unverified model")}
  })
 }
}
