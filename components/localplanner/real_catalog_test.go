package localplanner

import (
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "runtime"
 "strings"
 "testing"
 "time"
)

type catalogQualityCase struct{lang,prompt,want string}
var catalogQualityCases=[]catalogQualityCase{
 {"EN","What is 2 + 3? Reply with only the number.","5"},
 {"EN","Extract the order number from: Order number: 731. Reply with only the number.","731"},
 {"EN","Translate 'cat' into Russian. Reply with one Russian word only.","кошка"},
 {"EN","Which is larger, 9 or 4? Reply with only the number.","9"},
 {"RU","Сколько будет 7 минус 4? Ответь только числом.","3"},
 {"RU","Из строки «Код заказа: 826» извлеки номер. Ответь только числом.","826"},
 {"RU","Переведи слово «собака» на английский. Ответь одним словом.","dog"},
 {"RU","Какое число больше: 6 или 2? Ответь только числом.","6"},
}
func normalizeQualityAnswer(s string)string{return strings.ToLower(strings.Trim(strings.TrimSpace(s)," \t\r\n.\"'«»"))}

// Separate, explicitly enabled network acceptance test. Not part of routine CI.
func TestRealCatalogQwen(t *testing.T){
 if os.Getenv("NEXUS_REAL_CATALOG")!="1"{t.Skip("real catalog test not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 ctx,cancel:=context.WithTimeout(context.Background(),13*time.Minute);defer cancel()
 root:=t.TempDir()
 start:=time.Now()
 model,e:=DownloadCatalogGGUF(ctx,"qwen25-05b",root);if e!=nil{t.Fatal("real official catalog download:",e)}
 t.Logf("real Qwen catalog download=%v",time.Since(start))
 start=time.Now()
 again,e:=DownloadCatalogGGUF(ctx,"qwen25-05b",root);if e!=nil||again!=model{t.Fatal("verified cache reuse",e)}
 f,e:=os.Open(model);if e!=nil{t.Fatal(e)}
 h:=sha256.New();n,e:=io.Copy(h,f);_ = f.Close()
 if e!=nil||n!=491400032||fmt.Sprintf("%x",h.Sum(nil))!=catalog[0].digest{t.Fatal("real model identity mismatch",e)}
 t.Logf("verified cache reuse and independent hash=%v, bytes=%d, sha256=%x",time.Since(start),n,h.Sum(nil))
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal("real runtime installation",e)}
 start=time.Now()
 engine,e:=StartManagedLlama(ctx,exe,model,0,120*time.Second);if e!=nil{t.Fatal("Qwen startup",e)}
 defer engine.Close()
 t.Logf("real Qwen startup=%v",time.Since(start))
 result,e:=engine.Client.Benchmark(ctx,"local-gguf");if e!=nil{t.Fatal("real speed test",e)}
 t.Logf("real Qwen benchmark=%.3f tok/s, output=%d tokens, generation=%.2fms, prompt=%d tokens / %.2fms, wall=%.2fms, load unavailable=%t",result.TokensPerSecond,result.OutputTokens,result.GenerationDurationMs,result.PromptTokens,result.PromptEvalDurationMs,result.TotalDurationMs,result.LoadDurationUnavailable)
 passed:=map[string]int{"RU":0,"EN":0};total:=map[string]int{"RU":0,"EN":0}
 for i,sample:=range catalogQualityCases{
  start=time.Now()
  reply,e:=engine.Client.Chat(ctx,"local-gguf",[]ChatMessage{{Role:"user",Content:sample.prompt}})
  if e!=nil{t.Fatalf("real chat case %d: %v",i+1,e)}
  ok:=!reply.Truncated&&normalizeQualityAnswer(reply.Text)==sample.want
  total[sample.lang]++;if ok{passed[sample.lang]++}
  t.Logf("Qwen case=%d lang=%s exact=%t latency=%v truncated=%t answer=%q expected=%q",i+1,sample.lang,ok,time.Since(start),reply.Truncated,reply.Text,sample.want)
 }
 t.Logf("Qwen small exact suite: RU=%d/%d EN=%d/%d; not a general accuracy measure; production chat sampling settings",passed["RU"],total["RU"],passed["EN"],total["EN"])
 engine.Close()
 select{case <-engine.done:default:t.Fatal("real Qwen process not reaped")}
}
