package main
import("context";"errors";"fmt";"os";"os/signal";"strings";"syscall";"time")
func main(){var e error;if len(os.Args)>1&&os.Args[1]=="local"{e=local()}else if len(os.Args)>1&&os.Args[1]=="discover"{e=discover()}else if len(os.Args)==1&&embeddedWorkspace!=""{e=embeddedLocal(true)}else if len(os.Args)==1{e=run()}else{e=errors.New("usage: discover | local models | local ask MODEL | local route MODEL | local serve HTML")};if e!=nil&&!errors.Is(e,context.Canceled){fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
func token()string{return strings.TrimSpace(os.Getenv("NEXUS_TELEGRAM_BOT_TOKEN"))}
func discover()error{
 t,e:=NewTelegram(token());if e!=nil{return e};ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 me,e:=t.GetMe(ctx);if e!=nil||!me.IsBot{return errors.New("Telegram authentication failed")}
 w,e:=t.GetWebhook(ctx);if e!=nil{return e};if w.URL!=""{return errors.New("webhook exists; disable it manually")}
 ids,e:=t.Discover(ctx);if e!=nil{return e};if len(ids)==0{fmt.Println("No private chat IDs. Send /start to the bot and run discover again.");return nil}
 fmt.Println("Private chat IDs (message text was not logged):");for _,id:=range ids{fmt.Println(id)};return nil
}
func run()error{
 t,e:=NewTelegram(token());if e!=nil{return errors.New("set NEXUS_TELEGRAM_BOT_TOKEN securely; never commit it")}
 ids,e:=parseIDs(os.Getenv("NEXUS_TELEGRAM_ALLOWED_CHAT_IDS"));if e!=nil{return e}
 o,e:=NewOllama(os.Getenv("NEXUS_OLLAMA_URL"));if e!=nil{return e}
 b:=NewBridge(t,o,ids,strings.TrimSpace(os.Getenv("NEXUS_TELEGRAM_DEFAULT_MODEL")))
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop();return b.Run(ctx)
}

func local()error{
 if len(os.Args)==3&&os.Args[2]=="embedded"{return embeddedLocal(false)}
 o,e:=NewOllama(os.Getenv("NEXUS_OLLAMA_URL"));if e!=nil{return e}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 if len(os.Args)==4&&os.Args[2]=="serve"{return serveLocalWorkspace(ctx,os.Args[3],o)}
 ctx,cancel:=context.WithTimeout(ctx,2*time.Minute);defer cancel()
 args:=os.Args[2:];route:=len(args)==2&&args[0]=="route"
 if route{args=[]string{"ask",args[1]}}
 return runLocalCLI(ctx,args,os.Stdin,os.Stdout,o.Models,func(c context.Context,model,question string)(string,error){
  if route{return classifyLocalTask(c,question,func(c context.Context,system,task string)(string,error){
   return o.Chat(c,model,[]Msg{{Role:"system",Content:system},{Role:"user",Content:task}})
  })}
  return o.Chat(c,model,[]Msg{{Role:"system",Content:systemPrompt},{Role:"user",Content:question}})
 })
}

func embeddedLocal(open bool)error{
 if embeddedWorkspace==""{return errors.New("this binary does not include the AI workspace")}
 o,e:=NewOllama(os.Getenv("NEXUS_OLLAMA_URL"));if e!=nil{return e}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 return serveLocalWorkspacePage(ctx,embeddedWorkspace,o,open)
}
