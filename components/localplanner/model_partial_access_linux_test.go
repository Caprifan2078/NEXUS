//go:build linux

package localplanner

import (
 "bytes"
 "context"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "testing"
)

func TestPersistentModelPreservesInaccessiblePartial(t *testing.T){
 if os.Geteuid()==0{t.Skip("requires an unprivileged user")}
 for _,name:=range []string{"manifest","model.part"}{t.Run(name,func(t *testing.T){
  root:=t.TempDir();raw,entry:=quotaModelEntry();dir:=filepath.Join(root,".partial-"+entry.ID+"-"+entry.digest);part:=filepath.Join(dir,"model.part");meta:=filepath.Join(dir,"manifest")
  if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(part,raw[:quotaPrefix],0600);e!=nil{t.Fatal(e)}
  if e:=writePartialManifest(meta,entry,quotaTag);e!=nil{t.Fatal(e)}
  blocked:=filepath.Join(dir,name);if e:=os.Chmod(blocked,0);e!=nil{t.Fatal(e)}
  defer os.Chmod(blocked,0600)
  calls:=0
  client:=&http.Client{Transport:downloadFixture(func(req *http.Request)(*http.Response,error){calls++;return nil,io.ErrUnexpectedEOF})}
  file,e:=downloadPersistentModel(context.Background(),client,entry,root,nil)
  if file!=""||e==nil{t.Fatal("inaccessible partial accepted",file,e)}
  if e=os.Chmod(blocked,0600);e!=nil{t.Fatal("partial was removed",e)}
  got,e:=os.ReadFile(part);if e!=nil||!bytes.Equal(got,raw[:quotaPrefix]){t.Fatal("partial lost",e)}
  if tag,e:=readPartialManifest(meta,entry);e!=nil||tag!=quotaTag{t.Fatal("manifest lost",e)}
  if calls!=0{t.Fatal("unexpected network request",calls)}
  file,e=downloadPersistentModel(context.Background(),quotaModelClient(t,raw,quotaPrefix),entry,root,nil)
  if e!=nil||!verifyCatalogFile(context.Background(),file,entry){t.Fatal("resume failed",file,e)}
 })}
}
