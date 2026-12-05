package main

import (
 "context"
 "bytes"
 "crypto/rand"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "os"
 "strings"
 "time"
 "unicode/utf8"
)

const tokenMarker = "@@NEXUS_LOCAL_TOKEN@@"

type localWeb struct {
 host, token, page string
 models func(context.Context)([]string,error)
 ask func(context.Context,string,string,bool)(string,error)
 semantic func(context.Context,string,string,[]string)([]semanticHit,error)
 slot chan struct{}
 pdfMain,pdfWorker,pdfLicense string
}

func newLocalWeb(host, page string, models func(context.Context)([]string,error), ask func(context.Context,string,string,bool)(string,error)) (*localWeb,error) {
 if len(page)>4<<20 || strings.Count(page,tokenMarker)!=1 {return nil,errors.New("use the generated NEXUS local AI HTML")}
 secret:=make([]byte,32)
 if _,err:=rand.Read(secret);err!=nil{return nil,err}
 token:=hex.EncodeToString(secret)
 return &localWeb{host:host,token:token,page:strings.Replace(page,tokenMarker,token,1),models:models,ask:ask,slot:make(chan struct{},1)},nil
}

func (w *localWeb) ServeHTTP(rw http.ResponseWriter,r *http.Request){
 rw.Header().Set("Cache-Control","no-store")
 rw.Header().Set("X-Content-Type-Options","nosniff")
 rw.Header().Set("X-Frame-Options","DENY")
 rw.Header().Set("Referrer-Policy","no-referrer")
 if r.Host!=w.host {http.Error(rw,"invalid host",http.StatusForbidden);return}
 if r.URL.Path=="/"&&r.Method=="GET" {
  rw.Header().Set("Content-Type","text/html; charset=utf-8")
  io.WriteString(rw,w.page)
  return
 }
 if r.Method=="GET" {
  var asset string
  switch r.URL.Path {
  case "/pdf.mjs":asset=w.pdfMain
  case "/pdf.worker.mjs":asset=w.pdfWorker
  case "/LICENSE.txt":asset=w.pdfLicense
  }
  if asset!="" {
   mime:="text/javascript; charset=utf-8"
   if r.URL.Path=="/LICENSE.txt"{mime="text/plain; charset=utf-8"}
   rw.Header().Set("Content-Type",mime)
   rw.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'self'; connect-src 'none'; worker-src 'none'; object-src 'none'")
   io.WriteString(rw,asset)
   return
  }
 }
 if r.URL.Path!="/api/models"&&r.URL.Path!="/api/ask"&&r.URL.Path!="/api/route"&&r.URL.Path!="/api/semantic" {http.NotFound(rw,r);return}
 if r.Method!="POST" {http.Error(rw,"POST required",http.StatusMethodNotAllowed);return}
 if r.Header.Get("Origin")!="http://"+w.host||subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Nexus-Token")),[]byte(w.token))!=1 {
  http.Error(rw,"forbidden",http.StatusForbidden);return
 }
 if r.Header.Get("Content-Type")!="application/json" {http.Error(rw,"JSON required",http.StatusUnsupportedMediaType);return}
 if r.URL.Path=="/api/semantic"{w.serveSemantic(rw,r);return}
 r.Body=http.MaxBytesReader(rw,r.Body,20<<10)
 defer r.Body.Close()
 var q struct{Model string `json:"model"`; Question string `json:"question"`}
 raw,err:=io.ReadAll(r.Body)
 if err!=nil||!utf8.Valid(raw){http.Error(rw,"invalid UTF-8 request",http.StatusBadRequest);return}
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
 if err:=dec.Decode(&q);err!=nil {http.Error(rw,"invalid request",http.StatusBadRequest);return}
 var extra any
 if dec.Decode(&extra)!=io.EOF {http.Error(rw,"invalid request",http.StatusBadRequest);return}
 route:=r.URL.Path=="/api/route"
 if r.URL.Path=="/api/models" {
  if q.Model!=""||q.Question!="" {http.Error(rw,"unexpected request fields",http.StatusBadRequest);return}
 }else{
  limit:=4000;if route{limit=300}
  if !validModel(q.Model)||!utf8.ValidString(q.Question)||strings.TrimSpace(q.Question)==""||strings.ContainsRune(q.Question,0)||utf8.RuneCountInString(q.Question)>limit {
   http.Error(rw,"invalid model or question",http.StatusBadRequest);return
  }
 }
 select{case w.slot<-struct{}{}:defer func(){<-w.slot}();default:http.Error(rw,"local model busy",http.StatusTooManyRequests);return}
 ctx,cancel:=context.WithTimeout(r.Context(),100*time.Second);defer cancel()
 models,err:=w.models(ctx)
 if err!=nil {http.Error(rw,"local Ollama unavailable",http.StatusBadGateway);return}
 rw.Header().Set("Content-Type","application/json; charset=utf-8")
 if r.URL.Path=="/api/models"{
  if models==nil{models=[]string{}}
  json.NewEncoder(rw).Encode(map[string]any{"models":models});return
 }
 allowed:=false;for _,model:=range models{if model==q.Model{allowed=true;break}}
 if !allowed{http.Error(rw,"model not installed",http.StatusBadRequest);return}
 answer,err:=w.ask(ctx,q.Model,q.Question,route)
 if err!=nil{http.Error(rw,"local model request failed",http.StatusBadGateway);return}
 if route{answer=validateRoute(answer)}
 json.NewEncoder(rw).Encode(map[string]string{"answer":answer})
}

func serveLocalWorkspace(ctx context.Context,path string,o *Ollama)error{
 f,err:=os.Open(path);if err!=nil{return err};defer f.Close()
 info,err:=f.Stat();if err!=nil{return err}
 if !info.Mode().IsRegular()||info.Size()>4<<20{return errors.New("invalid local AI HTML file")}
 data,err:=io.ReadAll(io.LimitReader(f,(4<<20)+1));if err!=nil{return err}
 return serveLocalWorkspacePage(ctx,string(data),o,false)
}

func serveLocalWorkspacePage(ctx context.Context,page string,o *Ollama,open bool)error{
 listener,err:=net.Listen("tcp4","127.0.0.1:0");if err!=nil{return err};defer listener.Close()
 host:=listener.Addr().String()
 w,err:=newLocalWeb(host,page,o.Models,func(c context.Context,model,question string,route bool)(string,error){
  if route{return classifyLocalTask(c,question,func(c context.Context,system,task string)(string,error){return o.Chat(c,model,[]Msg{{Role:"system",Content:system},{Role:"user",Content:task}})})}
  return o.Chat(c,model,[]Msg{{Role:"system",Content:systemPrompt},{Role:"user",Content:question}})
 });if err!=nil{return err}
 w.semantic=o.SemanticRank
 w.pdfMain,w.pdfWorker,w.pdfLicense=embeddedPdfMain,embeddedPdfWorker,embeddedPdfLicense
 server:=&http.Server{Handler:w,ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:110*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16<<10,BaseContext:func(net.Listener)context.Context{return ctx}}
 done:=make(chan struct{})
 go func(){select{case <-ctx.Done():shutdown,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();if server.Shutdown(shutdown)!=nil{server.Close()};case <-done:}}()
 defer close(done)
 address:="http://"+host+"/"
 fmt.Println("Open NEXUS in your browser: "+address)
 if open{if err:=openLocalBrowser(address);err!=nil{fmt.Fprintln(os.Stderr,"Could not open browser automatically; use the address above.")}}
 err=server.Serve(listener)
 if errors.Is(err,http.ErrServerClosed){return nil}
 return err
}
