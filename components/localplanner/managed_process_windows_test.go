package localplanner

import (
 "bufio"
 "fmt"
 "os"
 "os/exec"
 "strconv"
 "strings"
 "syscall"
 "testing"
 "time"
)

// Run a real process tree, with a separate parent that owns the job handle.
// Force-kill that parent, then wait on the exact child process handle.
func TestManagedJobHelper(t *testing.T){
 switch os.Getenv("NEXUS_JOB_FIXTURE"){
 case "child":
  time.Sleep(2*time.Minute)
  os.Exit(0)
 case "parent":
  child:=exec.Command(os.Args[0],"-test.run=^TestManagedJobHelper$")
  child.Env=append(os.Environ(),"NEXUS_JOB_FIXTURE=child")
  if e:=child.Start();e!=nil{t.Fatal(e)}
  release,e:=protectManagedProcess(child)
  if e!=nil{_ = child.Process.Kill();_ = child.Wait();t.Fatal(e)}
  defer release()
  fmt.Printf("READY:%d\n",child.Process.Pid)
  _=child.Wait()
  os.Exit(0)
 }
}

func TestManagedJobKillsAfterParentTermination(t *testing.T){
 parent:=exec.Command(os.Args[0],"-test.run=^TestManagedJobHelper$")
 parent.Env=append(os.Environ(),"NEXUS_JOB_FIXTURE=parent")
 output,e:=parent.StdoutPipe();if e!=nil{t.Fatal(e)}
 parent.Stderr=parent.Stdout
 if e=parent.Start();e!=nil{t.Fatal(e)}
 waited:=false
 defer func(){if !waited{_ = parent.Process.Kill();_ = parent.Wait()}}()
 lines:=make(chan string,1)
 go func(){s:=bufio.NewScanner(output);for s.Scan(){if strings.HasPrefix(s.Text(),"READY:"){lines<-s.Text();return}};lines<-""}()
 var line string
 select{case line=<-lines:case <-time.After(15*time.Second):t.Fatal("parent did not initialize job")}
 pid,e:=strconv.ParseUint(strings.TrimPrefix(line,"READY:"),10,32);if e!=nil{t.Fatal("job fixture failed",line,e)}
 // SYNCHRONIZE | PROCESS_TERMINATE (the latter only for fixture cleanup).
 child,e:=syscall.OpenProcess(0x00100000|0x0001,false,uint32(pid));if e!=nil{t.Fatal(e)}
 defer syscall.CloseHandle(child)
 defer func(){_ = syscall.TerminateProcess(child,1)}()
 if e=parent.Process.Kill();e!=nil{t.Fatal(e)}
 _=parent.Wait();waited=true
 result,e:=syscall.WaitForSingleObject(child,10000)
 if e!=nil||result!=0{t.Fatalf("child did not exit with parent: %d %v",result,e)}
}
