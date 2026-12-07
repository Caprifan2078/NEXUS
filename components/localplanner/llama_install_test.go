package localplanner

import (
 "archive/zip"
 "context"
 "encoding/binary"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
type engineFixture struct{name string;data []byte;mode os.FileMode}
func fakePE(dll bool)[]byte{
 data:=make([]byte,128);copy(data,"MZ");binary.LittleEndian.PutUint32(data[60:],64);copy(data[64:],"PE\x00\x00")
 binary.LittleEndian.PutUint16(data[68:],0x8664);binary.LittleEndian.PutUint16(data[84:],2);flags:=uint16(2);if dll{flags|=0x2000};binary.LittleEndian.PutUint16(data[86:],flags);binary.LittleEndian.PutUint16(data[88:],0x20b)
 return data
}
func engineZIPFixture(t *testing.T,entries []engineFixture)string{
 t.Helper();f,e:=os.CreateTemp(t.TempDir(),"runtime-*.zip");if e!=nil{t.Fatal(e)}
 z:=zip.NewWriter(f)
 for _,entry:=range entries{
  h:=&zip.FileHeader{Name:entry.name,Method:zip.Store};h.SetMode(entry.mode)
  w,e:=z.CreateHeader(h);if e!=nil{t.Fatal(e)};if _,e=w.Write(entry.data);e!=nil{t.Fatal(e)}
 }
 if e=z.Close();e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 return f.Name()
}
func TestInstallLlamaZIP(t *testing.T){
 root:=t.TempDir();ctx:=context.Background()
 good:=[]engineFixture{{"bundle/llama-server.exe",fakePE(false),0600},{"bundle/ggml.dll",fakePE(true),0600},{"bundle/LICENSE",[]byte("license"),0600},{"bundle/llama-cli.exe",fakePE(false),0600}}
 archive:=engineZIPFixture(t,good)
 exe,e:=InstallLlamaZIP(ctx,archive,root);if e!=nil{t.Fatal(e)}
 if _,e=os.Stat(filepath.Join(filepath.Dir(exe),"ggml.dll"));e!=nil{t.Fatal(e)}
 if _,e=os.Stat(filepath.Join(filepath.Dir(exe),"llama-cli.exe"));!os.IsNotExist(e){t.Fatal("unneeded executable extracted")}
 second,e:=InstallLlamaZIP(ctx,archive,root);if e!=nil||second==exe{t.Fatal(second,e)}
 for _,entry:=range []engineFixture{
  {"../escape.dll",fakePE(true),0600},{"bundle\\escape.dll",fakePE(true),0600},{"C:/escape.dll",fakePE(true),0600},
  {"bundle/CON.dll",fakePE(true),0600},{"bundle/CON .dll",fakePE(true),0600},{"bundle/ggml.DLL",fakePE(true),0600},{"bundle/link.dll",[]byte("target"),os.ModeSymlink|0777},
  {"other/llama-server.exe",fakePE(false),0600},{"bundle/bad.dll",[]byte("invalid PE"),0600},{"bundle/ggml.dll/child.txt",[]byte("collision"),0600},
 }{
  bad:=append(append([]engineFixture{},good...),entry)
  if _,e=InstallLlamaZIP(ctx,engineZIPFixture(t,bad),root);e==nil{t.Fatal("accepted",entry.name)}
 }
 bad:=append([]engineFixture{},good...);bad[0].data=[]byte("wrong PE")
 if _,e=InstallLlamaZIP(ctx,engineZIPFixture(t,bad),root);e==nil{t.Fatal("bad PE accepted")}
 corrupted,e:=os.ReadFile(archive);if e!=nil{t.Fatal(e)}
 i:=strings.Index(string(corrupted),"license");if i<0{t.Fatal("fixture license absent")};corrupted[i]='X'
 badZIP:=filepath.Join(t.TempDir(),"bad.zip");if e=os.WriteFile(badZIP,corrupted,0600);e!=nil{t.Fatal(e)}
 if _,e=InstallLlamaZIP(ctx,badZIP,root);e==nil{t.Fatal("bad CRC accepted")}
 // Central directory entry count is checked before invoking archive/zip.
 oversized,e:=os.ReadFile(archive);if e!=nil{t.Fatal(e)}
 pos:=len(oversized)-22
 binary.LittleEndian.PutUint16(oversized[pos+8:],513);binary.LittleEndian.PutUint16(oversized[pos+10:],513)
 bigZIP:=filepath.Join(t.TempDir(),"big.zip");if e=os.WriteFile(bigZIP,oversized,0600);e!=nil{t.Fatal(e)}
 if _,e=InstallLlamaZIP(ctx,bigZIP,root);e==nil{t.Fatal("oversized directory accepted")}
 canceled,cancel:=context.WithCancel(ctx);cancel()
 if _,e=InstallLlamaZIP(canceled,archive,root);e==nil{t.Fatal("cancel ignored")}
 entries,e:=os.ReadDir(root);if e!=nil||len(entries)!=2{t.Fatal("previous installs changed or staging leaked",entries,e)}
 if _,e=os.Stat(exe);e!=nil{t.Fatal("previous engine lost")}
}
