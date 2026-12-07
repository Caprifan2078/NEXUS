package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "sort"
 "strconv"
)
type BenchmarkResult struct{
 Model string `json:"model"`
 TotalDurationMs float64 `json:"totalDurationMs"`
 LoadDurationMs float64 `json:"loadDurationMs"`
 LoadDurationUnavailable bool `json:"loadDurationUnavailable,omitempty"`
 PromptTokens int64 `json:"promptTokens"`
 PromptEvalDurationMs float64 `json:"promptEvalDurationMs"`
 OutputTokens int64 `json:"outputTokens"`
 GenerationDurationMs float64 `json:"generationDurationMs"`
 TokensPerSecond float64 `json:"tokensPerSecond"`
 Note string `json:"note"`
}
type RuntimeModelInfo struct {
 Name string `json:"name"`
 SizeBytes uint64 `json:"sizeBytes"`
 SizeKnown bool `json:"sizeKnown"`
 VRAMBytes uint64 `json:"vramBytes"`
 VRAMKnown bool `json:"vramKnown"`
 ContextLength uint64 `json:"contextLength"`
 ContextKnown bool `json:"contextKnown"`
}
type Diagnostics struct{
 System SystemInfo `json:"system"`
 Models []ModelInfo `json:"models"`
 RuntimeModels []RuntimeModelInfo `json:"runtimeModels"`
 RuntimeModelsKnown bool `json:"runtimeModelsKnown"`
 RuntimeNote string `json:"runtimeNote,omitempty"`
 Preferred string `json:"preferred,omitempty"`
 Note string `json:"note"`
}
func(c *Client)Inventory(ctx context.Context)([]ModelInfo,error){
 total,available,known:=physicalMemory()
 system:=SystemInfo{MemoryTotalBytes:total,MemoryAvailableBytes:available,MemoryKnown:known}
 return c.inventory(ctx,system)
}
func(c *Client)inventory(ctx context.Context,system SystemInfo)([]ModelInfo,error){
 r,e:=c.request(ctx,"GET","/api/tags",nil);if e!=nil{return nil,e}
 entries,ok:=r["models"].([]any);if !ok{return nil,errors.New("invalid installed model list")}
 count:=map[string]int{};allowed:=map[string]bool{};records:=map[string]map[string]any{}
 for _,v:=range entries{
  m,ok:=v.(map[string]any);if !ok{continue}
  name,ok:=m["name"].(string);if !ok||!validName(name){continue}
  count[name]++;allowed[name]=!remote(m["remote_host"])&&!remote(m["remote_model"]);records[name]=m
 }
 models:=[]ModelInfo{}
 for name,n:=range count{
  if n!=1||!allowed[name]{continue}
  raw:=records[name];var size uint64
  if number,ok:=raw["size"].(json.Number);ok{size,_=strconv.ParseUint(number.String(),10,64)}
  details,_:=raw["details"].(map[string]any)
  parameter,_:=details["parameter_size"].(string);quantization,_:=details["quantization_level"].(string)
  models=append(models,ModelInfo{Name:name,SizeBytes:size,ParameterSize:parameter,Quantization:quantization,Fit:assessModel(size,system.MemoryAvailableBytes,system.MemoryKnown)})
 }
 sort.Slice(models,func(i,j int)bool{return models[i].Name<models[j].Name})
 return models,nil
}
func(c *Client)Diagnostics(ctx context.Context)(Diagnostics,error){
 system:=SystemContext(ctx)
 models,e:=c.inventory(ctx,system);if e!=nil{return Diagnostics{},e}
 runtimeModels,runtimeErr:=c.RunningModels(ctx)
 if ctx.Err()!=nil{return Diagnostics{},ctx.Err()}
 if runtimeModels==nil{runtimeModels=[]RuntimeModelInfo{}}
 result:=Diagnostics{
  System:system,Models:models,RuntimeModels:runtimeModels,
  RuntimeModelsKnown:runtimeErr==nil,
  Note:"Оценка RAM по размеру файла остаётся ориентировочной. GPU-память и контекст показываются как фактические данные Ollama только для уже загруженных моделей.",
 }
 if runtimeErr!=nil{result.RuntimeNote="Не удалось получить состояние загруженных моделей Ollama; фактическое использование VRAM пока неизвестно."}
 return result,nil
}
func(c *Client)RunningModels(ctx context.Context)([]RuntimeModelInfo,error){
 r,e:=c.request(ctx,"GET","/api/ps",nil);if e!=nil{return nil,e}
 entries,ok:=r["models"].([]any);if !ok{return nil,errors.New("invalid Ollama runtime model list")}
 counts:=map[string]int{}
 records:=map[string]map[string]any{}
 for _,v:=range entries{
  item,ok:=v.(map[string]any);if !ok{continue}
  name,ok:=item["name"].(string);if !ok||!validName(name){continue}
  if remote(item["remote_host"])||remote(item["remote_model"]){continue}
  counts[name]++
  records[name]=item
 }
 models:=make([]RuntimeModelInfo,0,len(records))
 for name,count:=range counts{
  if count!=1{continue}
  raw:=records[name]
  item:=RuntimeModelInfo{Name:name}
  if value,ok:=unsignedMetric(raw,"size");ok{item.SizeBytes=value;item.SizeKnown=true}
  if value,ok:=unsignedMetric(raw,"size_vram");ok{item.VRAMBytes=value;item.VRAMKnown=true}
  if value,ok:=unsignedMetric(raw,"context_length");ok&&value>0{item.ContextLength=value;item.ContextKnown=true}
  models=append(models,item)
 }
 sort.Slice(models,func(i,j int)bool{return models[i].Name<models[j].Name})
 return models,nil
}
func unsignedMetric(object map[string]any,name string)(uint64,bool){
 number,ok:=object[name].(json.Number);if !ok{return 0,false}
 value,e:=strconv.ParseUint(number.String(),10,64);if e!=nil{return 0,false}
 return value,true
}

