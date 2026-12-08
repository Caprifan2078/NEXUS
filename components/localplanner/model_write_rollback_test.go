package localplanner

import (
 "errors"
 "io"
 "os"
 "path/filepath"
 "testing"
)

type prefixFaultWriter struct{f *os.File; n int; err error}
func(w prefixFaultWriter)Write(b []byte)(int,error){n,e:=w.f.Write(b[:w.n]);if e!=nil{return n,e};return n,w.err}

func TestModelWriteRollback(t *testing.T){
 for _,tc:=range []struct{name string; prefix string; tag string; n int; err error; total int64; keep bool}{
  {"partial write", "good", "tag", 2, errors.New("disk full"), 16, true},
  {"zero write", "good", "tag", 0, errors.New("disk full"), 16, true},
  {"short write", "good", "tag", 2, nil, 16, true},
  {"full write with error", "good", "tag", 4, errors.New("I/O error"), 16, true},
  {"no prefix", "", "tag", 2, errors.New("disk full"), 16, false},
  {"no validator", "good", "", 2, errors.New("disk full"), 16, false},
  {"oversize", "good", "tag", 2, errors.New("disk full"), 5, false},
 }{
  t.Run(tc.name,func(t *testing.T){
   path:=filepath.Join(t.TempDir(),"partial");f,e:=os.Create(path);if e!=nil{t.Fatal(e)};defer f.Close()
   p:=newModelProgressWriter(f,"download",tc.total,nil)
   if _,e=p.Write([]byte(tc.prefix));e!=nil{t.Fatal(e)}
   p.w=prefixFaultWriter{f,tc.n,tc.err}
   if _,e=p.Write([]byte("tail"));e==nil{t.Fatal("write failure missing")}
   if tc.err==nil&&!errors.Is(p.writeErr,io.ErrShortWrite){t.Fatal(p.writeErr)}
   if got:=rollbackModelWrite(f,p,tc.tag);got!=tc.keep{t.Fatal("retention",got,tc.keep)}
   if tc.keep{if e=f.Close();e!=nil{t.Fatal(e)};b,e:=os.ReadFile(path);if e!=nil||string(b)!=tc.prefix{t.Fatal(string(b),e)}}
  })
 }
}

func TestModelWriteRollbackRejectsUnsafeFile(t *testing.T){
 for _,closed:=range []bool{false,true}{
  f,e:=os.CreateTemp(t.TempDir(),"partial");if e!=nil{t.Fatal(e)}
  p:=newModelProgressWriter(f,"resuming",16,nil);p.bytes=4;p.w=prefixFaultWriter{f,0,errors.New("disk full")};_,_=p.Write([]byte("tail"))
  if closed{f.Close()}
  if rollbackModelWrite(f,p,"tag"){t.Fatal("unsafe file retained")};f.Close()
 }
}
