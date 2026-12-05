package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
)

// materialize writes only the embedded app, never user documents. Versioned
// paths allow old and new browser tabs to coexist. Reject unexpected files.
func materialize(root string, payload []byte) (string, error) {
 if len(payload)==0 || len(payload)>4<<20 { return "",fmt.Errorf("invalid embedded payload size") }
 hash:=sha256.Sum256(payload)
 dir:=filepath.Join(root,fmt.Sprintf("portal-%x",hash[:16]))
 if err:=os.MkdirAll(dir,0700);err!=nil{return "",err}
 info,err:=os.Lstat(dir)
 if err!=nil{return "",err}
 if !info.IsDir()||info.Mode()&os.ModeSymlink!=0{return "",fmt.Errorf("invalid cache directory")}
 path:=filepath.Join(dir,"NEXUS.html")
 verify:=func()(bool,error){
  info,err:=os.Lstat(path)
  if os.IsNotExist(err){return false,nil}
  if err!=nil{return false,err}
  if !info.Mode().IsRegular()||info.Size()!=int64(len(payload)){return false,fmt.Errorf("unexpected cache file: %s",path)}
  f,err:=os.Open(path);if err!=nil{return false,err};defer f.Close()
  got,err:=io.ReadAll(io.LimitReader(f,int64(len(payload))+1))
  if err!=nil{return false,err}
  if !bytes.Equal(got,payload){return false,fmt.Errorf("cache integrity mismatch: %s",path)}
  return true,nil
 }
 if ok,err:=verify();err!=nil{return "",err}else if ok{return path,nil}
 // Stage in the same directory; publish using a non-overwriting hard link.
 // On filesystems without hard links, fail rather than risk replacing a file.
 f,err:=os.CreateTemp(dir,".nexus-*.tmp");if err!=nil{return "",err}
 defer os.Remove(f.Name())
 if _,err=f.Write(payload);err!=nil{f.Close();return "",err}
 if err=f.Close();err!=nil{return "",err}
 if err=os.Link(f.Name(),path);err!=nil{
  if ok,checkErr:=verify();checkErr!=nil{return "",checkErr}else if !ok{return "",err}
 }
 if ok,err:=verify();err!=nil{return "",err}else if !ok{return "",fmt.Errorf("cache file missing")}
 return path,nil
}
