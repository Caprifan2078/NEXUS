package localplanner

import (
 "archive/zip"
 "bytes"
 "context"
 "encoding/binary"
 "errors"
 "io"
 "os"
 "path"
 "path/filepath"
 "regexp"
 "strings"
)

const maxEngineZIP=512<<20
const maxEngineExpanded=2<<30
const maxEngineEntries=512
var engineSegment=regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_. -]{0,127}$")

// Validate every path, even unused entries, independently of host OS.
func engineZIPPath(name string,dir bool)(string,error){
 if dir{name=strings.TrimSuffix(name,"/")}
 if len(name)>240||strings.ContainsAny(name,"\\:")||strings.HasPrefix(name,"/"){return "",errors.New("unsafe archive path")}
 for _,segment:=range strings.Split(name,"/"){
  if !engineSegment.MatchString(segment)||strings.HasSuffix(segment,".")||strings.HasSuffix(segment," "){return "",errors.New("unsafe archive path")}
  stem:=strings.ToUpper(strings.TrimRight(strings.SplitN(segment,".",2)[0]," "))
  if stem=="CON"||stem=="PRN"||stem=="AUX"||stem=="NUL"||len(stem)==4&&(strings.HasPrefix(stem,"COM")||strings.HasPrefix(stem,"LPT"))&&stem[3]>='0'&&stem[3]<='9'{return "",errors.New("reserved Windows path")}
 }
 return name,nil
}
func engineFileWanted(name string)bool{
 base:=strings.ToLower(path.Base(name))
 return base=="llama-server.exe"||strings.HasSuffix(base,".dll")||base=="license"||strings.HasPrefix(base,"license.")||strings.HasPrefix(base,"license-")||strings.HasPrefix(base,"readme.")||strings.HasPrefix(base,"notice.")
}
func isAMD64PE(file string,dll bool)bool{
 f,e:=os.Open(file);if e!=nil{return false};defer f.Close()
 var dos [64]byte
 if _,e=io.ReadFull(f,dos[:]);e!=nil||string(dos[:2])!="MZ"{return false}
 offset:=binary.LittleEndian.Uint32(dos[60:64])
 if offset<64||offset>1<<20{return false}
 var pe [26]byte
 if _,e=f.ReadAt(pe[:],int64(offset));e!=nil{return false}
 flags:=binary.LittleEndian.Uint16(pe[22:24])
 return string(pe[:4])=="PE\x00\x00"&&binary.LittleEndian.Uint16(pe[4:6])==0x8664&&binary.LittleEndian.Uint16(pe[20:22])>=2&&binary.LittleEndian.Uint16(pe[24:26])==0x20b&&flags&2!=0&&(flags&0x2000!=0)==dll
}
// Bound central directory allocation before archive/zip reads it. Engine
// packages are small, single-disk ZIP32 files; ZIP64 is unnecessary here.
func checkEngineZIPDirectory(f io.ReaderAt,size int64)error{
 n:=size;if n>65557{n=65557}
 if n<22{return errors.New("truncated ZIP")}
 tail:=make([]byte,int(n))
 if _,e:=f.ReadAt(tail,size-n);e!=nil{return e}
 for i:=len(tail)-22;i>=0;i--{
  p:=tail[i:]
  if !bytes.Equal(p[:4],[]byte{0x50,0x4b,0x05,0x06})||int(binary.LittleEndian.Uint16(p[20:22]))!=len(p)-22{continue}
  disk,cdDisk:=binary.LittleEndian.Uint16(p[4:6]),binary.LittleEndian.Uint16(p[6:8])
  count,all:=binary.LittleEndian.Uint16(p[8:10]),binary.LittleEndian.Uint16(p[10:12])
  cdSize,cdOffset:=uint64(binary.LittleEndian.Uint32(p[12:16])),uint64(binary.LittleEndian.Uint32(p[16:20]))
  if disk!=0||cdDisk!=0||count!=all||all==0||all>maxEngineEntries||cdSize>1<<20||cdSize<uint64(all)*46||cdOffset+cdSize!=uint64(size-n+int64(i)){return errors.New("unsupported or oversized ZIP directory")}
  return nil
 }
 return errors.New("ZIP end directory missing")
}
type engineContextReader struct{ctx context.Context;r io.Reader}
func(r engineContextReader)Read(p []byte)(int,error){if e:=r.ctx.Err();e!=nil{return 0,e};return r.r.Read(p)}

