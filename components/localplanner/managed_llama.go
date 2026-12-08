package localplanner

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "errors"
 "net"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "time"
)

const managedAlias="local-gguf"
type ManagedLlama struct{
 Client *LlamaClient
 cmd *exec.Cmd
 done chan struct{}
 closeOnce sync.Once
 releaseGroup func()
}

func managedPaths(executable,model string)(string,string,error){
 exe,e:=filepath.Abs(executable);if e!=nil||executable==""{return "","",errors.New("invalid llama-server path")}
 gguf,e:=filepath.Abs(model);if e!=nil||model==""{return "","",errors.New("invalid GGUF path")}
 base:=strings.ToLower(filepath.Base(exe));if base!="llama-server"&&base!="llama-server.exe"{return "","",errors.New("select a trusted llama-server executable")}
 for _,p:=range []string{exe,gguf}{info,e:=os.Stat(p);if e!=nil||!info.Mode().IsRegular(){return "","",errors.New("local regular files required")}}
 if !strings.EqualFold(filepath.Ext(gguf),".gguf"){return "","",errors.New("select a GGUF file")}
 if _,e:=readGGUFHeader(gguf);e!=nil{return "","",e}
 return exe,gguf,nil
}
// InspectManagedGGUF reads only the fixed header and reports a conservative
// file-size versus available physical memory heuristic, not runtime RAM usage.
type ManagedGGUFInfo struct{
 Executable,Model string
 SizeBytes int64
 Version uint32
 Tensors,Metadata uint64
 MemoryTotal,MemoryAvailable uint64
 MemoryKnown bool
 Fit string
}
func InspectManagedGGUF(executable,model string)(ManagedGGUFInfo,error){
 exe,gguf,e:=managedPaths(executable,model);if e!=nil{return ManagedGGUFInfo{},e}
 if strings.ContainsAny(exe,"\r\n\t\x00")||strings.ContainsAny(gguf,"\r\n\t\x00"){return ManagedGGUFInfo{},errors.New("unsupported path characters")}
 header,e:=readGGUFHeader(gguf);if e!=nil{return ManagedGGUFInfo{},e}
 total,available,known:=physicalMemory()
 return ManagedGGUFInfo{Executable:exe,Model:gguf,SizeBytes:header.size,Version:header.version,Tensors:header.tensors,Metadata:header.metadata,MemoryTotal:total,MemoryAvailable:available,MemoryKnown:known,Fit:assessModel(uint64(header.size),available,known)},nil
}
func managedEnvironment(env []string,key string)[]string{
 out:=make([]string,0,len(env)+1)
 for _,entry:=range env{
  name:=strings.ToUpper(strings.SplitN(entry,"=",2)[0])
  if strings.HasPrefix(name,"LLAMA_")||strings.HasPrefix(name,"GGML_")||strings.HasPrefix(name,"HF_")||strings.HasPrefix(name,"HUGGINGFACE_")||strings.HasSuffix(name,"_PROXY"){continue}
  out=append(out,entry)
 }
 return append(out,"LLAMA_API_KEY="+key)
}
func managedArguments(model string,port,gpu int)[]string{
 return managedArgumentsWithContext(model,port,gpu,managedContextTokens)
}
// Reject a server that accepts unauthenticated inference before sending private text.
func managedAuthRequired(ctx context.Context,c *Client)bool{
 req,e:=http.NewRequestWithContext(ctx,"POST",c.base+"/v1/chat/completions",strings.NewReader("{}"));if e!=nil{return false}
 req.Header.Set("Content-Type","application/json")
 r,e:=c.http.Do(req);if e!=nil{return false};defer r.Body.Close()
 return r.StatusCode==http.StatusUnauthorized||r.StatusCode==http.StatusForbidden
}
func StartManagedLlama(parent context.Context,executable,model string,gpu int,requestTimeout time.Duration)(*ManagedLlama,error){
 return startManagedLlamaWithContext(parent,executable,model,gpu,requestTimeout,managedContextTokens)
}
func startManagedLlamaWithContext(parent context.Context,executable,model string,gpu int,requestTimeout time.Duration,contextTokens int)(*ManagedLlama,error){
 return startManagedLlamaWithCPUProfile(parent,executable,model,gpu,requestTimeout,contextTokens,managedCPUProfile{})
}
func startManagedLlamaWithCPUProfile(parent context.Context,executable,model string,gpu int,requestTimeout time.Duration,contextTokens int,profile managedCPUProfile)(*ManagedLlama,error){
 if !profile.valid(gpu)||!validManagedContext(contextTokens)||gpu<0||gpu>999||parent.Err()!=nil{return nil,errors.New("invalid managed engine settings")}
 info,e:=InspectManagedGGUF(executable,model);if e!=nil{return nil,e}
 exe,gguf:=info.Executable,info.Model
 listener,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return nil,e}
 port:=listener.Addr().(*net.TCPAddr).Port
 if e=listener.Close();e!=nil{return nil,e}
 var secret [32]byte;if _,e=rand.Read(secret[:]);e!=nil{return nil,e}
 key:=hex.EncodeToString(secret[:])
 client,e:=NewLlamaClient(port,requestTimeout);if e!=nil{return nil,e}
 client.transport.apiKey=key
 client.managedSize=uint64(info.SizeBytes)
 client.managedContext=contextTokens
 cmd:=exec.Command(exe,managedProfileArguments(gguf,port,gpu,contextTokens,profile)...)
 cmd.Dir=filepath.Dir(exe);cmd.Env=managedEnvironment(os.Environ(),key)
 // Do not leak model paths or key into the workspace's URL output or logs.
 if e=cmd.Start();e!=nil{return nil,errors.New("could not launch llama-server")}
 release,e:=protectManagedProcess(cmd)
 if e!=nil{
  _=cmd.Process.Kill();_=cmd.Wait()
  return nil,errors.New("could not secure llama-server process lifetime")
 }
 m:=&ManagedLlama{Client:client,cmd:cmd,done:make(chan struct{}),releaseGroup:release}
 client.managedDone=m.done
 go func(){_ = cmd.Wait();close(m.done)}()
 ready:=false;defer func(){if !ready{m.Close()}}()
 ctx,cancel:=context.WithTimeout(parent,120*time.Second);defer cancel()
 if e=waitManagedReady(ctx,m.done,func(probe context.Context)bool{
  names,e:=client.Models(probe)
  return e==nil&&len(names)==1&&names[0]==managedAlias&&managedAuthRequired(probe,client.transport)
 });e!=nil{return nil,e}
 ready=true
 return m,nil
}
// Close stops only the child started by this object; it never kills by name/port.
func(m *ManagedLlama)Close(){
 if m==nil{return}
 m.closeOnce.Do(func(){
  if m.releaseGroup!=nil{m.releaseGroup()}
  select{case <-m.done:default:_=m.cmd.Process.Kill();<-m.done}
 })
}
