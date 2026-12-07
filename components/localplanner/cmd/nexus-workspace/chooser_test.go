package main

import (
 "errors"
 "reflect"
 "testing"
)
type scriptedDialogs struct{
 modes []engineChoice
 files []string
 asked []bool
 fail bool
}
func(d *scriptedDialogs)engine()(engineChoice,error){
 if len(d.modes)==0{return chooseCancel,errors.New("no choice")}
 m:=d.modes[0];d.modes=d.modes[1:];return m,nil
}
func(d *scriptedDialogs)file(exe bool)(string,error){
 d.asked=append(d.asked,exe)
 if d.fail{return "",errors.New("dialog failed")}
 if len(d.files)==0{return "",errors.New("no file")}
 s:=d.files[0];d.files=d.files[1:];return s,nil
}
func TestStartupSelection(t *testing.T){
 for _,tc:=range []struct{name string; modes []engineChoice;files []string;want startupSelection;asked []bool}{
  {"ollama",[]engineChoice{chooseOllama},nil,startupSelection{},nil},
  {"cancel",[]engineChoice{chooseCancel},nil,startupSelection{cancelled:true},nil},
  {"gguf",[]engineChoice{chooseGGUF},[]string{"engine","model"},startupSelection{executable:"engine",gguf:"model"},[]bool{true,false}},
  {"cancel executable",[]engineChoice{chooseGGUF,chooseOllama},[]string{""},startupSelection{},[]bool{true}},
  {"cancel model",[]engineChoice{chooseGGUF,chooseCancel},[]string{"engine",""},startupSelection{cancelled:true},[]bool{true,false}},
  {"retry",[]engineChoice{chooseGGUF,chooseGGUF},[]string{"old","","new","model"},startupSelection{executable:"new",gguf:"model"},[]bool{true,false,true,false}},
 }{
  t.Run(tc.name,func(t *testing.T){
   d:=&scriptedDialogs{modes:tc.modes,files:tc.files}
   result,e:=selectStartup(d);if e!=nil||result!=tc.want||!reflect.DeepEqual(d.asked,tc.asked){t.Fatal(result,e,d.asked)}
  })
 }
 d:=&scriptedDialogs{modes:[]engineChoice{chooseGGUF},fail:true}
 if _,e:=selectStartup(d);e==nil{t.Fatal("dialog failure ignored")}
}
