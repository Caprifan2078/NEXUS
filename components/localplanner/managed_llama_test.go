package localplanner

import (
 "context"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)
func TestManagedEnvironment(t *testing.T){
 env:=managedEnvironment([]string{"PATH=fixture","llama_arg_host=0.0.0.0","LLAMA_API_KEY=old","GGML_RPC=x","HF_TOKEN=secret","HTTPS_PROXY=x","OTHER=ok"},"new")
 if strings.Join(env,";")!="PATH=fixture;OTHER=ok;LLAMA_API_KEY=new"{t.Fatal("unexpected child environment")}
}
func TestManagedProcessLifecycle(t *testing.T){
 dir:=t.TempDir()
 exe:=filepath.Join(dir,"llama-server");if runtime.GOOS=="windows"{exe+=".exe"}
 source:=filepath.Join(dir,"fixture.go")
 if e:=os.WriteFile(source,[]byte("package main\nimport(\"encoding/json\";\"flag\";\"net/http\";\"os\";\"strings\";\"strconv\")\nfunc main(){\n model:=flag.String(\"model\",\"\",\"\");alias:=flag.String(\"alias\",\"\",\"\");host:=flag.String(\"host\",\"\",\"\");port:=flag.Int(\"port\",0,\"\");ctx:=flag.Int(\"ctx-size\",0,\"\");parallel:=flag.Int(\"parallel\",0,\"\");gpu:=flag.Int(\"n-gpu-layers\",-1,\"\");ui:=flag.Bool(\"no-webui\",false,\"\");flag.Parse()\n key:=os.Getenv(\"LLAMA_API_KEY\")\n if *alias!=\"local-gguf\"||*host!=\"127.0.0.1\"||*ctx!=8192||*parallel!=1||*gpu!=0||!*ui||len(key)!=64||os.Getenv(\"LLAMA_ARG_HOST\")!=\"\"||os.Getenv(\"HF_TOKEN\")!=\"\"{os.Exit(3)}\n raw,e:=os.ReadFile(*model);if e!=nil||!strings.HasPrefix(string(raw),\"GGUF\"){os.Exit(4)}\n if strings.Contains(string(raw),\"exit\"){os.Exit(5)}\n http.HandleFunc(\"/v1/models\",func(w http.ResponseWriter,r *http.Request){if r.Header.Get(\"Authorization\")!=\"Bearer \"+key{w.WriteHeader(401);return};json.NewEncoder(w).Encode(map[string]any{\"data\":[]any{map[string]any{\"id\":*alias}}})})\n http.HandleFunc(\"/v1/chat/completions\",func(w http.ResponseWriter,r *http.Request){if r.Header.Get(\"Authorization\")!=\"Bearer \"+key{w.WriteHeader(401);return};json.NewEncoder(w).Encode(map[string]any{\"model\":*alias,\"choices\":[]any{map[string]any{\"finish_reason\":\"stop\",\"message\":map[string]string{\"role\":\"assistant\",\"content\":\"fixture GGUF response\"}}}})})\n if e=http.ListenAndServe(*host+\":\"+strconv.Itoa(*port),nil);e!=nil{os.Exit(6)}\n}"),0600);e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 build:=exec.CommandContext(ctx,"go","build","-o",exe,source)
 if raw,e:=build.CombinedOutput();e!=nil{t.Fatalf("fixture compile: %v %s",e,raw)}
 t.Setenv("LLAMA_ARG_HOST","0.0.0.0");t.Setenv("HF_TOKEN","test-secret")
 model:=filepath.Join(dir,"model with spaces.gguf")
 if e:=os.WriteFile(model,[]byte("not GGUF"),0600);e!=nil{t.Fatal(e)}
 if _,e:=StartManagedLlama(ctx,exe,model,0,2*time.Second);e==nil{t.Fatal("accepted invalid magic")}
 if e:=os.WriteFile(model,fixtureGGUF("exit"),0600);e!=nil{t.Fatal(e)}
 if _,e:=StartManagedLlama(ctx,exe,model,0,2*time.Second);e==nil{t.Fatal("accepted exited process")}
 if e:=os.WriteFile(model,fixtureGGUF("fixture"),0600);e!=nil{t.Fatal(e)}
 m,e:=StartManagedLlama(ctx,exe,model,0,2*time.Second);if e!=nil{t.Fatal(e)}
 defer m.Close()
 if !managedAuthRequired(ctx,m.Client.transport){t.Fatal("unauthenticated inference permitted")}
 reply,e:=m.Client.Chat(ctx,"local-gguf",[]ChatMessage{{Role:"user",Content:"hello"}})
 if e!=nil||reply.Text!="fixture GGUF response"{t.Fatal(reply,e)}
 m.Close();m.Close()
 select{case <-m.done:default:t.Fatal("child not reaped")}
 if _,e=m.Client.Models(ctx);e==nil{t.Fatal("discovery after child exit succeeded")}
}
