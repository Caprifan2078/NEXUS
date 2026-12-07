package localplanner

import(
 "io"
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
 n,e:=p.w.Write(b);p.bytes+=int64(n)
 if e==nil&&n!=len(b){e=io.ErrShortWrite}
 if e!=nil{p.writeErr=e}
 if p.progress!=nil&&time.Since(p.last)>=100*time.Millisecond{p.emit()}
 return n,e
}
