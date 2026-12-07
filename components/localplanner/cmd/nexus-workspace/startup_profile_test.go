package main

import (
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestStartupProfile(t *testing.T){
 dir:=t.TempDir();path:=filepath.Join(dir,"nested","gguf-profile.json")
 first:=startupSelection{executable:filepath.Join(dir,"llama-server.exe"),gguf:filepath.Join(dir,"модель с пробелами.gguf"),remember:true}
 if e:=writeStartupProfile(path,first);e!=nil{t.Fatal(e)}
 want:=first;want.remember=false
 if got,e:=readStartupProfile(path);e!=nil||got!=want{t.Fatal(got,e)}
 second:=first;second.gguf=filepath.Join(dir,"другая.gguf")
 if e:=writeStartupProfile(path,second);e!=nil{t.Fatal(e)}
 want=second;want.remember=false
 if got,e:=readStartupProfile(path);e!=nil||got!=want{t.Fatal(got,e)}
 if e:=writeStartupProfile(path,startupSelection{executable:"relative",gguf:"x.gguf"});e==nil{t.Fatal("accepted relative paths")}
 if got,e:=readStartupProfile(path);e!=nil||got!=want{t.Fatal("failed write changed valid profile",got,e)}
 good,_:=os.ReadFile(path)
 for _,raw:=range []string{
  "{}",string(good)+"{}",strings.Replace(string(good),"{","{\"schema\":\"other\",",1),
  strings.Replace(string(good),"{","{\"extra\":\"x\",",1),
  strings.Repeat("x",maxProfileBytes+1),
 }{
  if e:=os.WriteFile(path,[]byte(raw),0600);e!=nil{t.Fatal(e)}
  if _,e:=readStartupProfile(path);e==nil{t.Fatal("accepted invalid profile")}
 }
 invalid,_:=json.Marshal(map[string]string{"schema":profileSchema,"executable":first.executable,"gguf":"relative.gguf"})
 if e:=os.WriteFile(path,invalid,0600);e!=nil{t.Fatal(e)}
 if _,e:=readStartupProfile(path);e==nil{t.Fatal("accepted relative GGUF")}
}
func TestRecentSelection(t *testing.T){
 d:=&scriptedDialogs{modes:[]engineChoice{chooseGGUF}}
 selected:=startupSelection{executable:"trusted",gguf:"local"}
 got,e:=selectStartupWithOptions(d,startupOptions{recent:func()(startupSelection,bool,error){return selected,true,nil}})
 if e!=nil||got!=selected||len(d.asked)!=0{t.Fatal(got,e,d.asked)}
 d=&scriptedDialogs{modes:[]engineChoice{chooseGGUF,chooseOllama}}
 got,e=selectStartupWithOptions(d,startupOptions{recent:func()(startupSelection,bool,error){return startupSelection{cancelled:true},false,nil}})
 if e!=nil||got!=(startupSelection{})||len(d.asked)!=0{t.Fatal(got,e,d.asked)}
 d=&scriptedDialogs{modes:[]engineChoice{chooseGGUF},files:[]string{"engine","model"}}
 got,e=selectStartupWithOptions(d,startupOptions{confirm:func(s startupSelection)(startupSelection,bool,error){s.remember=true;return s,true,nil}})
 if e!=nil||!got.remember||got.gguf!="model"{t.Fatal(got,e)}
}
