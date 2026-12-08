//go:build linux

package localplanner

import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "os/signal"
 "path/filepath"
 "strings"
 "syscall"
 "testing"
 "time"
)

const quotaPrefix=32*1024
const quotaTag="\"quota-revision\""

func quotaModelEntry()([]byte,catalogEntry){
 raw:=append(fixtureGGUF("quota fixture"),bytes.Repeat([]byte("0123456789abcdef"),8192)...)
 return raw,catalogEntry{CatalogModel:CatalogModel{ID:"quota",MaxBytes:int64(len(raw))},source:catalog[0].source,digest:fmt.Sprintf("%x",sha256.Sum256(raw)),filename:"model.gguf",exactBytes:int64(len(raw))}
}
func quotaModelClient(t *testing.T,raw []byte,offset int)*http.Client{
 t.Helper()
 return &http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){
  h:=make(http.Header);h.Set("ETag",quotaTag);status:=200
  if offset>0{
   if req.Header.Get("Range")!=fmt.Sprintf("bytes=%d-",offset)||req.Header.Get("If-Range")!=quotaTag{t.Fatal("wrong resume offset",req.Header)}
   status=206;h.Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",offset,len(raw)-1,len(raw)))
  }else if req.Header.Get("Range")!=""{t.Fatal("unexpected range")}
  return &http.Response{StatusCode:status,ContentLength:int64(len(raw)-offset),Header:h,Body:io.NopCloser(bytes.NewReader(raw[offset:])),Request:req},nil
 })}
}

// A child-only kernel file size limit produces a genuine EFBIG/short write
// without filling the runner's disk or changing the parent process limits.
func TestModelDiskLimitHelper(t *testing.T){
 root:=os.Getenv("NEXUS_TEST_DISK_LIMIT_ROOT");if root==""{return}
 offset:=0;if os.Getenv("NEXUS_TEST_DISK_LIMIT_MODE")=="resume"{offset=quotaPrefix}
 signal.Ignore(syscall.SIGXFSZ)
 var lim syscall.Rlimit;if e:=syscall.Getrlimit(syscall.RLIMIT_FSIZE,&lim);e!=nil{t.Fatal(e)}
 lim.Cur=quotaPrefix+7;if e:=syscall.Setrlimit(syscall.RLIMIT_FSIZE,&lim);e!=nil{t.Fatal(e)}
 raw,entry:=quotaModelEntry()
 file,e:=downloadPersistentModel(context.Background(),quotaModelClient(t,raw,offset),entry,root,nil)
 if file!=""||e==nil||!strings.Contains(e.Error(),"write failed"){t.Fatal("expected disk write failure",file,e)}
}
func TestPersistentModelAfterKernelWriteLimit(t *testing.T){
 for _,mode:=range []string{"fresh","resume"}{t.Run(mode,func(t *testing.T){
  root:=t.TempDir();raw,entry:=quotaModelEntry();dir:=filepath.Join(root,".partial-"+entry.ID+"-"+entry.digest);part:=filepath.Join(dir,"model.part");meta:=filepath.Join(dir,"manifest")
  if mode=="resume"{
   if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
   if e:=os.WriteFile(part,raw[:quotaPrefix],0600);e!=nil{t.Fatal(e)}
   if e:=writePartialManifest(meta,entry,quotaTag);e!=nil{t.Fatal(e)}
  }
  ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,os.Args[0],"-test.run=^TestModelDiskLimitHelper$")
  cmd.Env=append(os.Environ(),"NEXUS_TEST_DISK_LIMIT_ROOT="+root,"NEXUS_TEST_DISK_LIMIT_MODE="+mode)
  if out,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("limited child: %v\n%s",e,out)}
  got,e:=os.ReadFile(part);if e!=nil||!bytes.Equal(got,raw[:quotaPrefix]){t.Fatal("durable prefix not preserved",len(got),e)}
  if tag,e:=readPartialManifest(meta,entry);e!=nil||tag!=quotaTag{t.Fatal("validator lost",e)}
  file,e:=downloadPersistentModel(ctx,quotaModelClient(t,raw,quotaPrefix),entry,root,nil)
  if e!=nil||!verifyCatalogFile(ctx,file,entry){t.Fatal("restart verification failed",file,e)}
  if _,e=os.Stat(part);!os.IsNotExist(e){t.Fatal("partial remains after publication",e)}
 })}
}
