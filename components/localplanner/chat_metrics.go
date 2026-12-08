package localplanner

import (
 "encoding/json"
 "math"
 "strconv"
)

// Optional engine-reported phase metrics. Missing or invalid telemetry never
// turns an otherwise valid answer into an error. No prompt text is retained.
type ChatMetrics struct {
 PromptTokens int `json:"promptTokens"`
 OutputTokens int `json:"outputTokens"`
 CachedTokens *int `json:"cachedTokens,omitempty"`
 PromptMs float64 `json:"promptMs"`
 GenerationMs float64 `json:"generationMs"`
}

func chatMetricCount(value any)(int,bool){
 n,ok:=value.(json.Number);if !ok{return 0,false}
 v,e:=strconv.ParseUint(n.String(),10,32)
 if e!=nil||v>1<<20{return 0,false}
 return int(v),true
}
func chatMetricDuration(value any)(float64,bool){
 n,ok:=value.(json.Number);if !ok{return 0,false}
 v,e:=n.Float64()
 if e!=nil||math.IsNaN(v)||math.IsInf(v,0)||v<0||v>86400000{return 0,false}
 return v,true
}
func llamaChatMetrics(reply map[string]any)*ChatMetrics{
 usage,ok:=reply["usage"].(map[string]any);if !ok{return nil}
 timings,ok:=reply["timings"].(map[string]any);if !ok{return nil}
 prompt,pOK:=chatMetricCount(usage["prompt_tokens"])
 output,oOK:=chatMetricCount(usage["completion_tokens"])
 pms,pmOK:=chatMetricDuration(timings["prompt_ms"])
 gms,gmOK:=chatMetricDuration(timings["predicted_ms"])
 if !pOK||!oOK||!pmOK||!gmOK||prompt==0||output==0{return nil}
 result:=&ChatMetrics{PromptTokens:prompt,OutputTokens:output,PromptMs:pms,GenerationMs:gms}
 if details,ok:=usage["prompt_tokens_details"].(map[string]any);ok{
  if count,known:=chatMetricCount(details["cached_tokens"]);known&&count<=prompt{result.CachedTokens=&count}
 }
 return result
}

// Ollama reports integer nanoseconds and does not provide a cached-token
// count here. Keep that value unknown instead of guessing zero.
func ollamaChatMetrics(reply map[string]any)*ChatMetrics{
 duration:=func(value any)(float64,bool){
  n,ok:=value.(json.Number);if !ok{return 0,false}
  ns,e:=strconv.ParseUint(n.String(),10,64);if e!=nil||ns>86400000000000{return 0,false}
  return float64(ns)/1000000,true
 }
 prompt,pOK:=chatMetricCount(reply["prompt_eval_count"])
 output,oOK:=chatMetricCount(reply["eval_count"])
 pms,pmOK:=duration(reply["prompt_eval_duration"])
 gms,gmOK:=duration(reply["eval_duration"])
 if !pOK||!oOK||!pmOK||!gmOK||prompt==0||output==0{return nil}
 return &ChatMetrics{PromptTokens:prompt,OutputTokens:output,PromptMs:pms,GenerationMs:gms}
}
