package main

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestSemanticOllama(t *testing.T){
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"||r.URL.Path!="/api/embed"{t.Error("wrong endpoint");w.WriteHeader(404);return}
  var body struct{Model string;Input []string;Truncate *bool}
  if json.NewDecoder(r.Body).Decode(&body)!=nil||body.Model!="embed:latest"||len(body.Input)!=3||body.Input[0]!="Как оплатить?"||body.Truncate==nil||*body.Truncate{t.Error("wrong embedding payload");w.WriteHeader(400);return}
  w.Header().Set("Content-Type","application/json")
  w.Write([]byte("{\"embeddings\":[[1,0],[0,1],[1,0]]}"))
 }));defer server.Close()
 o:=ollamaTest(server.URL,server.Client())
 hits,err:=o.SemanticRank(context.Background(),"embed:latest","Как оплатить?",[]string{"Погода","Счёт"})
 if err!=nil||len(hits)!=2||hits[0].Index!=1||hits[0].Score!=1{t.Fatal(hits,err)}
 if _,err=o.SemanticRank(context.Background(),"remote:cloud","q",[]string{"a"});err==nil{t.Fatal("cloud model accepted")}
}
