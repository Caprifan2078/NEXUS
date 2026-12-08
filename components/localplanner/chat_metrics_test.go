package localplanner

import (
 "encoding/json"
 "strings"
 "testing"
)

func TestLlamaChatMetrics(t *testing.T){
 for _,tt:=range []struct{name,raw string;valid,cached bool;cache int}{
  {"valid",`{"usage":{"prompt_tokens":42,"completion_tokens":9,"prompt_tokens_details":{"cached_tokens":30}},"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,true,true,30},
  {"zero cache",`{"usage":{"prompt_tokens":42,"completion_tokens":9,"prompt_tokens_details":{"cached_tokens":0}},"timings":{"prompt_ms":0,"predicted_ms":0}}`,true,true,0},
  {"missing cache",`{"usage":{"prompt_tokens":42,"completion_tokens":9},"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,true,false,0},
  {"invalid cache",`{"usage":{"prompt_tokens":42,"completion_tokens":9,"prompt_tokens_details":{"cached_tokens":43}},"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,true,false,0},
  {"negative cache",`{"usage":{"prompt_tokens":42,"completion_tokens":9,"prompt_tokens_details":{"cached_tokens":-1}},"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,true,false,0},
  {"missing usage",`{"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,false,false,0},
  {"missing timings",`{"usage":{"prompt_tokens":42,"completion_tokens":9}}`,false,false,0},
  {"bad usage",`{"usage":[],"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,false,false,0},
  {"negative duration",`{"usage":{"prompt_tokens":42,"completion_tokens":9},"timings":{"prompt_ms":-1,"predicted_ms":40}}`,false,false,0},
  {"overflow duration",`{"usage":{"prompt_tokens":42,"completion_tokens":9},"timings":{"prompt_ms":1e309,"predicted_ms":40}}`,false,false,0},
  {"unreasonable duration",`{"usage":{"prompt_tokens":42,"completion_tokens":9},"timings":{"prompt_ms":86400001,"predicted_ms":40}}`,false,false,0},
  {"string duration",`{"usage":{"prompt_tokens":42,"completion_tokens":9},"timings":{"prompt_ms":"12.5","predicted_ms":40}}`,false,false,0},
  {"fractional tokens",`{"usage":{"prompt_tokens":42.5,"completion_tokens":9},"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,false,false,0},
  {"boolean tokens",`{"usage":{"prompt_tokens":true,"completion_tokens":9},"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,false,false,0},
  {"huge count",`{"usage":{"prompt_tokens":18446744073709551616,"completion_tokens":9},"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,false,false,0},
  {"zero output",`{"usage":{"prompt_tokens":42,"completion_tokens":0},"timings":{"prompt_ms":12.5,"predicted_ms":40}}`,false,false,0},
 }{t.Run(tt.name,func(t *testing.T){
  d:=json.NewDecoder(strings.NewReader(tt.raw));d.UseNumber();var r map[string]any
  if e:=d.Decode(&r);e!=nil{t.Fatal(e)}
  m:=llamaChatMetrics(r)
  if (m!=nil)!=tt.valid{t.Fatal(m)}
  if m==nil{return}
  if m.PromptTokens!=42||m.OutputTokens!=9{t.Fatal(m)}
  if (m.CachedTokens!=nil)!=tt.cached||tt.cached&&*m.CachedTokens!=tt.cache{t.Fatal(m)}
  raw,e:=json.Marshal(m);if e!=nil||strings.Contains(string(raw),"cachedTokens")!=tt.cached{t.Fatal(string(raw),e)}
 })}
}
