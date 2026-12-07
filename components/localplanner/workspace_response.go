package localplanner

import (
 "encoding/json"
 "net/http"
)

// A request owns at most one slot. Release is idempotent and is always
// deferred as a fallback for early returns and panics.
type workspaceSlot struct{ held chan struct{} }
func(s *workspaceSlot) acquire(ch chan struct{})bool{
 if s.held!=nil{return false}
 select{case ch<-struct{}{}:s.held=ch;return true;default:return false}
}
func(s *workspaceSlot) release(){
 if s.held!=nil{<-s.held;s.held=nil}
}

type workspaceJSONWriter struct{
 w http.ResponseWriter
 status int
 slot *workspaceSlot
 started bool
}
func(w *workspaceJSONWriter)Write(p []byte)(int,error){
 // Encoder has completed serialization before calling Write. The client
 // must not see the response while the completed request still owns a slot.
 w.slot.release()
 w.started=true
 w.w.WriteHeader(w.status)
 return w.w.Write(p)
}
func sendWorkspaceJSON(w http.ResponseWriter,status int,v any,slot *workspaceSlot){
 w.Header().Set("Content-Type","application/json; charset=utf-8")
 out:=&workspaceJSONWriter{w:w,status:status,slot:slot}
 if e:=json.NewEncoder(out).Encode(v);e!=nil&&!out.started{
  // Serialization failed before anything was sent. Never return an empty
  // successful response, and do not expose internal data or errors.
  out.status=http.StatusInternalServerError
  _,_=out.Write([]byte("{\"error\":\"Response encoding failed\"}\n"))
 }
}
