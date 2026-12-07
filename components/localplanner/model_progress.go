package localplanner

import(
 "io"
 "os"
 "time"
)

// ModelDownloadProgress reports observed bytes, not a predicted duration.
// Total is zero when neither the pinned manifest nor response gives a size.
type ModelDownloadProgress struct{Phase string; Bytes,Total int64; BytesPerSecond float64}
func notifyModelProgress(fn func(ModelDownloadProgress),p ModelDownloadProgress){if fn!=nil{fn(p)}}
type modelProgressWriter struct{
 w io.Writer
 progress func(ModelDownloadProgress)
 phase string
 total,bytes,speedBase int64
 started,last time.Time
 writeErr error
 writeSafeBytes int64
}
func newModelProgressWriter(w io.Writer,phase string,total int64,fn func(ModelDownloadProgress))*modelProgressWriter{
 if total<0{total=0}
 p:=&modelProgressWriter{w:w,progress:fn,phase:phase,total:total,started:time.Now()}
 p.emit();return p
}
func(p *modelProgressWriter)emit(){
 if p.progress==nil{return}
 now:=time.Now();p.last=now
 speed:=0.0;if seconds:=now.Sub(p.started).Seconds();seconds>0{speed=float64(p.bytes-p.speedBase)/seconds}
 notifyModelProgress(p.progress,ModelDownloadProgress{Phase:p.phase,Bytes:p.bytes,Total:p.total,BytesPerSecond:speed})
}
func(p *modelProgressWriter)Write(b []byte)(int,error){
 before:=p.bytes
 n,e:=p.w.Write(b);p.bytes+=int64(n)
 if e==nil&&n!=len(b){e=io.ErrShortWrite}
 if e!=nil&&p.writeErr==nil{p.writeErr=e;p.writeSafeBytes=before}
 if p.progress!=nil&&time.Since(p.last)>=100*time.Millisecond{p.emit()}
 return n,e
}

// Roll back only the failed write, retaining previously successful bytes.
// The caller supplies an already validated strong ETag. Every retained
// prefix must still pass the full pinned digest check on the next launch.
func rollbackModelWrite(f *os.File,p *modelProgressWriter,tag string)bool{
 if f==nil||p==nil||p.writeErr==nil||tag==""||p.writeSafeBytes<=0||p.writeSafeBytes>p.bytes||p.bytes>p.total{return false}
 info,e:=f.Stat();if e!=nil||!info.Mode().IsRegular()||info.Size()<p.writeSafeBytes||info.Size()>p.total{return false}
 if e=f.Truncate(p.writeSafeBytes);e!=nil{return false}
 return f.Sync()==nil
}