func benchmarkMetric(r map[string]any,name string)(int64,error){
 number,ok:=r[name].(json.Number);if !ok{return 0,errors.New("missing benchmark metric: "+name)}
 value,e:=strconv.ParseInt(number.String(),10,64);if e!=nil||value<0{return 0,errors.New("invalid benchmark metric: "+name)}
 return value,nil
}
func(c *Client)Benchmark(ctx context.Context,model string)(BenchmarkResult,error){
 if !validName(model){return BenchmarkResult{},errors.New("invalid local model name")}
 names,e:=c.Models(ctx);if e!=nil{return BenchmarkResult{},e}
 found:=false;for _,name:=range names{if name==model{found=true;break}}
 if !found{return BenchmarkResult{},errors.New("model not installed locally or marked remote")}
 body:=map[string]any{
  "model":model,
  "prompt":"Write a concise, coherent paragraph explaining why reliable software testing matters. Continue until you have produced a useful paragraph. Do not include a heading.",
  "stream":false,
  "keep_alive":"5m",
  "options":map[string]any{"temperature":0,"seed":42,"num_predict":96},
 }
 r,e:=c.request(ctx,"POST","/api/generate",body);if e!=nil{return BenchmarkResult{},e}
 if r["done"]!=true{return BenchmarkResult{},errors.New("incomplete benchmark response")}
 total,e:=benchmarkMetric(r,"total_duration");if e!=nil{return BenchmarkResult{},e}
 load,e:=benchmarkMetric(r,"load_duration");if e!=nil{return BenchmarkResult{},e}
 promptTokens,e:=benchmarkMetric(r,"prompt_eval_count");if e!=nil{return BenchmarkResult{},e}
 promptTime,e:=benchmarkMetric(r,"prompt_eval_duration");if e!=nil{return BenchmarkResult{},e}
 outputTokens,e:=benchmarkMetric(r,"eval_count");if e!=nil{return BenchmarkResult{},e}
 outputTime,e:=benchmarkMetric(r,"eval_duration");if e!=nil{return BenchmarkResult{},e}
 if total==0||outputTime==0||outputTokens<8{return BenchmarkResult{},errors.New("benchmark produced too few tokens for a useful speed estimate")}
 return BenchmarkResult{
  Model:model,TotalDurationMs:float64(total)/1e6,LoadDurationMs:float64(load)/1e6,
  PromptTokens:promptTokens,PromptEvalDurationMs:float64(promptTime)/1e6,
  OutputTokens:outputTokens,GenerationDurationMs:float64(outputTime)/1e6,
  TokensPerSecond:float64(outputTokens)*1e9/float64(outputTime),
  Note:"Один локальный запуск до 96 токенов; скорость зависит от прогрева, нагрузки и настроек модели.",
 },nil
}
