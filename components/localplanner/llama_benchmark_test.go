package localplanner

import(
 "context"
 "encoding/json"
 "net/http"
 "testing"
 "time"
)
func TestLlamaBenchmarkTimings(t *testing.T){
 for _,mode:=range []string{"ok","wrong alias","empty","ongoing","truncated","zero time","few tokens","missing","invalid metric"}{
  t.Run(mode,func(t *testing.T){
   c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
    if r.URL.Path=="/v1/models"{json.NewEncoder(w).Encode(map[string]any{"data":[]any{map[string]any{"id":"local-gguf"}}});return}
    if r.URL.Path!="/completion"{t.Error("wrong endpoint");w.WriteHeader(404);return}
    var body map[string]any
    if e:=json.NewDecoder(r.Body).Decode(&body);e!=nil||body["cache_prompt"]!=false||body["n_predict"]!=float64(96)||body["temperature"]!=float64(0){t.Error("wrong benchmark request",body,e)}
    timings:=map[string]any{"prompt_n":20,"prompt_ms":40.5,"predicted_n":96,"predicted_ms":800}
    reply:=map[string]any{"model":"local-gguf","stop_type":"limit","truncated":false,"content":"Fixture output","timings":timings}
    switch mode{
    case "wrong alias":reply["model"]="other"
    case "empty":reply["content"]=""
    case "ongoing":reply["stop_type"]="none"
    case "truncated":reply["truncated"]=true
    case "zero time":timings["predicted_ms"]=0
    case "few tokens":timings["predicted_n"]=1
    case "missing":delete(reply,"timings")
    case "invalid metric":timings["prompt_ms"]="40"
    }
    json.NewEncoder(w).Encode(reply)
   },2*time.Second)
   client:=&LlamaClient{transport:c}
   result,e:=client.Benchmark(context.Background(),"local-gguf")
   if (e==nil)!=(mode=="ok"){t.Fatal(mode,e)}
   if mode=="ok"&&(result.TokensPerSecond!=120||!result.LoadDurationUnavailable||result.PromptEvalDurationMs!=40.5||result.TotalDurationMs<=0){t.Fatal(result)}
  })
 }
}
