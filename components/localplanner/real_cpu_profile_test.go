package localplanner

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "runtime"
 "testing"
 "time"
)

type cpuTrialCase struct{ID,Prompt,Expected string}
func cpuTrialCases()[]cpuTrialCase{
 return []cpuTrialCase{
  {"long-ru",contextBudgetPrompt(8192,true,false,false),"z-692"},
  {"dense-en",contextBudgetPrompt(4096,false,true,false),"z-692"},
 }
}
func TestCPUTrialCorpus(t *testing.T){
 for _,c:=range cpuTrialCases(){if !validChat([]ChatMessage{{Role:"user",Content:c.Prompt}})||c.Expected==""{t.Fatal(c.ID)}}
 if len(cpuTrialCases()[1].Prompt)!=4096{t.Fatal("dense fixture changed")}
}

type cpuTrialResult struct{
 Profile string
 Sample int
 Settings managedCPUProfile
 StartupMs int64
 Ready,After comparisonMemory
 Samples []prefillSample
 DecodeTokensPerSecond float64
 Failure string
}

func TestRealCPUProfileComparison(t *testing.T){
 if os.Getenv("NEXUS_REAL_CPU_PROFILE")!="1"{t.Skip("real CPU profile experiment not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 ctx,cancel:=context.WithTimeout(context.Background(),25*time.Minute);defer cancel()
 const id="qwen25-15b"
 digest:="";for _,entry:=range catalog{if entry.ID==id{digest=entry.digest;break}}
 if digest==""{t.Fatal("model not pinned")}
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 weights,e:=DownloadCatalogGGUF(ctx,id,t.TempDir());if e!=nil{t.Fatal(e)}
 threads:=runtime.NumCPU();if threads>16{threads=16}
 baseline:=managedCPUProfile{};batchThreads:=managedCPUProfile{BatchThreads:threads};microBatch:=managedCPUProfile{MicroBatch:1024}
 profiles:=[]struct{name string;settings managedCPUProfile}{
  {"auto",baseline},{"batch-threads",batchThreads},{"micro-batch",microBatch},
  {"micro-batch",microBatch},{"batch-threads",batchThreads},{"auto",baseline},
 }
 cases:=cpuTrialCases();results:=[]cpuTrialResult{};failures:=0
 for i,p:=range profiles{
  func(){
   r:=cpuTrialResult{Profile:p.name,Sample:i+1,Settings:p.settings,Samples:[]prefillSample{}}
   defer func(){results=append(results,r)}()
   fail:=func(message string){r.Failure=message;failures++;t.Logf("CPU PROFILE failure profile=%s sample=%d: %s",p.name,i+1,message)}
   start:=time.Now();engine,e:=startManagedLlamaWithCPUProfile(ctx,exe,weights,0,240*time.Second,8192,p.settings);if e!=nil{fail("startup failed");return};defer engine.Close()
   r.StartupMs=time.Since(start).Milliseconds()
   sample,closeHandle,e:=openComparisonMemory(engine.cmd.Process.Pid);if e!=nil{fail("memory handle unavailable");return};defer closeHandle()
   r.Ready,e=sample();if e!=nil||!r.Ready.Known{fail("ready memory unavailable");return}
   for _,c:=range cases{
    s:=prefillCompletion(ctx,engine.Client,c.ID,"cold",c.Prompt,c.Expected,true);r.Samples=append(r.Samples,s)
    if s.Failure!=""{fail(s.Failure);return}
    if *s.Metrics.CachedTokens!=0{fail("unexpected cache reuse");return}
    t.Logf("CPU PROFILE profile=%s sample=%d case=%s input=%d prefill_ms=%.3f generation_ms=%.3f wall_ms=%.3f passed=%v answer=%q",p.name,i+1,c.ID,s.Metrics.PromptTokens,s.Metrics.PromptMs,s.Metrics.GenerationMs,s.WallMs,s.Passed,s.Answer)
   }
   speed,e:=engine.Client.Benchmark(ctx,"local-gguf");if e!=nil{fail("decode benchmark failed");return};r.DecodeTokensPerSecond=speed.TokensPerSecond
   r.After,e=sample();if e!=nil||!r.After.Known{fail("final memory unavailable");return}
   t.Logf("CPU PROFILE SUMMARY profile=%s sample=%d decode_tps=%.3f peak=%d private_commit=%d startup_ms=%d",p.name,i+1,r.DecodeTokensPerSecond,r.After.PeakWorkingSetBytes,r.After.PrivateCommitBytes,r.StartupMs)
  }()
 }
 corpus,_:=json.Marshal(cases)
 report:=map[string]any{"schema":"nexus-cpu-profile-v1","model":id,"digest":digest,"runtime":PinnedLlamaVersion,"logicalCPUs":runtime.NumCPU(),"corpusSha256":fmt.Sprintf("%x",sha256.Sum256(corpus)),"cases":cases,"results":results,"failures":failures,"note":"Six independent processes, symmetric order auto/threads/micro/micro/threads/auto, two cold prompts each, default generation threads, one changed prefill parameter at a time. CPU only, context 8192, same weights, temperature 0, seed 42, 16 output tokens. Decode uses existing 96-token benchmark; memory is engine process only. Accuracy is two synthetic extraction prompts per process; no automatic production changes."}
 if dest:=os.Getenv("NEXUS_CPU_PROFILE_REPORT");dest!=""{raw,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};if e=os.WriteFile(dest,raw,0600);e!=nil{t.Fatal(e)}}
 t.Logf("CPU PROFILE TOTAL processes=%d failures=%d logical_cpu=%d",len(results),failures,runtime.NumCPU())
 if failures>0{t.Errorf("%d CPU profile failures",failures)}
}
