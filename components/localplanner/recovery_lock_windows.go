package localplanner
import("os";"runtime";"syscall";"unsafe")
func lockRecoveryFile(path string)(func(),error){
 if info,e:=os.Lstat(path);e==nil&&!info.Mode().IsRegular(){return nil,ErrRecoveryConflict}
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_RDWR,0600);if e!=nil{return nil,e}
 if info,e:=f.Stat();e!=nil||!info.Mode().IsRegular(){f.Close();return nil,ErrRecoveryConflict}
 kernel:=syscall.NewLazyDLL("kernel32.dll")
 lock:=kernel.NewProc("LockFileEx");unlock:=kernel.NewProc("UnlockFileEx")
 var overlapped syscall.Overlapped
 result,_,_:=lock.Call(f.Fd(),3,0,1,0,uintptr(unsafe.Pointer(&overlapped)))
 runtime.KeepAlive(&overlapped);runtime.KeepAlive(f)
 if result==0{f.Close();return nil,ErrRecoveryConflict}
 return func(){var o syscall.Overlapped;unlock.Call(f.Fd(),0,1,0,uintptr(unsafe.Pointer(&o)));runtime.KeepAlive(&o);_ = f.Close()},nil
}
