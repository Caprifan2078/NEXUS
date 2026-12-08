package localplanner

import (
 "reflect"
 "testing"
)
func TestManagedContextArguments(t *testing.T){
 expected:=[]string{"--model","model path.gguf","--alias","local-gguf","--host","127.0.0.1","--port","1234","--ctx-size","8192","--parallel","1","--n-gpu-layers","0","--no-webui"}
 if !reflect.DeepEqual(managedArgumentsWithContext("model path.gguf",1234,0,managedContextTokens),expected){t.Fatal("default arguments changed")}
 expected[9]="4096"
 if !reflect.DeepEqual(managedArgumentsWithContext("model path.gguf",1234,0,4096),expected){t.Fatal("experiment changed non-context arguments")}
 for _,n:=range []int{-1,0,2048,4095,4097,8191,8193,65536}{if validManagedContext(n){t.Fatal("unsupported context accepted",n)}}
 if !validManagedContext(4096)||!validManagedContext(8192){t.Fatal("supported contexts rejected")}
}
