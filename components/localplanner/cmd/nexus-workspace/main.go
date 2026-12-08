package main
import (
 "context"
 _ "embed"
 "flag"
 "fmt"
 "os"
 "os/exec"
 "os/signal"
 "path/filepath"
 "runtime"
 "syscall"
 "time"
 "nexus.local/localplanner"
)

//go:embed workspace.html
var page []byte

func openBrowser(url string)error{
 var c *exec.Cmd
 switch runtime.GOOS {
 case "windows":c=exec.Command("rundll32.exe","url.dll,FileProtocolHandler",url)
 case "darwin":c=exec.Command("open",url)
 default:c=exec.Command("xdg-open",url)
 }
 if e:=c.Start();e!=nil{return e}
 go func(){_ = c.Wait()}()
 return nil
}
func run()int{
 model:=flag.String("model","","Preferred installed local model (optional)")
 port:=flag.Int("ollama-port",11434,"Loopback Ollama port")
 llamaPort:=flag.Int("llama-port",0,"Use an already running loopback llama-server instead of Ollama (0 disables)")
 llamaExe:=flag.String("llama-exe","","Trusted local llama-server executable (managed mode)")
 gguf:=flag.String("gguf","","Local GGUF file (managed mode)")
 gpuLayers:=flag.Int("llama-gpu-layers",0,"GPU layers in managed mode (default CPU only)")
 timeout:=flag.Int("timeout",120,"Model request deadline in seconds")
 noOpen:=flag.Bool("no-open",false,"Print local URL without opening browser")
 choose:=flag.Bool("choose-engine",false,"Open Windows engine and file selection dialogs")
 chatDir:=flag.String("chat-store","","Optional local chat snapshot directory (default: user config)")
 noChatStore:=flag.Bool("no-chat-store",false,"Disable local chat snapshots")
 flag.Parse()
 if flag.NArg()!=0||*timeout<1||*timeout>600||(*llamaExe=="")!=(*gguf=="")||(*gguf!=""&&*llamaPort!=0)||(*gguf==""&&*gpuLayers!=0)||*gpuLayers<0||*gpuLayers>999{flag.Usage();return 2}
 interactive:=*choose||runtime.GOOS=="windows"&&len(os.Args)==1
 remember:=false
 if interactive{
  if *noOpen||*gguf!=""||*llamaPort!=0||*gpuLayers!=0||*model!=""{flag.Usage();return 2}
  selected,e:=chooseEngine()
  if e!=nil{fmt.Fprintln(os.Stderr,e);showStartupError("Не удалось открыть окно выбора движка.");return 2}
  if selected.cancelled{return 0}
  *llamaExe,*gguf=selected.executable,selected.gguf
  remember=selected.remember
 }
 duration:=time.Duration(*timeout)*time.Second
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 var backend localplanner.Backend
 if *gguf!=""{
  fmt.Fprintln(os.Stderr,"Loading local GGUF (CPU by default; no model download)...")
  managed,e:=localplanner.StartManagedLlama(ctx,*llamaExe,*gguf,*gpuLayers,duration);if e!=nil{fmt.Fprintln(os.Stderr,e);if interactive{showStartupError("Не удалось загрузить GGUF. Проверьте совместимость llama-server, модели и объём памяти. Подробности в консоли.")};return 2}
  defer managed.Close();backend=managed.Client
  if remember{
   path,e:=startupProfilePath();if e==nil{e=writeStartupProfile(path,startupSelection{executable:*llamaExe,gguf:*gguf})}
   if e!=nil{fmt.Fprintln(os.Stderr,"Could not save GGUF profile");showStartupError("Модель запущена, но не удалось сохранить пути для следующего запуска.")}
  }
 }else if *llamaPort!=0{
  client,e:=localplanner.NewLlamaClient(*llamaPort,duration);if e!=nil{fmt.Fprintln(os.Stderr,e);return 2};backend=client
 }else{
  client,e:=localplanner.NewClient(*port,duration);if e!=nil{fmt.Fprintln(os.Stderr,e);return 2};backend=client
 }
 var store *localplanner.ChatStore
 if !*noChatStore{
  dir:=*chatDir
  if dir==""{if config,e:=os.UserConfigDir();e==nil{dir=filepath.Join(config,"NEXUS-AI-Workspace","chats")}}
  if dir!=""{store=localplanner.NewChatStore(dir)}
 }
 workspace,e:=localplanner.NewWorkspaceWithStore(page,backend,*model,duration,localplanner.FindPDFExtractor(),localplanner.FindOCRExtractor(),store);if e!=nil{fmt.Fprintln(os.Stderr,e);return 2}
 defer workspace.Close()
 go func(){<-ctx.Done();_ = workspace.Close()}()
 fmt.Println(workspace.URL)
 if !*noOpen{if e=openBrowser(workspace.URL+"#chat");e!=nil{fmt.Fprintln(os.Stderr,"Open the printed local URL in your browser.")}}
 if e=workspace.Serve();e!=nil{fmt.Fprintln(os.Stderr,"Workspace stopped:",e);return 1}
 return 0
}
func main(){os.Exit(run())}
