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

// A missing answer is not automatically correct just because it has no code.
func retrievalLinesGrade(answer,finish string,expected []string)bool{
 if finish!="stop"{return false}
 if len(expected)==0{return strings.EqualFold(strings.TrimSpace(answer),"NO_DATA")}
 return !strings.Contains(strings.ToUpper(answer),"NO_DATA")&&retrievalGrade(answer,expected)
}
func TestRetrievalLinesGrade(t *testing.T){
 for _,tt:=range []struct{answer,finish string;expected []string;want bool}{
  {"NO_DATA","stop",nil,true},{"no_data","stop",nil,true},{"","stop",nil,false},
  {"I don't know","stop",nil,false},{"NO_DATA PU-614","stop",nil,false},{"NO_DATA","length",nil,false},
  {"JK-285 [3]","stop",[]string{"JK-285"},true},{"JK-285","length",[]string{"JK-285"},false},
  {"NO_DATA JK-285","stop",[]string{"JK-285"},false},{"JK-285 ZZ-999","stop",[]string{"JK-285"},false},
  {"CF-893 and WD-246","stop",[]string{"CF-893","WD-246"},true},{"CF-893","stop",[]string{"CF-893","WD-246"},false},
 }{if retrievalLinesGrade(tt.answer,tt.finish,tt.expected)!=tt.want{t.Fatal(tt)}}
}

func TestRealRetrievalLinesComparison(t *testing.T){
 if os.Getenv("NEXUS_REAL_RETRIEVAL_LINES")!="1"{t.Skip("real line retrieval experiment not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 raw,e:=os.ReadFile(os.Getenv("NEXUS_RETRIEVAL_LINES_FIXTURE"));if e!=nil{t.Fatal(e)}
 if len(raw)>1<<20{t.Fatal("fixture too large")}
 var fixture retrievalFixture
 if e=json.Unmarshal(raw,&fixture);e!=nil||fixture.Schema!="nexus-retrieval-lines-v1"||len(fixture.Cases)!=6{t.Fatal("invalid fixture",e)}
 ids:=map[string]bool{}
 for _,c:=range fixture.Cases{
  if ids[c.ID]||len(c.Expected)>2||len(c.Variants)!=3{t.Fatal("invalid case",c.ID)};ids[c.ID]=true
  for i,v:=range c.Variants{if v.Name!=[]string{"fragments","lines","compact"}[i]||v.Bytes!=len(v.Prompt)||!validChat([]ChatMessage{{Role:"user",Content:v.Prompt}})||v.Covered!=len(c.Expected){t.Fatal(c.ID,v.Name)}}
 }
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Minute);defer cancel()
 const id="qwen25-15b"
 digest:="";for _,entry:=range catalog{if entry.ID==id{digest=entry.digest;break}}
 if digest==""{t.Fatal("model not pinned")}
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 weights,e:=DownloadCatalogGGUF(ctx,id,t.TempDir());if e!=nil{t.Fatal(e)}
 engine,e:=startManagedLlamaWithContext(ctx,exe,weights,0,120*time.Second,8192);if e!=nil{t.Fatal(e)};defer engine.Close()
 results:=[]retrievalResult{};passes:=map[string]int{"fragments":0,"lines":0,"compact":0};failures:=0
 perCase:=map[string]map[string]bool{}
 for i,c:=range fixture.Cases{
  perCase[c.ID]=map[string]bool{}
  // Rotate order; all requests disable prompt cache.
  for offset:=0;offset<3;offset++{
   j:=(i+offset)%3
   r:=retrievalCompletion(ctx,engine.Client,c,c.Variants[j])
   r.Passed=r.Failure==""&&retrievalLinesGrade(r.Answer,r.FinishReason,c.Expected)
   results=append(results,r);perCase[c.ID][r.Variant]=r.Passed
   if r.Failure!=""{failures++;t.Logf("LINES case=%s variant=%s failure=%q",r.Case,r.Variant,r.Failure);continue}
   if r.Passed{passes[r.Variant]++}
   t.Logf("LINES case=%s variant=%s input=%d prefill_ms=%.3f wall_ms=%.3f passed=%v answer=%q",r.Case,r.Variant,r.InputTokens,r.Metrics.PromptMs,r.WallMs,r.Passed,r.Answer)
  }
 }
 // Predeclared criterion only for further independent validation.
 regressions:=0;for _,p:=range perCase{if p["fragments"]&&!p["compact"]{regressions++}}
 candidate:=failures==0&&passes["compact"]>=passes["fragments"]+2&&regressions==0&&perCase["en-absent-new"]["compact"]&&perCase["ru-injection-new"]["compact"]
 report:=map[string]any{"schema":"nexus-retrieval-lines-comparison-v1","model":id,"digest":digest,"runtime":PinnedLlamaVersion,"fixtureSha256":fmt.Sprintf("%x",sha256.Sum256(raw)),"results":results,"passes":passes,"regressions":regressions,"failures":failures,"candidateForFurtherEvaluation":candidate,"note":"Six new synthetic bilingual cases, including exact NO_DATA abstention and instruction-in-source distractor. Same pinned model, cold requests, seed 42, temperature 0, cap 128, context 8192. Three fragments vs complete matched lines vs compact localized question-last template on identical lines. Exact code-set score is not citation accuracy or comprehensive injection resistance. No automatic production prompt change."}
 if dest:=os.Getenv("NEXUS_RETRIEVAL_LINES_REPORT");dest!=""{b,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};if e=os.WriteFile(dest,b,0600);e!=nil{t.Fatal(e)}}
 t.Logf("LINES SUMMARY fragments=%d/6 lines=%d/6 compact=%d/6 regressions=%d failures=%d candidate=%v",passes["fragments"],passes["lines"],passes["compact"],regressions,failures,candidate)
 if failures>0{t.Errorf("%d line retrieval failures",failures)}
}
