package main
import (
 "context"
 "encoding/json"
 "flag"
 "fmt"
 "io"
 "os"
 "os/signal"
 "time"
 "nexus.local/localplanner"
)
func run()int{
 model:=flag.String("model","","Exact installed local model")
 port:=flag.Int("port",11434,"Local Ollama port")
 timeout:=flag.Int("timeout",120,"Total request deadline in seconds")
 list:=flag.Bool("list",false,"Show local hardware and installed model fit diagnostics")
 benchmark:=flag.Bool("benchmark",false,"Run a bounded local inference speed test for the selected model")
 flag.Parse()
 if flag.NArg()!=0||(*list&&*benchmark)||(*list&&*model!="")||(!*list&&*model=="")||*timeout<1||*timeout>600{flag.Usage();return 2}
 c,e:=localplanner.NewClient(*port,time.Duration(*timeout)*time.Second);if e!=nil{fmt.Fprintln(os.Stderr,e);return 2}
 interrupt,stop:=signal.NotifyContext(context.Background(),os.Interrupt);defer stop()
 var raw []byte
 if !*list&&!*benchmark{raw,e=io.ReadAll(io.LimitReader(os.Stdin,localplanner.MaxTask+1));if e!=nil||len(raw)>localplanner.MaxTask{fmt.Fprintln(os.Stderr,"invalid task input");return 2}}
 ctx,cancel:=context.WithTimeout(interrupt,time.Duration(*timeout)*time.Second);defer cancel()
 var value any
 if *list{value,e=c.Diagnostics(ctx)}else if *benchmark{value,e=c.Benchmark(ctx,*model)}else{value,e=c.Generate(ctx,*model,string(raw))}
 if e!=nil{fmt.Fprintln(os.Stderr,e);return 2}
 out:=json.NewEncoder(os.Stdout);out.SetIndent("","  ")
 if e=out.Encode(value);e!=nil{return 2};return 0
}
func main(){os.Exit(run())}
