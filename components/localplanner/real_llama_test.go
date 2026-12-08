package localplanner

import(
 "context"
 "os"
 "runtime"
 "strings"
 "testing"
 "time"
)

// This test performs real inference only when a local fixture is explicitly
// provided. The dedicated Windows workflow supplies the pinned test weights.
func TestRealLlamaSmoke(t *testing.T){
 model:=os.Getenv("NEXUS_REAL_GGUF")
 if model==""{t.Skip("real GGUF fixture not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("pinned runtime is Windows amd64")}
 ctx,cancel:=context.WithTimeout(context.Background(),7*time.Minute);defer cancel()
 start:=time.Now()
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal("pinned real runtime installation:",e)}
 t.Logf("runtime=%s verified installation=%v",PinnedLlamaVersion,time.Since(start))
 start=time.Now()
 engine,e:=StartManagedLlama(ctx,exe,model,0,90*time.Second);if e!=nil{t.Fatal("real runtime startup:",e)}
 defer engine.Close()
 t.Logf("real model ready in %v",time.Since(start))
 if !managedAuthRequired(ctx,engine.Client.transport){t.Fatal("real server accepts unauthorized inference")}
 start=time.Now()
 result,e:=engine.Client.transport.request(ctx,"POST","/completion",map[string]any{"prompt":"Once upon a time","n_predict":24,"temperature":0,"stream":false})
 if e!=nil{t.Fatal("real completion:",e)}
 text,ok:=result["content"].(string);if !ok||strings.TrimSpace(text)==""{t.Fatal("real completion returned no text")}
 t.Logf("real completion: %d bytes in %v",len(text),time.Since(start))
 start=time.Now()
 reply,e:=engine.Client.Chat(ctx,"local-gguf",[]ChatMessage{{Role:"user",Content:"Once upon a time, there was a little"}})
 if e!=nil||!validChatReply(reply.Text){t.Fatal("real chat failed:",e)}
 t.Logf("real chat: %d bytes in %v; truncated=%t",len(reply.Text),time.Since(start),reply.Truncated)
 engine.Close()
 select{case <-engine.done:default:t.Fatal("real engine not reaped")}
 if _,e=engine.Client.Models(ctx);e==nil{t.Fatal("real engine discovery succeeded after shutdown")}
}
