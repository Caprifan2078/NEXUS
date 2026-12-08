//go:build linux || windows

package localplanner

import(
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "time"
)

func crashModelEntry()([]byte,catalogEntry){
 raw:=fixtureGGUF("crash fixture")
 return raw,catalogEntry{CatalogModel:CatalogModel{ID:"crash",MaxBytes:1024},source:catalog[0].source,digest:fmt.Sprintf("%x",sha256.Sum256(raw)),filename:"model.gguf",exactBytes:int64(len(raw))}
}

type crashDownloadBody struct{prefix *bytes.Reader;ready string}
func(b *crashDownloadBody)Read(p []byte)(int,error){
 n,e:=b.prefix.Read(p);if e!=io.EOF{return n,e}
 // The first Read has returned and the synchronous writer has already
 // committed those bytes to the OS. Block until the test kills the process.
 if e=os.WriteFile(b.ready,[]byte("ready"),0600);e!=nil{return 0,e}
 time.Sleep(time.Minute)
 return 0,io.ErrUnexpectedEOF
}
func(b *crashDownloadBody)Close()error{return nil}

func TestPersistentModelCrashHelper(t *testing.T){
 root:=os.Getenv("NEXUS_MODEL_CRASH_ROOT");if root==""{return}
 raw,entry:=crashModelEntry()
 client:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
  h:=make(http.Header);h.Set("ETag","\"crash-version\"")
  return &http.Response{StatusCode:200,ContentLength:int64(len(raw)),Header:h,Body:&crashDownloadBody{bytes.NewReader(raw[:64]),filepath.Join(root,"ready")},Request:req},nil
 })}
 if _,e:=downloadPersistentModel(context.Background(),client,entry,root,nil);e!=nil{t.Fatal(e)}
 t.Fatal("child should have been terminated")
}

func TestPersistentModelAfterProcessDeath(t *testing.T){
 root:=t.TempDir();raw,entry:=crashModelEntry()
 cmd:=exec.Command(os.Args[0],"-test.run=^TestPersistentModelCrashHelper$")
 cmd.Env=append(os.Environ(),"NEXUS_MODEL_CRASH_ROOT="+root)
 if e:=cmd.Start();e!=nil{t.Fatal(e)}
 waited:=false;defer func(){if !waited{_ = cmd.Process.Kill();_ = cmd.Wait()}}()
 deadline:=time.Now().Add(10*time.Second)
 for{
  if _,e:=os.Stat(filepath.Join(root,"ready"));e==nil{break}
  if time.Now().After(deadline){t.Fatal("child did not start transfer")}
  time.Sleep(20*time.Millisecond)
 }
 part:=filepath.Join(root,".partial-"+entry.ID+"-"+entry.digest,"model.part")
 if info,e:=os.Stat(part);e!=nil||info.Size()!=64{t.Fatal("prefix not written before crash",info,e)}
 if e:=cmd.Process.Kill();e!=nil{t.Fatal(e)}
 _ = cmd.Wait();waited=true
 calls:=0
 client:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
  calls++
  if req.Header.Get("Range")!="bytes=64-"||req.Header.Get("If-Range")!="\"crash-version\""{t.Fatal("prefix not resumed",req.Header)}
  h:=make(http.Header);h.Set("ETag","\"crash-version\"");h.Set("Content-Range",fmt.Sprintf("bytes 64-%d/%d",len(raw)-1,len(raw)))
  return &http.Response{StatusCode:206,ContentLength:int64(len(raw)-64),Header:h,Body:io.NopCloser(bytes.NewReader(raw[64:])),Request:req},nil
 })}
 file,e:=downloadPersistentModel(context.Background(),client,entry,root,nil)
 if e!=nil||calls!=1||!verifyCatalogFile(context.Background(),file,entry){t.Fatal(file,e,calls)}
 if _,e=os.Stat(part);!os.IsNotExist(e){t.Fatal("published partial still exists")}
}
