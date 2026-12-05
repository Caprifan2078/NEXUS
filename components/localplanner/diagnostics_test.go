package localplanner

import (
 "context"
 "fmt"
 "net/http"
 "reflect"
 "testing"
 "time"
)
func TestAssessModel(t *testing.T){
 tests:=[]struct{name string;size,available uint64;known bool;want string}{
  {"headroom",50,100,true,"headroom"},
  {"tight",60,100,true,"tight"},
  {"boundary",75,100,true,"tight"},
  {"pressure",76,100,true,"pressure"},
  {"unknown",10,100,false,"unknown"},
  {"missing-size",0,100,true,"unknown"},
  {"missing-memory",10,0,true,"unknown"},
  {"small-boundary",3,3,true,"pressure"},
 }
 for _,tt:=range tests{t.Run(tt.name,func(t *testing.T){if got:=assessModel(tt.size,tt.available,tt.known);got!=tt.want{t.Fatalf("got %s want %s",got,tt.want)}})}
}
func TestInventoryFiltersAndReportsSize(t *testing.T){
 tags:=`{"models":[{"name":"qwen:local","size":4294967296,"details":{"parameter_size":"7B","quantization_level":"Q4_K_M"}},{"name":"tiny:local","size":1024},{"name":"remote:local","size":10,"remote_host":"https://example.invalid"},{"name":"duplicate:local","size":10},{"name":"duplicate:local","size":11},{"name":"invalid name","size":10},{"name":"cloud:latest","size":10}]}`
 c:=localClient(t,func(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/api/tags"{http.Error(w,"not found",404);return};fmt.Fprint(w,tags)},2*time.Second)
 models,e:=c.Inventory(context.Background());if e!=nil{t.Fatal(e)}
 names:=[]string{};for _,m:=range models{names=append(names,m.Name)}
 if !reflect.DeepEqual(names,[]string{"qwen:local","tiny:local"}){t.Fatalf("unexpected inventory: %+v",models)}
 if models[0].SizeBytes!=4294967296||models[0].ParameterSize!="7B"||models[0].Quantization!="Q4_K_M"{t.Fatalf("lost model metadata: %+v",models[0])}
 if models[1].SizeBytes!=1024{t.Fatalf("size: %+v",models[1])}
}
func TestSystemDiagnosticsShape(t *testing.T){
 s:=System()
 if s.OS==""||s.Arch==""||s.CPUThreads<1{t.Fatalf("invalid system information: %+v",s)}
 if s.MemoryKnown&&(s.MemoryTotalBytes==0||s.MemoryAvailableBytes>s.MemoryTotalBytes){t.Fatalf("invalid memory information: %+v",s)}
}
