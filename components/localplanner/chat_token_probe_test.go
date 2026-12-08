package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "strconv"
 "testing"
 "time"
)

// Experimental only. The native endpoint applies the chat template and
// tokenizes without inference. Do not silently estimate from UTF-8 bytes.
func probeChatTokenCount(ctx context.Context,c *Client,body map[string]any)(int,error){
 r,e:=c.request(ctx,"POST","/v1/chat/completions/input_tokens",body);if e!=nil{return 0,e}
 if r["object"]!="response.input_tokens"{return 0,errors.New("invalid token count envelope")}
 return parseProbeTokenCount(r["input_tokens"])
}
func parseProbeTokenCount(v any)(int,error){
 number,ok:=v.(json.Number);if !ok{return 0,errors.New("missing integer token count")}
 n,e:=strconv.ParseUint(number.String(),10,32);if e!=nil||n==0||n>1<<20{return 0,errors.New("invalid token count")}
 return int(n),nil
}

// Conservative experimental output budget; leave one token of headroom.
// No message trimming, no implicit generation, no automatic retry.
func probeOutputBudget(input,contextSize,requested int)(int,bool){
 if input<=0||contextSize<=1||requested<=0||input>=contextSize-1{return 0,false}
 left:=contextSize-input-1;if requested<left{left=requested};return left,true
}

func TestProbeChatTokenCountHTTP(t *testing.T){
 for _,tt:=range []struct{name,raw string;status,want int}{
  {"valid",`{"object":"response.input_tokens","input_tokens":7422}`,200,7422},
  {"zero",`{"object":"response.input_tokens","input_tokens":0}`,200,0},
  {"negative",`{"object":"response.input_tokens","input_tokens":-1}`,200,0},
  {"fraction",`{"object":"response.input_tokens","input_tokens":1.5}`,200,0},
  {"string",`{"object":"response.input_tokens","input_tokens":"12"}`,200,0},
  {"bool",`{"object":"response.input_tokens","input_tokens":true}`,200,0},
  {"overflow",`{"object":"response.input_tokens","input_tokens":18446744073709551616}`,200,0},
  {"unreasonable",`{"object":"response.input_tokens","input_tokens":1048577}`,200,0},
  {"missing",`{"object":"response.input_tokens"}`,200,0},
  {"wrong-envelope",`{"object":"other","input_tokens":12}`,200,0},
  {"duplicate",`{"object":"response.input_tokens","input_tokens":12,"input_tokens":13}`,200,0},
  {"unauthorized",`private response`,401,0},
  {"unsupported",`private response`,404,0},
  {"busy",`private response`,429,0},
  {"redirect",`private response`,302,0},
 }{t.Run(tt.name,func(t *testing.T){
  c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
   if r.Method!="POST"||r.URL.Path!="/v1/chat/completions/input_tokens"||r.Header.Get("Authorization")!="Bearer fixture-secret"{t.Error("unexpected request",r.Method,r.URL.Path)}
   var body map[string]any;if e:=json.NewDecoder(r.Body).Decode(&body);e!=nil||body["model"]!="local-gguf"||body["stream"]!=false||body["max_tokens"]!=float64(1024){t.Error("invalid count request",e)}
   if tt.status==302{w.Header().Set("Location","http://127.0.0.1:1/")}
   w.WriteHeader(tt.status);_,_=w.Write([]byte(tt.raw))
  },time.Second);c.apiKey="fixture-secret"
  got,e:=probeChatTokenCount(context.Background(),c,map[string]any{"model":"local-gguf","stream":false,"max_tokens":1024,"messages":[]ChatMessage{{Role:"user",Content:"Привет"}}})
  if got!=tt.want||(e==nil)!=(tt.want>0){t.Fatal(got,e)}
 })}
}
func TestProbeOutputBudget(t *testing.T){
 for _,tt:=range []struct{input,context,requested,want int;ok bool}{
  {25,8192,1024,1024,true},{7422,8192,1024,769,true},{7422,4096,1024,0,false},
  {4094,4096,1024,1,true},{4095,4096,1024,0,false},{4096,4096,1024,0,false},
  {0,8192,1024,0,false},{-1,8192,1024,0,false},{1,0,1024,0,false},{1,8192,0,0,false},
 }{got,ok:=probeOutputBudget(tt.input,tt.context,tt.requested);if got!=tt.want||ok!=tt.ok{t.Fatal(tt,got,ok)}}
}