// InstallLlamaZIP imports a trusted local release package; it does not attest
// provenance or execute it. Only server-directory runtime files and notices
// are extracted into a fresh private staging directory. Successful staging
// is retained as a separate version, without replacing an old engine.
func InstallLlamaZIP(ctx context.Context,archive,root string)(string,error){
 if ctx.Err()!=nil{return "",ctx.Err()}
 f,e:=os.Open(archive);if e!=nil{return "",errors.New("cannot open ZIP")};defer f.Close()
 info,e:=f.Stat();if e!=nil||!info.Mode().IsRegular()||info.Size()<22||info.Size()>maxEngineZIP{return "",errors.New("ZIP exceeds size limit or is not a regular file")}
 if e=checkEngineZIPDirectory(f,info.Size());e!=nil{return "",e}
 z,e:=zip.NewReader(f,info.Size());if e!=nil||len(z.File)==0||len(z.File)>maxEngineEntries{return "",errors.New("invalid or oversized ZIP directory")}
 seen:=map[string]bool{}
 var serverDir string;servers:=0;var total uint64
 for _,entry:=range z.File{
  if ctx.Err()!=nil{return "",ctx.Err()}
  mode:=entry.Mode();dir:=entry.FileInfo().IsDir()
  if !dir&&!mode.IsRegular()||entry.Flags&1!=0||(entry.Method!=zip.Store&&entry.Method!=zip.Deflate){return "",errors.New("unsupported archive entry")}
  name,e:=engineZIPPath(entry.Name,dir);if e!=nil{return "",e}
  key:=strings.ToLower(name)
  if _,ok:=seen[key];ok{return "",errors.New("duplicate archive path")};seen[key]=dir
  if entry.UncompressedSize64>maxEngineExpanded-total{return "",errors.New("expanded archive exceeds 2 GiB")}
  total+=entry.UncompressedSize64
  if !dir&&strings.EqualFold(path.Base(name),"llama-server.exe"){servers++;serverDir=path.Dir(name)}
 }
 if servers!=1{return "",errors.New("expected exactly one llama-server.exe")}
 for key:=range seen{for parent:=path.Dir(key);parent!=".";parent=path.Dir(parent){if dir,exists:=seen[parent];exists&&!dir{return "",errors.New("archive file/directory collision")}}}
 if e=os.MkdirAll(root,0700);e!=nil{return "",errors.New("cannot create engine directory")}
 stage,e:=os.MkdirTemp(root,"llama-");if e!=nil{return "",errors.New("cannot create installation directory")}
 success:=false;defer func(){if !success{_ = os.RemoveAll(stage)}}()
 server:=""
 for _,entry:=range z.File{
  if e=ctx.Err();e!=nil{return "",e}
  if entry.FileInfo().IsDir()||path.Dir(entry.Name)!=serverDir||!engineFileWanted(entry.Name){continue}
  name:=path.Base(entry.Name)
  target:=filepath.Join(stage,name)
  if strings.EqualFold(name,"llama-server.exe"){target=filepath.Join(stage,"llama-server.exe");server=target}
  r,e:=entry.Open();if e!=nil{return "",errors.New("cannot read archive member")}
  out,e:=os.OpenFile(target,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
  if e!=nil{r.Close();return "",errors.New("cannot create engine file")}
  n,copyErr:=io.Copy(out,io.LimitReader(engineContextReader{ctx,r},int64(entry.UncompressedSize64)+1))
  syncErr:=out.Sync();closeErr:=out.Close();_ = r.Close()
  if copyErr!=nil||syncErr!=nil||closeErr!=nil||n!=int64(entry.UncompressedSize64){return "",errors.New("corrupt archive member or disk write failure")}
  if strings.HasSuffix(strings.ToLower(name),".dll")&&!isAMD64PE(target,true){return "",errors.New("DLL is not Windows x64")}
 }
 if server==""||!isAMD64PE(server,false){return "",errors.New("server is not Windows x64 PE")}
 if e=ctx.Err();e!=nil{return "",e}
 success=true
 return server,nil
}
