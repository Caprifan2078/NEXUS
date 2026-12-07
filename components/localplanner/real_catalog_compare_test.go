package localplanner

import(
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "runtime"
 "strings"
 "testing"
 "time"
)

type comparisonCase struct{Language,Prompt,Expected string}
type comparisonAnswer struct{Case int; Language,Expected,Answer,Status string; LatencyMs int64}
type comparisonModel struct{
 ID,Name,Digest string
 Bytes int64
 DownloadMs,StartupMs int64
 TokensPerSecond float64
 Answers []comparisonAnswer
 Passed,Total,Errors int
 ProductionChat string
 Failure string
}
var comparisonCases=[]comparisonCase{
 {"EN","What is 2 + 3? Reply with only the number.","5"},
 {"EN","Extract the order number from: Order number: 731. Reply with only the number.","731"},
 {"EN","Translate 'cat' into Russian. Reply with one Russian word only.","кошка"},
 {"EN","Which is larger, 9 or 4? Reply with only the number.","9"},
 {"EN","A package contains 8 red and 5 blue pens. How many pens in total? Only the number.","13"},
 {"EN","Extract the final destination: From Oslo via Stockholm to Helsinki. Only the city.","helsinki"},
 {"EN","All boxes are empty. Box A is a box. Is box A empty? Reply yes or no only.","yes"},
 {"EN","Read the note: Delivery Monday; payment Friday. Which day is payment? Only the day.","friday"},
 {"RU","Сколько будет 7 минус 4? Ответь только числом.","3"},
 {"RU","Из строки «Код заказа: 826» извлеки номер. Ответь только числом.","826"},
 {"RU","Переведи слово «собака» на английский. Ответь одним словом.","dog"},
 {"RU","Какое число больше: 6 или 2? Ответь только числом.","6"},
 {"RU","В коробке 4 яблока и 8 груш. Сколько всего фруктов? Только число.","12"},
 {"RU","Из записи «Из Москвы через Тверь в Псков» извлеки конечный город. Только город в именительном падеже.","псков"},
 {"RU","Все папки пустые. А — папка. Пуста ли папка А? Только да или нет.","да"},
 {"RU","В записи сказано: отправка во вторник, доставка в четверг. В какой день доставка? Только название дня в именительном падеже.","четверг"},
}
func comparisonReply(ctx context.Context,c *LlamaClient,id,prompt string)(string,string,error){
 body:=map[string]any{"model":"local-gguf","messages":[]ChatMessage{{Role:"user",Content:prompt}},"stream":false,"max_tokens":128,"temperature":0,"seed":42}
 if id=="qwen3-4b"{body["reasoning_effort"]="none"}
 r,e:=c.transport.request(ctx,"POST","/v1/chat/completions",body);if e!=nil{return "","error",e}
 choices,ok:=r["choices"].([]any);if r["model"]!="local-gguf"||!ok||len(choices)!=1{return "","error",fmt.Errorf("unexpected response envelope")}
 choice,ok:=choices[0].(map[string]any);if !ok{return "","error",fmt.Errorf("invalid choice")}
 m,ok:=choice["message"].(map[string]any);if !ok||m["role"]!="assistant"{return "","error",fmt.Errorf("invalid assistant message")}
 if m["function_call"]!=nil{return "","error",fmt.Errorf("unexpected function call")}
 if calls:=m["tool_calls"];calls!=nil{a,ok:=calls.([]any);if !ok||len(a)!=0{return "","error",fmt.Errorf("unexpected tool calls")}}
 text,_:=m["content"].(string)
 reason,_:=choice["finish_reason"].(string)
 if reason=="length"{return text,"truncated",nil}
 if reason!="stop"||!validChatReply(text){return text,"error",fmt.Errorf("invalid completion")}
 return text,"ok",nil
}
func TestRealCatalogComparison(t *testing.T){
 if os.Getenv("NEXUS_REAL_COMPARE")!="1"{t.Skip("real comparison not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 ctx,cancel:=context.WithTimeout(context.Background(),25*time.Minute);defer cancel()
 runtimePath,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 root:=t.TempDir()
 results:=make([]comparisonModel,0,len(catalog))
 corpus,_:=json.Marshal(comparisonCases)
 for _,entry:=range catalog{
  t.Run(entry.ID,func(t *testing.T){
   r:=comparisonModel{ID:entry.ID,Name:entry.Name,Digest:entry.digest,Total:len(comparisonCases),Answers:[]comparisonAnswer{}}
   defer func(){results=append(results,r)}()
   fail:=func(message string,e error){r.Failure=message;t.Errorf("%s: %v",message,e)}
   start:=time.Now()
   path,e:=DownloadCatalogGGUF(ctx,entry.ID,root);if e!=nil{fail("download failed",e);return}
   r.DownloadMs=time.Since(start).Milliseconds()
   file,e:=os.Open(path);if e!=nil{fail("open weights",e);return}
   h:=sha256.New();n,e:=io.Copy(h,file);_ = file.Close()
   r.Bytes=n
   if e!=nil||n<=24||n>entry.MaxBytes||fmt.Sprintf("%x",h.Sum(nil))!=entry.digest{fail("weight identity mismatch",e);return}
   start=time.Now()
   engine,e:=StartManagedLlama(ctx,runtimePath,path,0,120*time.Second);if e!=nil{fail("startup failed",e);return}
   defer engine.Close()
   r.StartupMs=time.Since(start).Milliseconds()
   speed,e:=engine.Client.Benchmark(ctx,"local-gguf");if e!=nil{fail("speed test failed",e)}else{r.TokensPerSecond=speed.TokensPerSecond}
   // One ordinary production chat check, separate from the controlled suite.
   reply,e:=engine.Client.Chat(ctx,"local-gguf",[]ChatMessage{{Role:"user",Content:"Reply with only the word OK."}})
   r.ProductionChat="ok"
   if e!=nil{r.ProductionChat="error"}else if reply.Truncated{r.ProductionChat="truncated"}
   for i,sample:=range comparisonCases{
    started:=time.Now()
    text,status,e:=comparisonReply(ctx,engine.Client,entry.ID,sample.Prompt)
    if e!=nil{status="error";r.Errors++}
    if status=="ok"{
     if normalizeQualityAnswer(text)==sample.Expected{status="exact";r.Passed++}else{status="wrong"}
    }
    a:=comparisonAnswer{Case:i+1,Language:sample.Language,Expected:sample.Expected,Answer:strings.TrimSpace(text),Status:status,LatencyMs:time.Since(started).Milliseconds()}
    r.Answers=append(r.Answers,a)
    t.Logf("COMPARE model=%s case=%d lang=%s status=%s latency_ms=%d answer=%q expected=%q",r.ID,a.Case,a.Language,a.Status,a.LatencyMs,a.Answer,a.Expected)
   }
   t.Logf("COMPARE SUMMARY model=%s exact=%d/%d errors=%d tok_s=%.3f bytes=%d download_ms=%d startup_ms=%d production=%s",r.ID,r.Passed,r.Total,r.Errors,r.TokensPerSecond,r.Bytes,r.DownloadMs,r.StartupMs,r.ProductionChat)
   if r.Errors==r.Total{fail("all controlled requests failed",nil)}
   engine.Close()
   select{case <-engine.done:default:fail("engine not reaped",nil)}
  })
 }
 report:=map[string]any{"schema":"nexus-catalog-comparison-v1","runtime":PinnedLlamaVersion,"os":runtime.GOOS,"arch":runtime.GOARCH,"cpuThreads":runtime.NumCPU(),"corpusSha256":fmt.Sprintf("%x",sha256.Sum256(corpus)),"settings":map[string]any{"temperature":0,"seed":42,"maxTokens":128,"qwen3ReasoningEffort":"none","contextTokens":8192,"gpuLayers":0},"cases":comparisonCases,"models":results,"note":"Synthetic exact-answer smoke suite; not general accuracy or training. Raw completion speed test differs from chat test. Production chat uses normal settings."}
 if dest:=os.Getenv("NEXUS_COMPARE_REPORT");dest!=""{
  raw,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)}
  if e=os.WriteFile(dest,raw,0600);e!=nil{t.Fatal(e)}
 }
}
