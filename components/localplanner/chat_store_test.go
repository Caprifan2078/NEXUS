package localplanner

import(
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
const storedFixture=`{"schema":"nexus-local-chat-v2","messages":[{"role":"user","content":"Привет"},{"role":"assistant","content":"Ответ","model":"test:local","truncated":false}],"draft":"черновик","recentContext":true}`
func TestChatStoreRoundTrip(t *testing.T){
 root:=filepath.Join(t.TempDir(),"chats");s:=NewChatStore(root)
 items,e:=s.List();if e!=nil||len(items)!=0{t.Fatal(items,e)}
 if _,e=os.Stat(root);!os.IsNotExist(e){t.Fatal("created directory before explicit save")}
 first,e:=s.Save([]byte(storedFixture));if e!=nil{t.Fatal(e)}
 second,e:=s.Save([]byte(storedFixture));if e!=nil||second.ID==first.ID{t.Fatal(second,e)}
 for _,item:=range []ChatSnapshot{first,second}{
  raw,e:=NewChatStore(root).Load(item.ID);if e!=nil||string(raw)!=storedFixture{t.Fatal(e)}
 }
 items,e=NewChatStore(root).List();if e!=nil||len(items)!=2||items[0].Messages!=2{t.Fatal(items,e)}
 for _,raw:=range []string{"{}",storedFixture+"{}",strings.Replace(storedFixture,"\"draft\":","\"draft\":\"duplicate\",\"draft\":",1),strings.Replace(storedFixture,"\"user\"","\"system\"",1),strings.Replace(storedFixture,"\"черновик\"","\"\\ud800\"",1),strings.Replace(storedFixture,"\"Привет\"","\""+strings.Repeat("x",8193)+"\"",1)}{
  if _,e=s.Save([]byte(raw));e==nil{t.Fatal("accepted invalid snapshot")}
 }
 if _,e=s.Load("../outside");e==nil{t.Fatal("path traversal accepted")}
 if e=os.WriteFile(filepath.Join(root,first.ID+".json"),[]byte("corrupt"),0600);e!=nil{t.Fatal(e)}
 if _,e=s.Load(first.ID);e==nil{t.Fatal("corrupt data accepted")}
 items,e=s.List();if e!=nil||len(items)!=2{t.Fatal(items,e)}
 found:=false;for _,item:=range items{if item.ID==first.ID&&item.Damaged{found=true}};if !found{t.Fatal("damaged snapshot hidden")}
 raw,e:=s.Load(second.ID);if e!=nil||string(raw)!=storedFixture{t.Fatal("other snapshot damaged",e)}
 for i:=2;i<maxChatSnapshots;i++{if _,e=s.Save([]byte(storedFixture));e!=nil{t.Fatal(e)}}
 if _,e=s.Save([]byte(storedFixture));e==nil{t.Fatal("limit not enforced")}
 entries,e:=os.ReadDir(root);if e!=nil||len(entries)!=maxChatSnapshots{t.Fatal(entries,e)}
 if e=s.Remove(first.ID);e!=nil{t.Fatal(e)}
 if _,e=s.Save([]byte(storedFixture));e!=nil{t.Fatal("capacity not recovered",e)}
 if _,e=s.Load(second.ID);e!=nil{t.Fatal("other snapshot lost",e)}
 if e=s.Remove("../outside");e==nil{t.Fatal("unsafe removal")}
 if e=os.WriteFile(filepath.Join(root,".snapshot-crash"),[]byte("partial"),0600);e!=nil{t.Fatal(e)}
 items,e=NewChatStore(root).List();if e!=nil||len(items)!=20{t.Fatal("unfinished write exposed",items,e)}
}
func TestChatStoreHTTP(t *testing.T){
 store:=NewChatStore(filepath.Join(t.TempDir(),"chats"))
 ws,e:=NewWorkspaceWithStore([]byte("page"),mockWorkspaceBackend{},"",time.Second,nil,nil,store);if e!=nil{t.Fatal(e)}
 defer ws.Close();go ws.Serve()
 origin:=strings.Split(ws.URL,"/session/")[0];token:=strings.Split(ws.URL,"/")[4]
 client:=&http.Client{Timeout:5*time.Second}
 post:=func(path,body,secret string)(int,string){
  req,e:=http.NewRequest("POST",ws.URL+"chat-store-"+path,strings.NewReader(body));if e!=nil{t.Fatal(e)}
  req.Header.Set("Content-Type","application/json");req.Header.Set("Origin",origin);req.Header.Set("X-Nexus-Session",secret)
  r,e:=client.Do(req);if e!=nil{t.Fatal(e)};defer r.Body.Close()
  b,e:=io.ReadAll(r.Body);if e!=nil{t.Fatal(e)};return r.StatusCode,string(b)
 }
 if code,_:=post("save",storedFixture,"wrong");code!=403{t.Fatal(code)}
 if code,_:=post("save","{}",token);code!=400{t.Fatal(code)}
 if code,_:=post("load",`{"id":"../x"}`,token);code!=400{t.Fatal(code)}
 if code,b:=post("list","{}",token);code!=200||!strings.Contains(b,"[]"){t.Fatal(code,b)}
 if code,b:=post("save",storedFixture,token);code!=200{t.Fatal(code,b)}
 items,e:=store.List();if e!=nil||len(items)!=1{t.Fatal(e)}
 if code,b:=post("load","{\"id\":\""+items[0].ID+"\"}",token);code!=200||!strings.Contains(b,"черновик"){t.Fatal(code,b)}
 body:="{\"id\":\""+items[0].ID+"\"}"
 if code,_:=post("remove",body,"wrong");code!=403{t.Fatal(code)}
 if code,_:=post("remove",body,token);code!=200{t.Fatal(code)}
 if code,_:=post("load",body,token);code!=422{t.Fatal(code)}
}
