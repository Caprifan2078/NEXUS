package localplanner

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "runtime"
 "strings"
 "testing"
 "time"
 "unicode/utf8"
)

type contextBudgetCase struct {ID,Prompt,Expected string}

// Synthetic high-entropy log records stress tokenizer density without using
// personal data. Each prompt stays inside the production UTF-8 byte budget.
func contextBudgetPrompt(target int,ru,dense,first bool)string{
 prefix,suffix:="BEGIN CODE: H-417.\n","\nEND CODE: Z-692. Return only the END CODE."
 if first{suffix="\nEND CODE: Z-692. Return only the BEGIN CODE."}
 if ru{prefix="Код начала: H-417.\n";suffix="\nКод конца: Z-692. Верни только код конца.";if first{suffix="\nКод конца: Z-692. Верни только код начала."}}
 remaining:=target-len(prefix)-len(suffix)
 var filler strings.Builder
 if dense{
  // Deterministic values, varied rather than repeated byte patterns.
  state:=uint32(20261208)
  for filler.Len()<remaining{state=1664525*state+1013904223;fmt.Fprintf(&filler,"%08x|",state)}
 }else{
  word:="irrelevant record. ";if ru{word="обычная запись. "}
  for filler.Len()<remaining{filler.WriteString(word)}
 }
 middle:=filler.String()[:remaining]
 for !utf8.ValidString(middle){middle=middle[:len(middle)-1]}
 return prefix+middle+suffix
}
func contextBudgetCases()[]contextBudgetCase{return []contextBudgetCase{
 {"short-en","Calculate 12 plus 5. Return only the number.","17"},
 {"short-ru","Из строки «Номер записи: 764» извлеки только число.","764"},
 {"medium-en-first",contextBudgetPrompt(4096,false,false,true),"h-417"},
 {"near-limit-ru-first",contextBudgetPrompt(8192,true,false,true),"h-417"},
 {"near-limit-ru-last",contextBudgetPrompt(8192,true,false,false),"z-692"},
 {"dense-en-first",contextBudgetPrompt(8192,false,true,true),"h-417"},
 {"dense-en-last",contextBudgetPrompt(8192,false,true,false),"z-692"},
}}
func TestContextBudgetCorpus(t *testing.T){
 cases:=contextBudgetCases();if len(cases)!=7{t.Fatal(len(cases))}
 for _,c:=range cases{if !validChat([]ChatMessage{{Role:"user",Content:c.Prompt}})||c.Expected==""{t.Fatal(c.ID,len(c.Prompt))}}
 for _,c:=range cases[3:]{if len(c.Prompt)<8188||len(c.Prompt)>8192{t.Fatal(c.ID,len(c.Prompt))}}
 for _,c:=range cases[2:]{if !strings.Contains(c.Prompt,"H-417")||!strings.Contains(c.Prompt,"Z-692"){t.Fatal(c.ID)}}
}

type contextBudgetAnswer struct{ID,Answer,Status string;Bytes,PromptTokens int;PromptTokensKnown,Passed bool;LatencyMs int64}
type contextBudgetResult struct{ContextTokens,Sample,Passed int;StartupMs int64;Ready,After comparisonMemory;Answers []contextBudgetAnswer;Failure string}

func contextBudgetReply(ctx context.Context,c *LlamaClient,prompt string)(string,string,int,bool,error){
 body:=map[string]any{"model":"local-gguf","messages":[]ChatMessage{{Role:"user",Content:prompt}},"stream":false,"max_tokens":128,"temperature":0,"seed":42,"reasoning_effort":"none"}
 r,e:=c.transport.request(ctx,"POST","/v1/chat/completions",body);if e!=nil{return "","error",0,false,e}
 tokens,known:=0,false
 if usage,ok:=r["usage"].(map[string]any);ok{if n,ok:=unsignedMetric(usage,"prompt_tokens");ok&&n>0&&n<=1<<20{tokens=int(n);known=true}}
 fail:=func()(string,string,int,bool,error){return "","error",tokens,known,fmt.Errorf("invalid completion")}
 choices,ok:=r["choices"].([]any);if r["model"]!="local-gguf"||!ok||len(choices)!=1{return fail()}
 choice,ok:=choices[0].(map[string]any);if !ok{return fail()}
 m,ok:=choice["message"].(map[string]any);if !ok||m["role"]!="assistant"||m["function_call"]!=nil{return fail()}
 if calls:=m["tool_calls"];calls!=nil{a,ok:=calls.([]any);if !ok||len(a)!=0{return fail()}}
 text,_:=m["content"].(string);reason,_:=choice["finish_reason"].(string)
 if reason=="length"{return text,"truncated",tokens,known,nil}
 if reason!="stop"||!validChatReply(text){return fail()}
 return text,"ok",tokens,known,nil
}

