package main

import (
 "os"
 "path/filepath"
 "sync"
 "testing"
)

func TestMaterializeReuseAndVersions(t *testing.T){
 root:=filepath.Join(t.TempDir(),"Локальный NEXUS")
 a,err:=materialize(root,[]byte("first"));if err!=nil{t.Fatal(err)}
 b,err:=materialize(root,[]byte("first"));if err!=nil||a!=b{t.Fatal(b,err)}
 c,err:=materialize(root,[]byte("second"));if err!=nil||c==a{t.Fatal(c,err)}
 got,err:=os.ReadFile(a);if err!=nil||string(got)!="first"{t.Fatal(string(got),err)}
 if err=os.WriteFile(a,[]byte("other"),0600);err!=nil{t.Fatal(err)}
 if _,err=materialize(root,[]byte("first"));err==nil{t.Fatal("tampering accepted")}
 got,err=os.ReadFile(a);if err!=nil||string(got)!="other"{t.Fatal("unexpected overwrite",err)}
}
func TestConcurrentMaterialize(t *testing.T){
 root:=t.TempDir();var wg sync.WaitGroup
 for i:=0;i<16;i++{wg.Add(1);go func(){defer wg.Done();if _,err:=materialize(root,[]byte("same content"));err!=nil{t.Error(err)}}()}
 wg.Wait()
}
func TestLimits(t *testing.T){
 for _,payload:=range [][]byte{nil,make([]byte,(4<<20)+1)}{if _,err:=materialize(t.TempDir(),payload);err==nil{t.Fatal("invalid size accepted")}}
}
