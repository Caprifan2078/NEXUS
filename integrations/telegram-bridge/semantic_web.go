package main

import (
 "bytes"
 "context"
 "encoding/json"
 "io"
 "net/http"
 "time"
 "unicode/utf8"
)

// Called only after the common exact Host/Origin/token/method/content-type checks.
func (w *localWeb) serveSemantic(rw http.ResponseWriter,r *http.Request){
 if w.semantic==nil{http.NotFound(rw,r);return}
 r.Body=http.MaxBytesReader(rw,r.Body,64<<10)
 defer r.Body.Close()
 raw,err:=io.ReadAll(r.Body)
 if err!=nil||!utf8.Valid(raw){http.Error(rw,"invalid semantic request",400);return}
 var q struct{Model string `json:"model"`; Question string `json:"question"`; Candidates []string `json:"candidates"`}
 dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
 if dec.Decode(&q)!=nil||!validModel(q.Model){http.Error(rw,"invalid semantic request",400);return}
 var extra any
 if dec.Decode(&extra)!=io.EOF{http.Error(rw,"invalid semantic request",400);return}
 if _,err:=semanticInput(q.Question,q.Candidates);err!=nil{http.Error(rw,"invalid semantic text",400);return}
 select{case w.slot<-struct{}{}:defer func(){<-w.slot}();default:http.Error(rw,"local model busy",429);return}
 ctx,cancel:=context.WithTimeout(r.Context(),100*time.Second);defer cancel()
 models,err:=w.models(ctx)
 if err!=nil{http.Error(rw,"local Ollama unavailable",502);return}
 allowed:=false;for _,model:=range models{if model==q.Model{allowed=true;break}}
 if !allowed{http.Error(rw,"model not installed",400);return}
 hits,err:=w.semantic(ctx,q.Model,q.Question,q.Candidates)
 if err!=nil{http.Error(rw,"embedding request failed",502);return}
 rw.Header().Set("Content-Type","application/json; charset=utf-8")
 json.NewEncoder(rw).Encode(map[string]any{"hits":hits})
}
