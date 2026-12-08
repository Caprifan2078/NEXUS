package localplanner

import (
 "context"
 "errors"
 "fmt"
 "os"
 "runtime"
 "testing"
 "time"
)

// A narrow real regression, distinct from the earlier timing experiment.
// Both contexts use the exact same pinned weights and startup code.
func TestRealManagedChatBudget(t *testing.T){
 if os.Getenv("NEXUS_REAL_MANAGED_BUDGET")!="1"{t.Skip("real managed budget regression not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Minute);defer cancel()
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 weights,e:=DownloadCatalogGGUF(ctx,"qwen25-15b",t.TempDir());if e!=nil{t.Fatal(e)}
 dense:=[]ChatMessage{{Role:"user",Content:contextBudgetPrompt(8192,false,true,false)}}
 short:=[]ChatMessage{{Role:"user",Content:"Reply only with the word OK."}}
 for _,tokens:=range []int{4096,8192}{
  t.Run(fmt.Sprint(tokens),func(t *testing.T){
   engine,e:=startManagedLlamaWithContext(ctx,exe,weights,0,120*time.Second,tokens);if e!=nil{t.Fatal(e)};defer engine.Close()
   if engine.Client.managedContext!=tokens{t.Fatal("wrong context wiring")}
   body:=map[string]any{"model":"local-gguf","messages":dense,"stream":false,"max_tokens":1024}
   countCtx,stop:=context.WithTimeout(ctx,2*time.Second)
   input,e:=probeChatTokenCount(countCtx,engine.Client.transport,body);stop()
   if e!=nil||input<=4096||input>=8191{t.Fatal("unexpected dense input",input,e)}
   if tokens==4096{
    start:=time.Now();_,e=engine.Client.Chat(ctx,"local-gguf",dense);elapsed:=time.Since(start)
    if !errors.Is(e,errChatContextFull){t.Fatal("expected preflight overflow refusal",e)}
    if elapsed>3*time.Second{t.Fatal("overflow refusal exceeded bounded preflight",elapsed)}
    t.Logf("MANAGED BUDGET context=%d input=%d blocked=true elapsed_ms=%.3f",tokens,input,float64(elapsed)/float64(time.Millisecond))
   }else{
    if e=engine.Client.limitManagedChat(ctx,body);e!=nil{t.Fatal(e)}
    if cap,ok:=body["max_tokens"].(int);!ok||cap!=tokens-input-1||cap<=0||cap>=1024{t.Fatal("wrong output cap",body["max_tokens"],input)}
    t.Logf("MANAGED BUDGET context=%d input=%d cap=%d",tokens,input,body["max_tokens"])
   }
   reply,e:=engine.Client.Chat(ctx,"local-gguf",short)
   if e!=nil||reply.Truncated||normalizeQualityAnswer(reply.Text)!="ok"{t.Fatal("ordinary chat or recovery failed",reply,e)}
   t.Logf("MANAGED BUDGET context=%d short_chat=ok",tokens)
  })
 }
}
