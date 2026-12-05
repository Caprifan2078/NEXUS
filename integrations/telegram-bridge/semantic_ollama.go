package main

import (
 "context"
 "errors"
 "net/http"
)

// Do not silently truncate source passages or return raw vectors to the browser.
func (o *Ollama) SemanticRank(ctx context.Context, model, question string, candidates []string) ([]semanticHit,error) {
 if !validModel(model){return nil,errors.New("invalid embedding model")}
 input,err:=semanticInput(question,candidates);if err!=nil{return nil,err}
 var response struct{Embeddings [][]float64 `json:"embeddings"`}
 if err=o.do(ctx,http.MethodPost,"/api/embed",map[string]any{"model":model,"input":input,"truncate":false},&response);err!=nil{return nil,err}
 if err=ctx.Err();err!=nil{return nil,err}
 return semanticRank(response.Embeddings,len(candidates))
}
