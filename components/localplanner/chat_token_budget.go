package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "strconv"
 "time"
)

var errChatContextFull=errors.New("chat context exhausted")
var errChatCountUnavailable=errors.New("chat token count unavailable")

// The native endpoint applies the chat template and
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

// Conservative output budget; leave one token of headroom.
// No message trimming, no implicit generation, no automatic retry.
func probeOutputBudget(input,contextSize,requested int)(int,bool){
 if input<=0||contextSize<=1||requested<=0||input>=contextSize-1{return 0,false}
 left:=contextSize-input-1;if requested<left{left=requested};return left,true
}

// Only managed engines have a known configured context. A legacy trusted
// runtime that explicitly lacks this route retains its original behavior.
// Other failures are not evidence of compatibility; do not generate blindly.
func(c *LlamaClient)limitManagedChat(ctx context.Context,body map[string]any)error{
 if c.managedContext==0{return nil}
 if !validManagedContext(c.managedContext){return errChatCountUnavailable}
 probe,stop:=context.WithTimeout(ctx,2*time.Second)
 count,e:=probeChatTokenCount(probe,c.transport,body)
 stop()
 if ctx.Err()!=nil{return ctx.Err()}
 if e!=nil{
  var status *localEngineHTTPError
  if errors.As(e,&status)&&status!=nil{
   switch status.status{
   case http.StatusNotFound,http.StatusMethodNotAllowed,http.StatusNotImplemented:return nil
   case http.StatusTooManyRequests,http.StatusServiceUnavailable:return e
   }
  }
  return errChatCountUnavailable
 }
 output,ok:=probeOutputBudget(count,c.managedContext,1024)
 if !ok{return errChatContextFull}
 body["max_tokens"]=output
 return nil
}
