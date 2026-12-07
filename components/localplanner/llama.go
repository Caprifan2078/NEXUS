package localplanner

import (
 "context"
 "errors"
 "regexp"
 "time"
)

// A deliberately narrow adapter for a user-started, trusted loopback llama-server.
// Reuse the bounded HTTP transport, not Ollama's discovery or request protocol.
type LlamaClient struct { transport *Client; managedDone <-chan struct{}; managedSize uint64 }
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
 return Diagnostics{System:system,Models:[]ModelInfo{{Name:names[0],SizeBytes:c.managedSize,Fit:assessModel(c.managedSize,system.MemoryAvailableBytes,system.MemoryKnown)}},RuntimeModels:[]RuntimeModelInfo{},RuntimeModelsKnown:false,RuntimeNote:"llama.cpp: сведения о загруженных моделях и VRAM не измеряются.",Note:note},nil
}
func(c *LlamaClient)Benchmark(context.Context,string)(BenchmarkResult,error){return BenchmarkResult{},errors.New("benchmark requires Ollama")}
func(c *LlamaClient)Generate(context.Context,string,string)(Plan,error){return Plan{},ErrUnsupported}
func(c *LlamaClient)Chat(ctx context.Context,model string,messages []ChatMessage)(ChatReply,error){
 if !llamaAlias.MatchString(model)||!validName(model)||!validChat(messages){return ChatReply{},errors.New("invalid chat")}
 ctx,cancel:=context.WithTimeout(ctx,c.transport.http.Timeout);defer cancel()
 names,e:=c.Models(ctx);if e!=nil||len(names)!=1||names[0]!=model{return ChatReply{},errors.New("local model not selected")}
 body:=map[string]any{"model":model,"messages":messages,"stream":false,"max_tokens":1024}
 r,e:=c.transport.request(ctx,"POST","/v1/chat/completions",body);if e!=nil{return ChatReply{},e}
 if r["model"]!=model{return ChatReply{},errors.New("unexpected model")}
 choices,ok:=r["choices"].([]any);if !ok||len(choices)!=1{return ChatReply{},errors.New("invalid choices")}
 choice,ok:=choices[0].(map[string]any);if !ok{return ChatReply{},errors.New("invalid choice")}
 reason:=choice["finish_reason"];if reason!="stop"&&reason!="length"{return ChatReply{},errors.New("incomplete or unsupported reply")}
 m,ok:=choice["message"].(map[string]any);if !ok||m["role"]!="assistant"{return ChatReply{},errors.New("invalid message")}
 if m["function_call"]!=nil{return ChatReply{},errors.New("unexpected function call")}
 if calls:=m["tool_calls"];calls!=nil{a,ok:=calls.([]any);if !ok||len(a)!=0{return ChatReply{},errors.New("unexpected tool calls")}}
 text,ok:=m["content"].(string);if !ok||!validChatReply(text){return ChatReply{},errors.New("invalid text")}
 return ChatReply{Text:text,Truncated:reason=="length"},nil
}
