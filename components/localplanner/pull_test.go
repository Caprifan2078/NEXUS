package localplanner

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "sync/atomic"
 "testing"
 "time"
)

func TestPullCatalogAndVerification(t *testing.T){
 for _,mode:=range []string{"already","success","missing","error","redirect"}{
  t.Run(mode,func(t *testing.T){
   var pulls atomic.Int32
   c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
    switch r.URL.Path{
    case "/api/tags":
     if mode=="already"||mode=="success"&&pulls.Load()>0{fmt.Fprint(w,`{"models":[{"name":"qwen3:0.6b"}]}`)}else{fmt.Fprint(w,`{"models":[]}`)}
    case "/api/pull":
     pulls.Add(1);var body map[string]any
     if r.Method!="POST"||json.NewDecoder(r.Body).Decode(&body)!=nil||len(body)!=2||body["model"]!="qwen3:0.6b"||body["stream"]!=false{t.Error("unexpected pull request")}
     switch mode{case "error":fmt.Fprint(w,`{"status":"success","error":"disk full"}`);case "redirect":http.Redirect(w,r,"http://127.0.0.1:1/",302);default:fmt.Fprint(w,`{"status":"success"}`)}
    default:t.Error("unexpected endpoint");w.WriteHeader(404)
    }
   },time.Second)
   ctx:=context.Background()
   if e:=c.Pull(ctx,"custom:latest");e==nil{t.Fatal("accepted model outside catalog")}
   if pulls.Load()!=0{t.Fatal("unexpected pull")}
   e:=c.Pull(ctx,"qwen3:0.6b")
   if (e==nil)!=(mode=="already"||mode=="success"){t.Fatalf("result %v",e)}
   want:=int32(1);if mode=="already"{want=0};if pulls.Load()!=want{t.Fatal("unexpected download count")}
  })
 }
}
