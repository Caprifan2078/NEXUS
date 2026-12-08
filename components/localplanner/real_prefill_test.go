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
)

type prefillCase struct{ID,First,Second,FirstExpected,SecondExpected string}
func prefillCases()[]prefillCase{
 return []prefillCase{
  {"long-ru",contextBudgetPrompt(8192,true,false,false),contextBudgetPrompt(8192,true,false,true),"z-692","h-417"},
  {"dense-en",contextBudgetPrompt(8192,false,true,false),contextBudgetPrompt(8192,false,true,true),"z-692","h-417"},
 }
}
func TestPrefillCorpus(t *testing.T){
 for _,c:=range prefillCases(){
  for _,s:=range []string{c.First,c.Second}{
   if len(s)<8188||len(s)>8192||!validChat([]ChatMessage{{Role:"user",Content:s}}){t.Fatal(c.ID,len(s))}
  }
  prefix:=0;for prefix<len(c.First)&&prefix<len(c.Second)&&c.First[prefix]==c.Second[prefix]{prefix++}
  if prefix<7900||c.First==c.Second||c.FirstExpected==c.SecondExpected{t.Fatal("not a shared-prefix pair",c.ID,prefix)}
 }
}

type prefillSample struct{
 Case,Phase,Answer,FinishReason,Failure string
 Passed bool
 InputTokens int
 WallMs float64
 Metrics *ChatMetrics
}
func prefillCompletion(ctx context.Context,client *LlamaClient,id,phase,prompt,expected string,disableCache bool)prefillSample{
 result:=prefillSample{Case:id,Phase:phase}
 fail:=func(message string)prefillSample{result.Failure=message;return result}
 body:=map[string]any{"model":"local-gguf","messages":[]ChatMessage{{Role:"user",Content:prompt}},"stream":false,"max_tokens":16,"temperature":0,"seed":42}
 if disableCache{body["cache_prompt"]=false}
 countCtx,stop:=context.WithTimeout(ctx,2*time.Second)
 count,e:=probeChatTokenCount(countCtx,client.transport,body);stop()
 if e!=nil{return fail("token count unavailable")};result.InputTokens=count
 if cap,ok:=probeOutputBudget(count,8192,16);!ok||cap!=16{return fail("input exceeds experiment budget")}
 start:=time.Now();r,e:=client.transport.request(ctx,"POST","/v1/chat/completions",body);result.WallMs=float64(time.Since(start))/float64(time.Millisecond)
 if e!=nil{return fail("completion request failed")}
 choices,ok:=r["choices"].([]any);if r["model"]!="local-gguf"||!ok||len(choices)!=1{return fail("invalid completion envelope")}
 choice,ok:=choices[0].(map[string]any);if !ok{return fail("invalid choice")}
 m,ok:=choice["message"].(map[string]any);if !ok||m["role"]!="assistant"||m["function_call"]!=nil{return fail("invalid assistant message")}
 if calls:=m["tool_calls"];calls!=nil{a,ok:=calls.([]any);if !ok||len(a)!=0{return fail("unexpected tool calls")}}
 result.Answer,_=m["content"].(string);result.FinishReason,_=choice["finish_reason"].(string)
 if !validChatReply(result.Answer)||result.FinishReason!="stop"&&result.FinishReason!="length"{return fail("invalid answer")}
 result.Metrics=llamaChatMetrics(r)
 if result.Metrics==nil||result.Metrics.PromptTokens!=count||result.Metrics.CachedTokens==nil{return fail("missing or inconsistent phase telemetry")}
 result.Passed=result.FinishReason=="stop"&&normalizeQualityAnswer(result.Answer)==expected
 return result
}

func TestRealPrefillComparison(t *testing.T){
 if os.Getenv("NEXUS_REAL_PREFILL")!="1"{t.Skip("real prefill experiment not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 ctx,cancel:=context.WithTimeout(context.Background(),18*time.Minute);defer cancel()
 const id="qwen25-15b"
 digest:="";for _,entry:=range catalog{if entry.ID==id{digest=entry.digest;break}}
 if digest==""{t.Fatal("model not pinned")}
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 weights,e:=DownloadCatalogGGUF(ctx,id,t.TempDir());if e!=nil{t.Fatal(e)}
 cases:=prefillCases();samples:=[]prefillSample{};failures:=0
 for _,c:=range cases{
  // Independent processes for the two workloads. Default requests exercise
  // the existing runtime cache policy; no production setting is modified.
  func(){
   engine,e:=startManagedLlamaWithContext(ctx,exe,weights,0,240*time.Second,8192);if e!=nil{t.Errorf("%s startup: %v",c.ID,e);failures++;return};defer engine.Close()
   for _,phase:=range []struct{name,prompt,expected string;disable bool}{
    {"cold-first",c.First,c.FirstExpected,true},
    {"default-repeat",c.First,c.FirstExpected,false},
    {"default-changed-suffix",c.Second,c.SecondExpected,false},
    {"cold-changed-suffix",c.Second,c.SecondExpected,true},
   }{
    s:=prefillCompletion(ctx,engine.Client,c.ID,phase.name,phase.prompt,phase.expected,phase.disable)
    samples=append(samples,s)
    if s.Failure!=""{failures++;t.Logf("PREFILL case=%s phase=%s failure=%q wall_ms=%.2f",c.ID,phase.name,s.Failure,s.WallMs);continue}
    t.Logf("PREFILL case=%s phase=%s prompt=%d cached=%d output=%d prefill_ms=%.3f generation_ms=%.3f wall_ms=%.3f passed=%v answer=%q",c.ID,phase.name,s.Metrics.PromptTokens,*s.Metrics.CachedTokens,s.Metrics.OutputTokens,s.Metrics.PromptMs,s.Metrics.GenerationMs,s.WallMs,s.Passed,s.Answer)
   }
   reply,e:=engine.Client.Chat(ctx,"local-gguf",[]ChatMessage{{Role:"user",Content:"Reply only with the word OK."}})
   if e!=nil||reply.Metrics==nil||!strings.EqualFold(normalizeQualityAnswer(reply.Text),"ok"){t.Errorf("%s production telemetry or chat unavailable: %v",c.ID,e);failures++}
  }()
 }
 corpus,_:=json.Marshal(cases)
 report:=map[string]any{"schema":"nexus-prefill-v1","model":id,"digest":digest,"runtime":PinnedLlamaVersion,"corpusSha256":fmt.Sprintf("%x",sha256.Sum256(corpus)),"cases":cases,"samples":samples,"failures":failures,"settings":map[string]any{"contextTokens":8192,"gpuLayers":0,"temperature":0,"seed":42,"maxTokens":16},"note":"Two independent CPU engine processes, one per synthetic workload. Explicit no-cache versus existing default cache policy, paired exact repeat and changed suffix. One sample per condition; ordering/cache effects are intentional. Engine-reported phase durations differ from end-to-end wall time. Not a general accuracy evaluation or a production speedup."}
 if dest:=os.Getenv("NEXUS_PREFILL_REPORT");dest!=""{raw,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};if e=os.WriteFile(dest,raw,0600);e!=nil{t.Fatal(e)}}
 t.Logf("PREFILL SUMMARY samples=%d failures=%d",len(samples),failures)
 if failures>0{t.Errorf("%d experiment failures",failures)}
}