func TestRealContextBudget(t *testing.T){
 if os.Getenv("NEXUS_REAL_CONTEXT_BUDGET")!="1"{t.Skip("real context experiment not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 const id="qwen3-4b"
 digest:="";for _,entry:=range catalog{if entry.ID==id{digest=entry.digest;break}};if digest==""{t.Fatal("model not pinned")}
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 weights,e:=DownloadCatalogGGUF(ctx,id,t.TempDir());if e!=nil{t.Fatal(e)}
 cases:=contextBudgetCases();results:=[]contextBudgetResult{};infraFailure:=false
 // Two independent child processes per context, alternating ABBA order.
 // Startup time is observational because the OS can retain mapped file cache.
 for i,tokens:=range []int{8192,4096,4096,8192}{
  func(){
   result:=contextBudgetResult{ContextTokens:tokens,Sample:i+1,Answers:[]contextBudgetAnswer{}}
   defer func(){results=append(results,result)}()
   fail:=func(message string){result.Failure=message;infraFailure=true;t.Logf("CONTEXT infrastructure context=%d sample=%d: %s",tokens,i+1,message)}
   start:=time.Now();engine,e:=startManagedLlamaWithContext(ctx,exe,weights,0,120*time.Second,tokens)
   if e!=nil{fail("startup failed");return};defer engine.Close();result.StartupMs=time.Since(start).Milliseconds()
   sample,closeHandle,e:=openComparisonMemory(engine.cmd.Process.Pid);if e!=nil{fail("memory handle unavailable");return};defer closeHandle()
   result.Ready,e=sample();if e!=nil||!result.Ready.Known{fail("ready memory unavailable");return}
   for _,c:=range cases{
    start:=time.Now();answer,status,n,known,e:=contextBudgetReply(ctx,engine.Client,c.Prompt)
    if e!=nil{status="error"}
    passed:=status=="ok"&&normalizeQualityAnswer(answer)==c.Expected
    if passed{result.Passed++}
    a:=contextBudgetAnswer{ID:c.ID,Answer:answer,Status:status,Bytes:len(c.Prompt),PromptTokens:n,PromptTokensKnown:known,Passed:passed,LatencyMs:time.Since(start).Milliseconds()}
    result.Answers=append(result.Answers,a);t.Logf("CONTEXT case=%s ctx=%d sample=%d bytes=%d prompt_tokens=%d known=%v status=%s passed=%v answer=%q",c.ID,tokens,i+1,a.Bytes,n,known,status,passed,answer)
   }
   result.After,e=sample();if e!=nil||!result.After.Known{fail("final memory unavailable");return}
   t.Logf("CONTEXT SUMMARY ctx=%d sample=%d passed=%d/%d startup_ms=%d peak=%d private_commit=%d",tokens,i+1,result.Passed,len(cases),result.StartupMs,result.After.PeakWorkingSetBytes,result.After.PrivateCommitBytes)
   engine.Close();select{case <-engine.done:default:fail("process not reaped")}
  }()
 }
 corpus,_:=json.Marshal(cases)
 report:=map[string]any{"schema":"nexus-context-budget-v1","model":id,"digest":digest,"runtime":PinnedLlamaVersion,"corpusSha256":fmt.Sprintf("%x",sha256.Sum256(corpus)),"cases":cases,"results":results,"settings":map[string]any{"temperature":0,"seed":42,"maxTokens":128,"gpuLayers":0,"reasoningEffort":"none"},"note":"Four independent child processes, 8192/4096/4096/8192 context tokens. Seven synthetic prompts per child, production UTF-8 input limit. Request failures are outcomes, not silently discarded. Prompt token counts are server-reported when available; working set is engine-only, not VRAM or total system usage. No production default changes."}
 if dest:=os.Getenv("NEXUS_CONTEXT_BUDGET_REPORT");dest!=""{raw,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};if e=os.WriteFile(dest,raw,0600);e!=nil{t.Fatal(e)}}
 if infraFailure{t.Error("context experiment infrastructure failure")}
}
