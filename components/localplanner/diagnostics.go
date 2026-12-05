package localplanner

import (
 "context"
 "encoding/json"
 "errors"
 "sort"
 "strconv"
)
type Diagnostics struct{
 System SystemInfo `json:"system"`
 Models []ModelInfo `json:"models"`
 Preferred string `json:"preferred,omitempty"`
 Note string `json:"note"`
}
func(c *Client)Inventory(ctx context.Context)([]ModelInfo,error){
 r,e:=c.request(ctx,"GET","/api/tags",nil);if e!=nil{return nil,e}
 entries,ok:=r["models"].([]any);if !ok{return nil,errors.New("invalid installed model list")}
 count:=map[string]int{};allowed:=map[string]bool{};records:=map[string]map[string]any{}
 for _,v:=range entries{
  m,ok:=v.(map[string]any);if !ok{continue}
  name,ok:=m["name"].(string);if !ok||!validName(name){continue}
  count[name]++;allowed[name]=!remote(m["remote_host"])&&!remote(m["remote_model"]);records[name]=m
 }
 system:=System();models:=[]ModelInfo{}
 for name,n:=range count{
  if n!=1||!allowed[name]{continue}
  raw:=records[name];var size uint64
  if number,ok:=raw["size"].(json.Number);ok{size,_=strconv.ParseUint(number.String(),10,64)}
  details,_:=raw["details"].(map[string]any)
  parameter,_:=details["parameter_size"].(string);quantization,_:=details["quantization_level"].(string)
  models=append(models,ModelInfo{Name:name,SizeBytes:size,ParameterSize:parameter,Quantization:quantization,Fit:assessModel(size,system.MemoryAvailableBytes,system.MemoryKnown)})
 }
 sort.Slice(models,func(i,j int)bool{return models[i].Name<models[j].Name})
 return models,nil
}
func(c *Client)Diagnostics(ctx context.Context)(Diagnostics,error){
 models,e:=c.Inventory(ctx);if e!=nil{return Diagnostics{},e}
 return Diagnostics{System:System(),Models:models,Note:"Оценка по размеру файла модели и доступной системной RAM. Не измеряет VRAM, контекст, фактическое потребление или скорость; проверяйте запуском."},nil
}
