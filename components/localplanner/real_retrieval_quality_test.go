package localplanner

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "regexp"
 "runtime"
 "strings"
 "testing"
 "time"
)

type retrievalVariant struct{Name,Prompt string;Bytes,Covered int}
type retrievalCase struct{ID,Question string;Expected,Forbidden []string;Variants []retrievalVariant}
type retrievalFixture struct{Schema string;Cases []retrievalCase}
type retrievalResult struct{
 Case,Variant,Answer,FinishReason,Failure string
 Passed bool
 InputTokens int
 WallMs float64
 Metrics *ChatMetrics
}
var retrievalCodePattern=regexp.MustCompile("(?i)\\b[A-Z]{2}-[0-9]{3}\\b")
func retrievalGrade(answer string,expected []string)bool{
 seen:=map[string]bool{}
 for _,code:=range retrievalCodePattern.FindAllString(answer,-1){seen[strings.ToUpper(code)]=true}
 if len(seen)!=len(expected){return false}
 for _,code:=range expected{if !seen[code]{return false}}
 return true
}
func TestRetrievalCodeGrade(t *testing.T){
 for _,tt:=range []struct{answer string;want bool}{
  {"ZX-741",true},{"Код: zx-741 (источник №3).",true},{"ZX-741; ZX-741",true},
  {"ZX-7410",false},{"AZX-741",false},{"ZX-741 и AC-129",false},{"AC-129",false},{"",false},
 }{if retrievalGrade(tt.answer,[]string{"ZX-741"})!=tt.want{t.Fatal(tt)}}
 if !retrievalGrade("BT-317; DF-864",[]string{"BT-317","DF-864"})||retrievalGrade("DF-864",[]string{"BT-317","DF-864"}){t.Fatal("multi-source grading")}
}
func retrievalCompletion(ctx context.Context,client *LlamaClient,c retrievalCase,v retrievalVariant)retrievalResult{
 result:=retrievalResult{Case:c.ID,Variant:v.Name}
 fail:=func(message string)retrievalResult{result.Failure=message;return result}
 body:=map[string]any{"model":"local-gguf","messages":[]ChatMessage{{Role:"user",Content:v.Prompt}},"stream":false,"max_tokens":128,"temperature":0,"seed":42,"cache_prompt":false}
 countCtx,stop:=context.WithTimeout(ctx,2*time.Second)
 count,e:=probeChatTokenCount(countCtx,client.transport,body);stop()
 if e!=nil{return fail("token count unavailable")};result.InputTokens=count
 if cap,ok:=probeOutputBudget(count,8192,128);!ok||cap!=128{return fail("input exceeds experiment budget")}
 started:=time.Now();reply,e:=client.transport.request(ctx,"POST","/v1/chat/completions",body);result.WallMs=float64(time.Since(started))/float64(time.Millisecond)
 if e!=nil{return fail("completion request failed")}
 choices,ok:=reply["choices"].([]any);if reply["model"]!="local-gguf"||!ok||len(choices)!=1{return fail("invalid completion envelope")}
 choice,ok:=choices[0].(map[string]any);if !ok{return fail("invalid choice")}
 message,ok:=choice["message"].(map[string]any);if !ok||message["role"]!="assistant"||message["function_call"]!=nil{return fail("invalid assistant message")}
 if calls:=message["tool_calls"];calls!=nil{a,ok:=calls.([]any);if !ok||len(a)!=0{return fail("unexpected tool calls")}}
 result.Answer,_=message["content"].(string);result.FinishReason,_=choice["finish_reason"].(string)
 if !validChatReply(result.Answer)||result.FinishReason!="stop"&&result.FinishReason!="length"{return fail("invalid answer")}
 result.Metrics=llamaChatMetrics(reply)
 if result.Metrics==nil||result.Metrics.PromptTokens!=count||result.Metrics.CachedTokens==nil||*result.Metrics.CachedTokens!=0{return fail("missing or inconsistent cold phase telemetry")}
 result.Passed=result.FinishReason=="stop"&&retrievalGrade(result.Answer,c.Expected)
 return result
}
func TestRealRetrievalComparison(t *testing.T){
 if os.Getenv("NEXUS_REAL_RETRIEVAL")!="1"{t.Skip("real retrieval experiment not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 raw,e:=os.ReadFile(os.Getenv("NEXUS_RETRIEVAL_FIXTURE"));if e!=nil{t.Fatal(e)}
 if len(raw)>1<<20{t.Fatal("fixture too large")}
 var fixture retrievalFixture
 if e=json.Unmarshal(raw,&fixture);e!=nil||fixture.Schema!="nexus-retrieval-fixture-v1"||len(fixture.Cases)!=4{t.Fatal("invalid fixture",e)}
 for _,c:=range fixture.Cases{
  if len(c.Expected)<1||len(c.Expected)>2||len(c.Variants)!=3{t.Fatal("invalid case",c.ID)}
  for i,v:=range c.Variants{if v.Name!=[]string{"full","top1","top3"}[i]||v.Bytes!=len(v.Prompt)||!validChat([]ChatMessage{{Role:"user",Content:v.Prompt}}){t.Fatal(c.ID,v.Name)}}
  if c.Variants[0].Covered!=len(c.Expected)||c.Variants[1].Covered!=1||c.Variants[2].Covered!=len(c.Expected){t.Fatal("incorrect fixture coverage",c.ID)}
 }
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 const id="qwen25-15b"
 digest:="";for _,entry:=range catalog{if entry.ID==id{digest=entry.digest;break}}
 if digest==""{t.Fatal("model not pinned")}
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 weights,e:=DownloadCatalogGGUF(ctx,id,t.TempDir());if e!=nil{t.Fatal(e)}
 engine,e:=startManagedLlamaWithContext(ctx,exe,weights,0,240*time.Second,8192);if e!=nil{t.Fatal(e)};defer engine.Close()
 results:=[]retrievalResult{};passes:=map[string]int{"full":0,"top1":0,"top3":0};failures:=0
 for i,c:=range fixture.Cases{
  order:=[]int{0,1,2};if i%2==1{order=[]int{2,1,0}}
  for _,j:=range order{
   r:=retrievalCompletion(ctx,engine.Client,c,c.Variants[j]);results=append(results,r)
   if r.Failure!=""{failures++;t.Logf("RETRIEVAL case=%s variant=%s failure=%q",r.Case,r.Variant,r.Failure);continue}
   if r.Passed{passes[r.Variant]++}
   t.Logf("RETRIEVAL case=%s variant=%s input=%d prefill_ms=%.3f wall_ms=%.3f passed=%v answer=%q",r.Case,r.Variant,r.InputTokens,r.Metrics.PromptMs,r.WallMs,r.Passed,r.Answer)
  }
 }
 report:=map[string]any{"schema":"nexus-retrieval-comparison-v1","model":id,"digest":digest,"runtime":PinnedLlamaVersion,"fixtureSha256":fmt.Sprintf("%x",sha256.Sum256(raw)),"results":results,"passes":passes,"failures":failures,"note":"Four synthetic RU/EN exact-code extraction cases; full source set versus first or first three actual BM25 fragments. Identical production draft template, cold requests, seed 42, temperature 0, output cap 128, context 8192. Score requires exact set of codes and completed response; does not establish citation accuracy or general reasoning. No training or automatic changes."}
 if dest:=os.Getenv("NEXUS_RETRIEVAL_REPORT");dest!=""{b,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};if e=os.WriteFile(dest,b,0600);e!=nil{t.Fatal(e)}}
 t.Logf("RETRIEVAL SUMMARY full=%d/4 top1=%d/4 top3=%d/4 failures=%d",passes["full"],passes["top1"],passes["top3"],failures)
 if failures>0{t.Errorf("%d retrieval experiment failures",failures)}
}
