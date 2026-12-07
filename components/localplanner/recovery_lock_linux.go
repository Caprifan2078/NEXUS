package localplanner
import("os";"syscall")
func lockRecoveryFile(path string)(func(),error){
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW,0600);if e!=nil{return nil,e}
 if info,e:=f.Stat();e!=nil||!info.Mode().IsRegular(){f.Close();return nil,ErrRecoveryConflict}
 if e=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{f.Close();return nil,ErrRecoveryConflict}
 return func(){_ = syscall.Flock(int(f.Fd()),syscall.LOCK_UN);_ = f.Close()},nil
}
