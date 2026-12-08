package localplanner

import (
 "encoding/json"
 "io"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)
func TestResponseVisibilityTCP(t *testing.T){
 for _,legacy:=range []bool{true,false}{
  name:="fixed";if legacy{name="legacy"}
  t.Run(name,func(t *testing.T){
   ch:=make(chan struct{},1)
   computeStarted:=make(chan struct{});allowCompute:=make(chan struct{});bodySent:=make(chan struct{});allowReturn:=make(chan struct{})
   s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    var slot workspaceSlot;defer slot.release()
    if !slot.acquire(ch){sendWorkspaceJSON(w,429,map[string]string{"error":"busy"},&slot);return}
    if r.URL.Path=="/first"{close(computeStarted);<-allowCompute}
    w.Header().Set("Content-Length","12")
    if legacy{w.WriteHeader(200);_ = json.NewEncoder(w).Encode(map[string]bool{"ok":true})}else{sendWorkspaceJSON(w,200,map[string]bool{"ok":true},&slot)}
    if r.URL.Path=="/first"{w.(http.Flusher).Flush();close(bodySent);<-allowReturn}
   }))
   defer s.Close();defer close(allowReturn)
   client:=&http.Client{Timeout:2*time.Second,Transport:&http.Transport{DisableKeepAlives:true}}
   request:=func(path string)(int,error){r,e:=client.Get(s.URL+path);if e!=nil{return 0,e};defer r.Body.Close();_,e=io.ReadAll(r.Body);return r.StatusCode,e}
   first:=make(chan int,1);go func(){code,_:=request("/first");first<-code}()
   <-computeStarted
   code,e:=request("/other");close(allowCompute);if e!=nil||code!=429{t.Fatal("overlap accepted",code,e)}
   <-bodySent
   if code=<-first;code!=200{t.Fatal("first response",code)}
   want:=200;if legacy{want=429};code,e=request("/other");if e!=nil||code!=want{t.Fatal(code,e,want)}
  })
 }
}
