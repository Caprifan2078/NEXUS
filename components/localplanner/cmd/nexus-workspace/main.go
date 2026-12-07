package main
import (
 _ "embed"
 "flag"
 "fmt"
 "os"
 "os/exec"
 "os/signal"
 "runtime"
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
 timeout:=flag.Int("timeout",120,"Model request deadline in seconds")
 noOpen:=flag.Bool("no-open",false,"Print local URL without opening browser")
 flag.Parse()
 if flag.NArg()!=0||*timeout<1||*timeout>600{flag.Usage();return 2}
 duration:=time.Duration(*timeout)*time.Second
 var backend localplanner.Backend
 if *llamaPort!=0{
  client,e:=localplanner.NewLlamaClient(*llamaPort,duration);if e!=nil{fmt.Fprintln(os.Stderr,e);return 2};backend=client
 }else{
  client,e:=localplanner.NewClient(*port,duration);if e!=nil{fmt.Fprintln(os.Stderr,e);return 2};backend=client
 }
 workspace,e:=localplanner.NewWorkspaceWithEngines(page,backend,*model,duration,localplanner.FindPDFExtractor(),localplanner.FindOCRExtractor());if e!=nil{fmt.Fprintln(os.Stderr,e);return 2}
 defer workspace.Close()
 signals:=make(chan os.Signal,1);signal.Notify(signals,os.Interrupt);defer signal.Stop(signals)
 go func(){<-signals;_ = workspace.Close()}()
 fmt.Println(workspace.URL)
 if !*noOpen{if e=openBrowser(workspace.URL+"#chat");e!=nil{fmt.Fprintln(os.Stderr,"Open the printed local URL in your browser.")}}
 if e=workspace.Serve();e!=nil{fmt.Fprintln(os.Stderr,"Workspace stopped:",e);return 1}
 return 0
}
func main(){os.Exit(run())}
