package localplanner

import (
 "context"
 "errors"
 "time"
)

const PullTimeout = 30*time.Minute

func allowedPull(model string)bool{
 switch model{
 case "qwen3:0.6b","qwen3:1.7b","qwen3:4b","qwen3:8b":return true
 }
 return false
}

// Pull is explicitly user-triggered. The only destination is the configured
// loopback Ollama instance; Ollama itself retrieves model weights.
func(c *Client)Pull(ctx context.Context,model string)error{
 if !allowedPull(model){return errors.New("model not in installation catalog")}
 ctx,cancel:=context.WithTimeout(ctx,PullTimeout);defer cancel()
 client:=*c.http;client.Timeout=PullTimeout
 local:=*c;local.http=&client
 names,e:=local.Models(ctx);if e!=nil{return e}
 for _,name:=range names{if name==model{return nil}}
 result,e:=local.request(ctx,"POST","/api/pull",map[string]any{"model":model,"stream":false})
 if e!=nil{return e}
 if result["status"]!="success"||result["error"]!=nil{return errors.New("model installation not confirmed")}
 names,e=local.Models(ctx);if e!=nil{return e}
 for _,name:=range names{if name==model{return nil}}
 return errors.New("model not found after installation")
}
