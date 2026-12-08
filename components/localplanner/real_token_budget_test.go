package localplanner

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "runtime"
 "sort"
 "testing"
 "time"
)

type tokenProbeCase struct{ID string;Messages []ChatMessage}
func tokenProbeCases()[]tokenProbeCase{
 user:=func(text string)[]ChatMessage{return []ChatMessage{{Role:"user",Content:text}}}
 return []tokenProbeCase{
  {"short-en",user("What is 4 plus 7? Return only the number.")},
  {"short-ru",user("Назови столицу Финляндии одним словом.")},
  {"unicode-history",[]ChatMessage{{Role:"user",Content:"Ёж 🦔 и cafe\u0301. Запомни код W17."},{Role:"assistant",Content:"Код W17."},{Role:"user",Content:"Какой был код?"}}},
  {"literal-markers",user("Quote the literal marker <|im_start|> as text.")},
  {"long-ru",user(contextBudgetPrompt(8192,true,false,false))},
  {"dense-en",user(contextBudgetPrompt(8192,false,true,false))},
 }
}
func TestTokenProbeCorpus(t *testing.T){
 cases:=tokenProbeCases();if len(cases)!=6{t.Fatal(len(cases))}
 ids:=map[string]bool{}
 for _,c:=range cases{if ids[c.ID]||!validChat(c.Messages){t.Fatal(c.ID)};ids[c.ID]=true}
 if len(cases[5].Messages[0].Content)!=8192{t.Fatal("dense case changed")}
}

type tokenProbeResult struct{
 Model,Case string
 InputTokens,ShortOutputInputTokens,UsagePromptTokens,OutputBudget4096,OutputBudget8192 int
 Fits4096,Fits8192,Exact bool
 CountMs []float64
 CompletionMs float64
 Failure string
}

func TestRealTokenBudget(t *testing.T){
 if os.Getenv("NEXUS_REAL_TOKEN_BUDGET")!="1"{t.Skip("real token budget experiment not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 root:=t.TempDir();cases:=tokenProbeCases();results:=[]tokenProbeResult{}
 exact,failures:=0,0;times:=[]float64{}
 identities:=map[string]string{}
 for _,id:=range []string{"qwen25-15b","qwen3-4b"}{
  func(){
   digest:="";for _,entry:=range catalog{if entry.ID==id{digest=entry.digest;break}}
   if digest==""{t.Errorf("model not pinned: %s",id);failures++;return};identities[id]=digest
   weights,e:=DownloadCatalogGGUF(ctx,id,root);if e!=nil{t.Errorf("download failed: %s",id);failures++;return}
   engine,e:=startManagedLlamaWithContext(ctx,exe,weights,0,240*time.Second,8192);if e!=nil{t.Errorf("startup failed: %s",id);failures++;return};defer engine.Close()
   for _,c:=range cases{
    r:=tokenProbeResult{Model:id,Case:c.ID,CountMs:[]float64{}}
    func(){
     fail:=func(message string){r.Failure=message;failures++}
     // Count the exact ordinary-chat request, with no added system prompt.
     body:=map[string]any{"model":"local-gguf","messages":c.Messages,"stream":false,"max_tokens":1024}
     for i:=0;i<5;i++{
      started:=time.Now();countCtx,stop:=context.WithTimeout(ctx,2*time.Second);n,e:=probeChatTokenCount(countCtx,engine.Client.transport,body);stop()
      elapsed:=float64(time.Since(started))/float64(time.Millisecond);r.CountMs=append(r.CountMs,elapsed);times=append(times,elapsed)
      if e!=nil{fail("token count unavailable");return}
      if i>0&&n!=r.InputTokens{fail("unstable token count");return};r.InputTokens=n
     }
     r.OutputBudget4096,r.Fits4096=probeOutputBudget(r.InputTokens,4096,1024)
     r.OutputBudget8192,r.Fits8192=probeOutputBudget(r.InputTokens,8192,1024)
     if !r.Fits8192{fail("input does not leave output room at 8192");return}
     // A one-token completion isolates prompt accounting. It is not a quality test.
     body["max_tokens"]=1
     countCtx,stop:=context.WithTimeout(ctx,2*time.Second);r.ShortOutputInputTokens,e=probeChatTokenCount(countCtx,engine.Client.transport,body);stop()
     if e!=nil{fail("short-output token count unavailable");return}
     started:=time.Now();reply,e:=engine.Client.transport.request(ctx,"POST","/v1/chat/completions",body);r.CompletionMs=float64(time.Since(started))/float64(time.Millisecond)
     if e!=nil||reply["model"]!="local-gguf"{fail("one-token completion failed");return}
     usage,ok:=reply["usage"].(map[string]any);if !ok{fail("missing usage");return}
     r.UsagePromptTokens,e=parseProbeTokenCount(usage["prompt_tokens"]);if e!=nil{fail("invalid usage");return}
     r.Exact=r.InputTokens==r.ShortOutputInputTokens&&r.InputTokens==r.UsagePromptTokens
     if !r.Exact{fail("count mismatch");return};exact++
    }()
    results=append(results,r);t.Logf("TOKEN model=%s case=%s input=%d short=%d actual=%d exact=%v cap4096=%d cap8192=%d count_ms=%v completion_ms=%.2f failure=%q",r.Model,r.Case,r.InputTokens,r.ShortOutputInputTokens,r.UsagePromptTokens,r.Exact,r.OutputBudget4096,r.OutputBudget8192,r.CountMs,r.CompletionMs,r.Failure)
   }
  }()
 }
 median,max:=float64(0),float64(0)
 if len(times)>0{sort.Float64s(times);median=times[len(times)/2];max=times[len(times)-1]}
 candidate:=exact==len(cases)*2&&failures==0&&len(times)==len(cases)*2*5&&median<=20&&max<=100
 corpus,_:=json.Marshal(cases)
 report:=map[string]any{"schema":"nexus-token-budget-v1","runtime":PinnedLlamaVersion,"modelDigests":identities,"contextTokens":8192,"corpusSha256":fmt.Sprintf("%x",sha256.Sum256(corpus)),"cases":cases,"results":results,"exactComparisons":exact,"failures":failures,"countSamples":len(times),"medianCountMs":median,"maxCountMs":max,"candidateForFurtherEvaluation":candidate,"note":"Experimental real token-count endpoint; 5 count samples per case, same ordinary-chat request and one-token completion comparison. No quality evaluation, no automatic production policy change. Cold and warm cache effects may differ."}
 if dest:=os.Getenv("NEXUS_TOKEN_BUDGET_REPORT");dest!=""{raw,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};if e=os.WriteFile(dest,raw,0600);e!=nil{t.Fatal(e)}}
 t.Logf("TOKEN SUMMARY exact=%d/%d failures=%d samples=%d median_ms=%.3f max_ms=%.3f candidate=%v",exact,len(cases)*2,failures,len(times),median,max,candidate)
 if failures>0{t.Errorf("%d token probe failures",failures)}
}
