package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "math"
 "regexp"
 "strings"
 "unicode/utf8"
)

const embeddingModel="bge-m3:latest"
const embeddingDimensions=1024
var embeddingDigest=regexp.MustCompile("^[a-fA-F0-9]{64}$")
type EmbeddingResult struct {
 Digest string `json:"digest"`
 Vectors [][]float64 `json:"vectors"`
}
func validEmbeddingInputs(inputs []string)bool{
 if len(inputs)<1||len(inputs)>4{return false}
 total:=0
 for _,s:=range inputs{
  if !utf8.ValidString(s)||jsTrim(s)==""||len(s)>4800||strings.ContainsRune(s,0)||strings.ContainsRune(s,utf8.RuneError){return false}
  total+=len(s)
 }
 return total<=16000
}
func parseEmbeddingRequest(v any)([]string,error){
 m,ok:=object(v,"inputs");if !ok{return nil,errors.New("invalid embedding request")}
 raw,ok:=m["inputs"].([]any);if !ok||len(raw)>4{return nil,errors.New("invalid inputs")}
 inputs:=make([]string,0,len(raw))
 for _,v:=range raw{s,ok:=v.(string);if !ok{return nil,errors.New("invalid input")};inputs=append(inputs,s)}
 if !validEmbeddingInputs(inputs){return nil,errors.New("invalid inputs")}
 return inputs,nil
}
func(c *Client)embeddingIdentity(ctx context.Context)(string,error){
 r,e:=c.request(ctx,"GET","/api/tags",nil);if e!=nil{return "",e}
 items,ok:=r["models"].([]any);if !ok{return "",errors.New("invalid model inventory")}
 digest:="";count:=0
 for _,v:=range items{
  m,ok:=v.(map[string]any);if !ok||m["name"]!=embeddingModel{continue}
  count++
  d,ok:=m["digest"].(string);if ok&&embeddingDigest.MatchString(d)&&!remote(m["remote_host"])&&!remote(m["remote_model"]){digest=strings.ToLower(d)}
 }
 if count!=1||digest==""{return "",errors.New("local BGE-M3 model identity unavailable")}
 return digest,nil
}
func(c *Client)Embed(ctx context.Context,inputs []string)(EmbeddingResult,error){
 if !validEmbeddingInputs(inputs){return EmbeddingResult{},errors.New("invalid inputs")}
 before,e:=c.embeddingIdentity(ctx);if e!=nil{return EmbeddingResult{},e}
 r,e:=c.request(ctx,"POST","/api/embed",map[string]any{"model":embeddingModel,"input":inputs,"truncate":false});if e!=nil{return EmbeddingResult{},e}
 if r["model"]!=embeddingModel&&r["model"]!="bge-m3"{return EmbeddingResult{},errors.New("unexpected embedding model")}
 rows,ok:=r["embeddings"].([]any);if !ok||len(rows)!=len(inputs){return EmbeddingResult{},errors.New("invalid embedding count")}
 vectors:=make([][]float64,0,len(rows))
 for _,row:=range rows{
  arr,ok:=row.([]any);if !ok||len(arr)!=embeddingDimensions{return EmbeddingResult{},errors.New("invalid vector dimensions")}
  v:=make([]float64,len(arr));norm:=0.0
  for i,n:=range arr{
   number,ok:=n.(json.Number);if !ok{return EmbeddingResult{},errors.New("invalid vector element")}
   f,e:=number.Float64();if e!=nil||math.IsNaN(f)||math.IsInf(f,0)||math.Abs(f)>1.0001{return EmbeddingResult{},errors.New("invalid vector element")}
   v[i]=f;norm+=f*f
  }
  if norm<1e-12||math.IsInf(norm,0){return EmbeddingResult{},errors.New("invalid vector norm")}
  vectors=append(vectors,v)
 }
 after,e:=c.embeddingIdentity(ctx);if e!=nil||after!=before{return EmbeddingResult{},errors.New("embedding model changed")}
 return EmbeddingResult{Digest:before,Vectors:vectors},nil
}
