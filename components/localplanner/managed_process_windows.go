package localplanner

import (
 "encoding/binary"
 "errors"
 "os/exec"
 "runtime"
 "syscall"
 "unsafe"
)

var (
 managedKernel=syscall.NewLazyDLL("kernel32.dll")
 createManagedJob=managedKernel.NewProc("CreateJobObjectW")
 setManagedJob=managedKernel.NewProc("SetInformationJobObject")
 assignManagedJob=managedKernel.NewProc("AssignProcessToJobObject")
)

// JOBOBJECT_EXTENDED_LIMIT_INFORMATION (class 9). Use the Windows ABI
// sizes explicitly: 144 bytes on 64-bit, 112 on 32-bit. LimitFlags is
// at byte offset 16 on both. The handle is unnamed and non-inheritable.
func protectManagedProcess(cmd *exec.Cmd)(func(),error){
 if cmd==nil||cmd.Process==nil{return nil,errors.New("process not started")}
 handle,_,_:=createManagedJob.Call(0,0)
 if handle==0{return nil,errors.New("CreateJobObjectW failed")}
 job:=syscall.Handle(handle)
 release:=func(){_ = syscall.CloseHandle(job)}
 size:=144
 if unsafe.Sizeof(uintptr(0))==4{size=112}
 info:=make([]byte,size)
 binary.LittleEndian.PutUint32(info[16:20],0x2000) // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
 ok,_,_:=setManagedJob.Call(handle,9,uintptr(unsafe.Pointer(&info[0])),uintptr(size))
 runtime.KeepAlive(info)
 if ok==0{release();return nil,errors.New("SetInformationJobObject failed")}
 // PROCESS_SET_QUOTA | PROCESS_TERMINATE. Keep the Go process handle
 // alive until assignment; do not identify or kill unrelated processes.
 process,e:=syscall.OpenProcess(0x0100|0x0001,false,uint32(cmd.Process.Pid))
 if e!=nil{release();return nil,e}
 defer syscall.CloseHandle(process)
 ok,_,_ = assignManagedJob.Call(handle,uintptr(process))
 runtime.KeepAlive(cmd)
 if ok==0{release();return nil,errors.New("AssignProcessToJobObject failed")}
 return release,nil
}
