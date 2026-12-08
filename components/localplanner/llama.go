package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "math"
 "regexp"
 "time"
)

// A deliberately narrow adapter for a user-started, trusted loopback llama-server.
// Reuse the bounded HTTP transport, not Ollama's discovery or request protocol.
type LlamaClient struct { transport *Client; managedDone <-chan struct{}; managedSize uint64; managedContext int }
var llamaAlias=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$")
func NewLlamaClient(port int,timeout time.Duration)(*LlamaClient,error){
 c,e:=NewClient(port,timeout);if e!=nil{return nil,e}
 return &LlamaClient{transport:c},nil
}
func(c *LlamaClient)Models(ctx context.Context)([]string,error){
 if c.managedDone!=nil{select{case <-c.managedDone:return nil,errors.New("managed llama-server stopped");default:}}
 r,e:=c.transport.request(ctx,"GET","/v1/models",nil);if e!=nil{return nil,e}
 items,ok:=r["data"].([]any);if !ok||len(items)!=1{return nil,errors.New("expected one local GGUF model")}
 item,ok:=items[0].(map[string]any);if !ok{return nil,errors.New("invalid model inventory")}
 name,ok:=item["id"].(string);if !ok||!llamaAlias.MatchString(name)||!validName(name){return nil,errors.New("configure a simple local model alias")}
 return []string{name},nil
}
func(c *LlamaClient)Diagnostics(ctx context.Context)(Diagnostics,error){
 names,e:=c.Models(ctx);if e!=nil{return Diagnostics{},e}
 system:=SystemContext(ctx)
 note:="llama.cpp: размер весов и оценка памяти неизвестны."
 if c.managedSize>0{note="Размер выбранного GGUF известен; оценка по доступной RAM ориентировочная и не учитывает KV-кэш или выгрузку на GPU."}
 runtimeNote:="llama.cpp: сведения о загруженных моделях и VRAM не измеряются."
 if c.managedContext>0{runtimeNote+=fmt.Sprintf(" Настроенный контекст: %d токенов. Перед ответом в чате проверяется бюджет токенов, если движок поддерживает подсчёт; в старых версиях действует прежний режим.",c.managedContext)}
 return Diagnostics{System:system,Models:[]ModelInfo{{Name:names[0],SizeBytes:c.managedSize,Fit:assessModel(c.managedSize,system.MemoryAvailableBytes,system.MemoryKnown)}},RuntimeModels:[]RuntimeModelInfo{},RuntimeModelsKnown:false,RuntimeNote:runtimeNote,Note:note},nil
}
// Benchmark uses native completion timings. The server is already loaded;
// load duration is not reported by this endpoint and must not be inferred.
func(c *LlamaClient)Benchmark(ctx context.Context,model string)(BenchmarkResult,error){
 if !llamaAlias.MatchString(model)||!validName(model){return BenchmarkResult{},errors.New("invalid model alias")}
 ctx,cancel:=context.WithTimeout(ctx,c.transport.http.Timeout);defer cancel()
 names,e:=c.Models(ctx);if e!=nil||len(names)!=1||names[0]!=model{return BenchmarkResult{},errors.New("local model not selected")}
 body:=map[string]any{
  "model":model,"prompt":"Write a concise, coherent paragraph explaining why reliable software testing matters. Continue until you have produced a useful paragraph. Do not include a heading.",
  "stream":false,"n_predict":96,"temperature":0,"seed":42,"cache_prompt":false,
 }
 start:=time.Now()
 r,e:=c.transport.request(ctx,"POST","/completion",body);if e!=nil{return BenchmarkResult{},e}
 wall:=float64(time.Since(start))/float64(time.Millisecond)
 reason:=r["stop_type"]
 if r["model"]!=model||reason!="eos"&&reason!="limit"&&reason!="word"||r["truncated"]==true{return BenchmarkResult{},errors.New("invalid or incomplete benchmark completion")}
 text,ok:=r["content"].(string);if !ok||!validChatReply(text){return BenchmarkResult{},errors.New("empty benchmark text")}
 timing,ok:=r["timings"].(map[string]any);if !ok{return BenchmarkResult{},errors.New("missing llama.cpp timings")}
 prompt,e:=benchmarkMetric(timing,"prompt_n");if e!=nil{return BenchmarkResult{},e}
 output,e:=benchmarkMetric(timing,"predicted_n");if e!=nil{return BenchmarkResult{},e}
 promptMs,e:=llamaTiming(timing,"prompt_ms");if e!=nil{return BenchmarkResult{},e}
 outputMs,e:=llamaTiming(timing,"predicted_ms");if e!=nil{return BenchmarkResult{},e}
 if prompt<=0||output<8||output>128||outputMs<=0||wall<0{return BenchmarkResult{},errors.New("benchmark produced too few tokens or invalid timings")}
 speed:=float64(output)*1000/outputMs
 if math.IsNaN(speed)||math.IsInf(speed,0)||speed<=0{return BenchmarkResult{},errors.New("invalid benchmark speed")}
 return BenchmarkResult{Model:model,TotalDurationMs:wall,LoadDurationUnavailable:true,PromptTokens:prompt,PromptEvalDurationMs:promptMs,OutputTokens:output,GenerationDurationMs:outputMs,TokensPerSecond:speed,Note:"llama.cpp: время загрузки неизвестно; скорость по timings, полное время — измерение запроса (0 мс возможно при ограниченной точности системного таймера)."},nil
}
func llamaTiming(values map[string]any,name string)(float64,error){
 v,ok:=values[name].(json.Number);if !ok{return 0,errors.New("missing timing: "+name)}
 f,e:=v.Float64();if e!=nil||math.IsNaN(f)||math.IsInf(f,0)||f<0{return 0,errors.New("invalid timing: "+name)}
 return f,nil
}
func(c *LlamaClient)Generate(context.Context,string,string)(Plan,error){return Plan{},ErrUnsupported}
func(c *LlamaClient)Chat(ctx context.Context,model string,messages []ChatMessage)(ChatReply,error){
 if !llamaAlias.MatchString(model)||!validName(model)||!validChat(messages){return ChatReply{},errors.New("invalid chat")}
 ctx,cancel:=context.WithTimeout(ctx,c.transport.http.Timeout);defer cancel()
 names,e:=c.Models(ctx);if e!=nil{return ChatReply{},e};if len(names)!=1||names[0]!=model{return ChatReply{},errors.New("local model not selected")}
 body:=map[string]any{"model":model,"messages":messages,"stream":false,"max_tokens":1024}
 if e:=c.limitManagedChat(ctx,body);e!=nil{return ChatReply{},e}
 r,e:=c.transport.request(ctx,"POST","/v1/chat/completions",body);if e!=nil{return ChatReply{},e}
 if r["model"]!=model{return ChatReply{},errors.New("unexpected model")}
 choices,ok:=r["choices"].([]any);if !ok||len(choices)!=1{return ChatReply{},errors.New("invalid choices")}
 choice,ok:=choices[0].(map[string]any);if !ok{return ChatReply{},errors.New("invalid choice")}
 reason:=choice["finish_reason"];if reason!="stop"&&reason!="length"{return ChatReply{},errors.New("incomplete or unsupported reply")}
 m,ok:=choice["message"].(map[string]any);if !ok||m["role"]!="assistant"{return ChatReply{},errors.New("invalid message")}
 if m["function_call"]!=nil{return ChatReply{},errors.New("unexpected function call")}
 if calls:=m["tool_calls"];calls!=nil{a,ok:=calls.([]any);if !ok||len(a)!=0{return ChatReply{},errors.New("unexpected tool calls")}}
 text,ok:=m["content"].(string);if !ok||!validChatReply(text){return ChatReply{},errors.New("invalid text")}
 return ChatReply{Text:text,Truncated:reason=="length",Metrics:llamaChatMetrics(r)},nil
}
