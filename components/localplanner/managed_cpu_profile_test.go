package localplanner

import (
 "reflect"
 "testing"
)
func TestManagedCPUProfile(t *testing.T){
 for _,tt:=range []struct{profile managedCPUProfile;gpu int;valid bool;flags []string}{
  {managedCPUProfile{},0,true,nil},
  {managedCPUProfile{},99,true,nil},
  {managedCPUProfile{BatchThreads:4},0,true,[]string{"--threads-batch","4"}},
  {managedCPUProfile{MicroBatch:1024},0,true,[]string{"--ubatch-size","1024"}},
  {managedCPUProfile{4,256},0,true,[]string{"--threads-batch","4","--ubatch-size","256"}},
  {managedCPUProfile{16,512},0,true,[]string{"--threads-batch","16","--ubatch-size","512"}},
  {managedCPUProfile{-1,0},0,false,nil},
  {managedCPUProfile{17,0},0,false,nil},
  {managedCPUProfile{0,2048},0,false,nil},
  {managedCPUProfile{0,-1},0,false,nil},
  {managedCPUProfile{0,513},0,false,nil},
  {managedCPUProfile{4,0},1,false,nil},
  {managedCPUProfile{0,1024},1,false,nil},
 }{
  if tt.profile.valid(tt.gpu)!=tt.valid{t.Fatal(tt)}
  if !tt.valid{continue}
  want:=append(managedArgumentsWithContext("model path.gguf",1234,tt.gpu,8192),tt.flags...)
  got:=managedProfileArguments("model path.gguf",1234,tt.gpu,8192,tt.profile)
  if !reflect.DeepEqual(got,want){t.Fatal(got,want)}
 }
}
