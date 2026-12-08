package localplanner

import (
 "context"
 "encoding/json"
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
  {"exhausted-memory",10,0,true,"pressure"},
  {"unknown-zero-memory",10,0,false,"unknown"},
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


func TestRunningModelsReportsActualVRAMAndContext(t *testing.T) {
	ps := `{"models":[{"name":"qwen:local","size":9000000000,"size_vram":7000000000,"context_length":8192},{"name":"cpu:local","size":1000,"size_vram":0,"context_length":4096},{"name":"remote:local","size_vram":1,"remote_host":"https://example.invalid"},{"name":"duplicate:local","size_vram":1},{"name":"duplicate:local","size_vram":2},{"name":"bad name","size_vram":1}]}`
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/ps" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, ps)
	}, 2*time.Second)
	models, err := c.RunningModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 || models[0].Name != "cpu:local" || models[1].Name != "qwen:local" {
		t.Fatalf("unexpected runtime models: %+v", models)
	}
	if !models[1].VRAMKnown || models[1].VRAMBytes != 7000000000 || !models[1].ContextKnown || models[1].ContextLength != 8192 {
		t.Fatalf("lost Ollama runtime metrics: %+v", models[1])
	}
	if !models[0].VRAMKnown || models[0].VRAMBytes != 0 {
		t.Fatalf("zero VRAM must be distinguishable from missing telemetry: %+v", models[0])
	}
}

func TestDiagnosticsKeepsInventoryWhenRuntimeTelemetryIsUnavailable(t *testing.T) {
	c := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			fmt.Fprint(w, `{"models":[{"name":"qwen:local","size":1024}]}`)
		case "/api/ps":
			http.Error(w, "unsupported endpoint", http.StatusNotFound)
		default:
			http.Error(w, "not found", http.StatusNotFound)
		}
	}, 2*time.Second)
	result, err := c.Diagnostics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Models) != 1 || result.Models[0].Name != "qwen:local" {
		t.Fatalf("model inventory was lost: %+v", result.Models)
	}
	if result.RuntimeModelsKnown || result.RuntimeModels == nil || len(result.RuntimeModels) != 0 || result.RuntimeNote == "" {
		t.Fatalf("unsupported runtime telemetry was misreported: %+v", result)
	}
	if result.System.GPUStatus == "" || result.System.GPUs == nil {
		t.Fatalf("GPU availability must be explicit: %+v", result.System)
	}
}

func TestBenchmarkMetricsAndBoundedRequest(t *testing.T){
 tags:=`{"models":[{"name":"qwen:local"}]}`
 c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path=="/api/tags"{fmt.Fprint(w,tags);return}
  if r.URL.Path!="/api/generate"{http.Error(w,"not found",404);return}
  var body struct{
   Model string `json:"model"`
   Prompt string `json:"prompt"`
   Stream bool `json:"stream"`
   KeepAlive string `json:"keep_alive"`
   Options map[string]any `json:"options"`
  }
  if e:=json.NewDecoder(r.Body).Decode(&body);e!=nil{t.Error(e)}
  if body.Model!="qwen:local"||body.Stream||body.KeepAlive!="5m"||body.Prompt==""{t.Fatalf("unexpected benchmark request: %+v",body)}
  if body.Options["num_predict"]!=float64(96)||body.Options["num_ctx"]!=nil||body.Options["temperature"]!=float64(0){t.Fatalf("unbounded benchmark options: %+v",body.Options)}
  json.NewEncoder(w).Encode(map[string]any{
   "done":true,"total_duration":1500000000,"load_duration":500000000,
   "prompt_eval_count":15,"prompt_eval_duration":200000000,
   "eval_count":96,"eval_duration":800000000,
  })
 },3*time.Second)
 result,e:=c.Benchmark(context.Background(),"qwen:local");if e!=nil{t.Fatal(e)}
 if result.Model!="qwen:local"||result.OutputTokens!=96||result.PromptTokens!=15||result.TokensPerSecond!=120{t.Fatalf("unexpected metrics: %+v",result)}
 if result.TotalDurationMs!=1500||result.LoadDurationMs!=500||result.GenerationDurationMs!=800{t.Fatalf("unexpected durations: %+v",result)}
}
func TestBenchmarkRejectsIncompleteSamples(t *testing.T){
 cases:=[]struct{name string;reply map[string]any}{
  {"not-done",map[string]any{"done":false}},
  {"too-few-tokens",map[string]any{"done":true,"total_duration":1000000000,"load_duration":0,"prompt_eval_count":1,"prompt_eval_duration":1,"eval_count":7,"eval_duration":1000000}},
  {"zero-generation-time",map[string]any{"done":true,"total_duration":1000000000,"load_duration":0,"prompt_eval_count":1,"prompt_eval_duration":1,"eval_count":32,"eval_duration":0}},
  {"missing-total",map[string]any{"done":true,"load_duration":0,"prompt_eval_count":1,"prompt_eval_duration":1,"eval_count":32,"eval_duration":1000000}},
  {"negative-metric",map[string]any{"done":true,"total_duration":1000000000,"load_duration":-1,"prompt_eval_count":1,"prompt_eval_duration":1,"eval_count":32,"eval_duration":1000000}},
 }
 for _,tt:=range cases{t.Run(tt.name,func(t *testing.T){
  c:=localClient(t,func(w http.ResponseWriter,r *http.Request){
   if r.URL.Path=="/api/tags"{fmt.Fprint(w,`{"models":[{"name":"qwen:local"}]}`);return}
   _=json.NewEncoder(w).Encode(tt.reply)
  },2*time.Second)
  if _,e:=c.Benchmark(context.Background(),"qwen:local");e==nil{t.Fatal("expected invalid benchmark response")}
 })}
}

func TestInventoryMalformedSizesAndAmbiguousRuntime(t *testing.T){
 tags:=`{"models":[{"name":"overflow:local","size":18446744073709551616},{"name":"negative:local","size":-1},{"name":"fraction:local","size":1.5},{"name":"string:local","size":"42"},{"name":"valid:local","size":42}]}`
 ps:=`{"models":[{"name":"ambiguous:local","size_vram":42},{"name":"ambiguous:local","remote_host":"https://example.invalid"},{"name":"remote:local","remote_model":"other"},{"name":"valid:local","size_vram":0}]}`
 c:=localClient(t,func(w http.ResponseWriter,r *http.Request){switch r.URL.Path{case "/api/tags":fmt.Fprint(w,tags);case "/api/ps":fmt.Fprint(w,ps);default:w.WriteHeader(404)}},2*time.Second)
 models,e:=c.inventory(context.Background(),SystemInfo{MemoryKnown:true,MemoryAvailableBytes:100})
 if e!=nil||len(models)!=5{t.Fatal(models,e)}
 for _,m:=range models{if m.Name=="valid:local"{if m.SizeBytes!=42||m.Fit!="headroom"{t.Fatal(m)}}else if m.SizeBytes!=0||m.Fit!="unknown"{t.Fatal("malformed size reported as known",m)}}
 running,e:=c.RunningModels(context.Background())
 if e!=nil||len(running)!=1||running[0].Name!="valid:local"||!running[0].VRAMKnown||running[0].VRAMBytes!=0{t.Fatal(running,e)}
}
