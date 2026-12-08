package localplanner

import(
 "crypto/rand"
 "encoding/hex"
 "errors"
 "io"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "sync"
 "time"
 "unicode/utf16"
 "unicode/utf8"
)
const MaxStoredChatBytes=16<<20
const maxChatSnapshots=20
var ErrInvalidChatSnapshot=errors.New("invalid chat snapshot")
var snapshotID=regexp.MustCompile("^[a-f0-9]{32}$")
func validSnapshotID(id string)bool{return snapshotID.MatchString(id)}
type ChatSnapshot struct{
 ID string `json:"id"`
 SavedAt time.Time `json:"savedAt"`
 Messages int `json:"messages"`
 Damaged bool `json:"damaged"`
}
type ChatStore struct{root string;mu sync.Mutex}
func NewChatStore(root string)*ChatStore{return &ChatStore{root:root}}
func storedText(s string,max int,empty bool)bool{return utf8.ValidString(s)&&len(s)<=max&&(empty||jsTrim(s)!="")&&!strings.ContainsAny(s,"\x00\uFFFD")}
func validateStoredChat(v any)error{
 bad:=ErrInvalidChatSnapshot
 m,ok:=object(v,"schema","messages","draft","recentContext");if !ok||m["schema"]!="nexus-local-chat-v2"{return bad}
 draft,ok:=m["draft"].(string);if !ok||!storedText(draft,32768,true)||len(utf16.Encode([]rune(draft)))>8192{return bad}
 if _,ok=m["recentContext"].(bool);!ok{return bad}
 messages,ok:=m["messages"].([]any);if !ok||len(messages)>200||len(messages)%2!=0{return bad}
 total:=0
 for i,v:=range messages{
  user:=i%2==0;keys:=[]string{"role","content"};role:="user";limit:=8192
  if !user{keys=append(keys,"model","truncated");role="assistant";limit=32768}
  item,ok:=object(v,keys...);if !ok||item["role"]!=role{return bad}
  text,ok:=item["content"].(string);if !ok||!storedText(text,limit,false){return bad}
  total+=len(text);if total>2<<20{return bad}
  if !user{
   model,ok:=item["model"].(string);if !ok||!storedText(model,1024,false)||len(utf16.Encode([]rune(model)))>256||strings.IndexFunc(model,func(r rune)bool{return r<32})>=0{return bad}
   if _,ok=item["truncated"].(bool);!ok{return bad}
  }
 }
 return nil
}
func(s *ChatStore)directory(create bool)error{
 if s.root==""{return errors.New("no storage directory")}
 if create{if e:=os.MkdirAll(s.root,0700);e!=nil{return e}}
 info,e:=os.Lstat(s.root);if e!=nil{return e}
 if !info.IsDir()||info.Mode()&os.ModeSymlink!=0{return errors.New("invalid snapshot directory")}
 return nil
}
func(s *ChatStore)inventory()([]string,error){
 if e:=s.directory(false);os.IsNotExist(e){return []string{},nil}else if e!=nil{return nil,e}
 d,e:=os.Open(s.root);if e!=nil{return nil,e};defer d.Close()
 entries,e:=d.ReadDir(1025);if e!=nil&&e!=io.EOF{return nil,e}
 if len(entries)>1024{return nil,errors.New("too many directory entries")}
 ids:=[]string{}
 for _,entry:=range entries{
  name:=entry.Name();id:=strings.TrimSuffix(name,".json")
  if strings.HasSuffix(name,".json")&&validSnapshotID(id){ids=append(ids,id)}
 }
 if len(ids)>maxChatSnapshots{return nil,errors.New("snapshot limit exceeded")}
 return ids,nil
}
func(s *ChatStore)read(id string)([]byte,ChatSnapshot,error){
 var item ChatSnapshot
 if !validSnapshotID(id){return nil,item,errors.New("invalid snapshot id")}
 if e:=s.directory(false);e!=nil{return nil,item,e}
 name:=filepath.Join(s.root,id+".json")
 info,e:=os.Lstat(name);if e!=nil||!info.Mode().IsRegular()||info.Size()<1||info.Size()>MaxStoredChatBytes{return nil,item,errors.New("invalid snapshot file")}
 f,e:=os.Open(name);if e!=nil{return nil,item,e};defer f.Close()
 opened,e:=f.Stat();if e!=nil||!os.SameFile(info,opened){return nil,item,errors.New("snapshot changed")}
 raw,e:=io.ReadAll(io.LimitReader(f,MaxStoredChatBytes+1));if e!=nil||int64(len(raw))!=info.Size(){return nil,item,errors.New("snapshot read failed")}
 value,e:=strictValue(raw,MaxStoredChatBytes);if e!=nil{return nil,item,e}
 if e=validateStoredChat(value);e!=nil{return nil,item,e}
 item=ChatSnapshot{ID:id,SavedAt:info.ModTime().UTC(),Messages:len(value.(map[string]any)["messages"].([]any))}
 return raw,item,nil
}
func(s *ChatStore)List()([]ChatSnapshot,error){
 s.mu.Lock();defer s.mu.Unlock()
 ids,e:=s.inventory();if e!=nil{return nil,e}
 items:=[]ChatSnapshot{}
 for _,id:=range ids{
  _,item,e:=s.read(id)
  if e!=nil{
   item=ChatSnapshot{ID:id,Damaged:true}
   if info,err:=os.Lstat(filepath.Join(s.root,id+".json"));err==nil{item.SavedAt=info.ModTime().UTC()}
  }
  items=append(items,item)
 }
 sort.Slice(items,func(i,j int)bool{if items[i].SavedAt.Equal(items[j].SavedAt){return items[i].ID>items[j].ID};return items[i].SavedAt.After(items[j].SavedAt)})
 return items,nil
}
func(s *ChatStore)Load(id string)([]byte,error){s.mu.Lock();defer s.mu.Unlock();raw,_,e:=s.read(id);return raw,e}
// Remove is explicit, never invoked by saving or opening a snapshot.
func(s *ChatStore)Remove(id string)error{
 s.mu.Lock();defer s.mu.Unlock()
 if !validSnapshotID(id){return errors.New("invalid snapshot id")}
 if e:=s.directory(false);e!=nil{return e}
 name:=filepath.Join(s.root,id+".json")
 info,e:=os.Lstat(name);if e!=nil{return e}
 if !info.Mode().IsRegular(){return errors.New("not a regular snapshot file")}
 return os.Remove(name)
}
func(s *ChatStore)Save(raw []byte)(ChatSnapshot,error){
 s.mu.Lock();defer s.mu.Unlock()
 var item ChatSnapshot
 value,e:=strictValue(raw,MaxStoredChatBytes);if e!=nil{return item,ErrInvalidChatSnapshot}
 if e=validateStoredChat(value);e!=nil{return item,e}
 ids,e:=s.inventory();if e!=nil{return item,e};if len(ids)>=maxChatSnapshots{return item,errors.New("snapshot limit reached")}
 if e=s.directory(true);e!=nil{return item,e}
 var secret [16]byte;if _,e=rand.Read(secret[:]);e!=nil{return item,e};id:=hex.EncodeToString(secret[:])
 name:=filepath.Join(s.root,id+".json")
 if _,e=os.Lstat(name);!os.IsNotExist(e){return item,errors.New("snapshot collision")}
 f,e:=os.CreateTemp(s.root,".snapshot-");if e!=nil{return item,e}
 defer os.Remove(f.Name());defer f.Close()
 if _,e=f.Write(raw);e!=nil{return item,e}
 if e=f.Sync();e!=nil{return item,e}
 if e=f.Close();e!=nil{return item,e}
 if e=os.Rename(f.Name(),name);e!=nil{return item,e}
 info,e:=os.Stat(name);if e!=nil{return item,e}
 return ChatSnapshot{ID:id,SavedAt:info.ModTime().UTC(),Messages:len(value.(map[string]any)["messages"].([]any))},nil
}
