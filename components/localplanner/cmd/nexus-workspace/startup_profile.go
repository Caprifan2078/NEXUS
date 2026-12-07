package main

import (
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"
 "unicode/utf8"
)

const profileSchema="nexus-gguf-profile-v1"
const maxProfileBytes=64<<10

func startupProfilePath()(string,error){
 dir,e:=os.UserConfigDir();if e!=nil{return "",e}
 return filepath.Join(dir,"NEXUS-AI-Workspace","gguf-profile.json"),nil
}
func profilePaths(s startupSelection)bool{
 for _,path:=range []string{s.executable,s.gguf}{
  if !filepath.IsAbs(path)||len(path)>32767||!utf8.ValidString(path)||strings.ContainsAny(path,"\x00\r\n\t\uFFFD"){return false}
 }
 exe:=strings.ToLower(filepath.Base(s.executable))
 return (exe=="llama-server"||exe=="llama-server.exe")&&strings.EqualFold(filepath.Ext(s.gguf),".gguf")
}
func readStartupProfile(path string)(startupSelection,error){
 f,e:=os.Open(path);if e!=nil{return startupSelection{},e};defer f.Close()
 info,e:=f.Stat();if e!=nil||!info.Mode().IsRegular()||info.Size()>maxProfileBytes{return startupSelection{},errors.New("invalid profile file")}
 raw,e:=io.ReadAll(io.LimitReader(f,maxProfileBytes+1));if e!=nil||len(raw)>maxProfileBytes||!utf8.Valid(raw){return startupSelection{},errors.New("invalid profile encoding or size")}
 d:=json.NewDecoder(strings.NewReader(string(raw)))
 tok,e:=d.Token();if e!=nil||tok!=json.Delim('{'){return startupSelection{},errors.New("invalid profile object")}
 values:=map[string]string{}
 for d.More(){
  k,e:=d.Token();if e!=nil{return startupSelection{},e}
  key,ok:=k.(string);if !ok||(key!="schema"&&key!="executable"&&key!="gguf"){return startupSelection{},errors.New("unknown profile field")}
  if _,ok=values[key];ok{return startupSelection{},errors.New("duplicate profile field")}
  v,e:=d.Token();if e!=nil{return startupSelection{},e};value,ok:=v.(string);if !ok{return startupSelection{},errors.New("invalid profile value")}
  values[key]=value
 }
 tok,e=d.Token();if e!=nil||tok!=json.Delim('}'){return startupSelection{},errors.New("invalid profile end")}
 if _,e=d.Token();e!=io.EOF{return startupSelection{},errors.New("trailing profile data")}
 selection:=startupSelection{executable:values["executable"],gguf:values["gguf"]}
 if len(values)!=3||values["schema"]!=profileSchema||!profilePaths(selection){return startupSelection{},errors.New("invalid profile paths or schema")}
 return selection,nil
}
func writeStartupProfile(path string,s startupSelection)error{
 if !profilePaths(s){return errors.New("invalid profile paths")}
 raw,e:=json.Marshal(map[string]string{"schema":profileSchema,"executable":s.executable,"gguf":s.gguf})
 if e!=nil||len(raw)>maxProfileBytes{return errors.New("profile exceeds size limit")}
 dir:=filepath.Dir(path);if e=os.MkdirAll(dir,0700);e!=nil{return e}
 f,e:=os.CreateTemp(dir,".gguf-profile-*");if e!=nil{return e}
 defer os.Remove(f.Name());defer f.Close()
 if _,e=f.Write(raw);e!=nil{return e}
 if e=f.Sync();e!=nil{return e}
 if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),path)
}
