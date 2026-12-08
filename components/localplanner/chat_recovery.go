package localplanner

import(
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
)
var ErrRecoveryConflict=errors.New("recovery revision changed")
type RecoveryState struct{
 Revision string `json:"revision"`
 Chat json.RawMessage `json:"chat"`
}
type recoveryRecord struct{
 Schema string `json:"schema"`
 Revision string `json:"revision"`
 Previous string `json:"previous"`
 Chat json.RawMessage `json:"chat"`
}
const recoveryLimit=MaxStoredChatBytes+1024
func recoverySlot(root string,i int)string{
 if i==0{return filepath.Join(root,"recovery-a.json")}
 return filepath.Join(root,"recovery-b.json")
}
func readRecoverySlot(path string)(recoveryRecord,error){
 var result recoveryRecord
 info,e:=os.Lstat(path);if e!=nil{return result,e}
 if !info.Mode().IsRegular()||info.Size()<1||info.Size()>recoveryLimit{return result,ErrInvalidChatSnapshot}
 f,e:=os.Open(path);if e!=nil{return result,e};defer f.Close()
 opened,e:=f.Stat();if e!=nil||!os.SameFile(info,opened){return result,ErrInvalidChatSnapshot}
 raw,e:=io.ReadAll(io.LimitReader(f,recoveryLimit+1));if e!=nil||int64(len(raw))!=info.Size(){return result,ErrInvalidChatSnapshot}
 v,e:=strictValue(raw,recoveryLimit);if e!=nil{return result,ErrInvalidChatSnapshot}
 m,ok:=object(v,"schema","revision","previous","chat");if !ok||m["schema"]!="nexus-chat-recovery-v1"{return result,ErrInvalidChatSnapshot}
 rev,ok:=m["revision"].(string);prev,ok2:=m["previous"].(string)
 if !ok||!ok2||!validSnapshotID(rev)||(prev!=""&&!validSnapshotID(prev))||rev==prev{return result,ErrInvalidChatSnapshot}
 if m["chat"]!=nil&&validateStoredChat(m["chat"])!=nil{return result,ErrInvalidChatSnapshot}
 if e=json.Unmarshal(raw,&result);e!=nil{return result,ErrInvalidChatSnapshot}
 return result,nil
}
// The current record must point to the other record. Never choose between
// unrelated valid records by wall clock. One valid slot survives a torn write.
func(s *ChatStore)recoveryCurrent()(recoveryRecord,int,error){
 if e:=s.directory(false);os.IsNotExist(e){return recoveryRecord{},-1,nil}else if e!=nil{return recoveryRecord{},-1,e}
 a,ea:=readRecoverySlot(recoverySlot(s.root,0));b,eb:=readRecoverySlot(recoverySlot(s.root,1))
 if ea==nil&&eb==nil{
  if a.Previous==b.Revision&&b.Previous!=a.Revision{return a,0,nil}
  if b.Previous==a.Revision&&a.Previous!=b.Revision{return b,1,nil}
  return recoveryRecord{},-1,ErrRecoveryConflict
 }
 if ea==nil{return a,0,nil};if eb==nil{return b,1,nil}
 if os.IsNotExist(ea)&&os.IsNotExist(eb){return recoveryRecord{},-1,nil}
 return recoveryRecord{},-1,ErrInvalidChatSnapshot
}
func(s *ChatStore)Recovery()(RecoveryState,error){
 s.mu.Lock();defer s.mu.Unlock()
 if e:=s.directory(false);os.IsNotExist(e){return RecoveryState{},nil}else if e!=nil{return RecoveryState{},e}
 // Serialize reads with the inactive-slot replacement and tombstone cleanup.
 unlock,e:=lockRecoveryFile(filepath.Join(s.root,".recovery-lock"));if e!=nil{return RecoveryState{},e};defer unlock()
 r,_,e:=s.recoveryCurrent()
 return RecoveryState{Revision:r.Revision,Chat:r.Chat},e
}
func(s *ChatStore)SetRecovery(expected string,chat json.RawMessage)(RecoveryState,error){
 s.mu.Lock();defer s.mu.Unlock()
 if expected!=""&&!validSnapshotID(expected){return RecoveryState{},ErrInvalidChatSnapshot}
 if len(chat)>MaxStoredChatBytes{return RecoveryState{},ErrInvalidChatSnapshot}
 v,e:=strictValue(chat,MaxStoredChatBytes);if e!=nil||(v!=nil&&validateStoredChat(v)!=nil){return RecoveryState{},ErrInvalidChatSnapshot}
 if e=s.directory(true);e!=nil{return RecoveryState{},e}
 unlock,e:=lockRecoveryFile(filepath.Join(s.root,".recovery-lock"));if e!=nil{return RecoveryState{},e};defer unlock()
 current,slot,e:=s.recoveryCurrent();if e!=nil{return RecoveryState{},e}
 if current.Revision!=expected{return RecoveryState{},ErrRecoveryConflict}
 var random [16]byte;if _,e=rand.Read(random[:]);e!=nil{return RecoveryState{},e}
 rev:=hex.EncodeToString(random[:])
 next:=recoveryRecord{Schema:"nexus-chat-recovery-v1",Revision:rev,Previous:expected,Chat:chat}
 raw,e:=json.Marshal(next);if e!=nil||len(raw)>recoveryLimit{return RecoveryState{},ErrInvalidChatSnapshot}
 target:=recoverySlot(s.root,0);if slot==0{target=recoverySlot(s.root,1)}
 f,e:=os.CreateTemp(s.root,".recovery-write-");if e!=nil{return RecoveryState{},e}
 defer os.Remove(f.Name());defer f.Close()
 if _,e=f.Write(raw);e!=nil{return RecoveryState{},e}
 if e=f.Sync();e!=nil{return RecoveryState{},e}
 if e=f.Close();e!=nil{return RecoveryState{},e}
 if info,err:=os.Lstat(target);err==nil{
  if !info.Mode().IsRegular(){return RecoveryState{},ErrInvalidChatSnapshot}
  if e=os.Remove(target);e!=nil{return RecoveryState{},e}
 }else if !os.IsNotExist(err){return RecoveryState{},err}
 if e=os.Rename(f.Name(),target);e!=nil{return RecoveryState{},e}
 // A tombstone wins over the previous record; then remove the older copy
 // where possible. If removal fails the valid tombstone still takes precedence.
 if v==nil&&slot>=0{_ = os.Remove(recoverySlot(s.root,slot))}
 return RecoveryState{Revision:rev,Chat:chat},nil
}
func parseRecoveryRequest(raw []byte)(string,json.RawMessage,error){
 v,e:=strictValue(raw,recoveryLimit);if e!=nil{return "",nil,ErrInvalidChatSnapshot}
 m,ok:=object(v,"revision","chat");if !ok{return "",nil,ErrInvalidChatSnapshot}
 rev,ok:=m["revision"].(string);if !ok||rev!=""&&!validSnapshotID(rev){return "",nil,ErrInvalidChatSnapshot}
 if m["chat"]!=nil&&validateStoredChat(m["chat"])!=nil{return "",nil,ErrInvalidChatSnapshot}
 var body struct{Chat json.RawMessage}
 if e=json.Unmarshal(raw,&body);e!=nil||len(body.Chat)>MaxStoredChatBytes{return "",nil,ErrInvalidChatSnapshot}
 return rev,body.Chat,nil
}
