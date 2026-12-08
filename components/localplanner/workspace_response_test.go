package localplanner

import (
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "testing"
)

type checkingWorkspaceWriter struct{
 *httptest.ResponseRecorder
 check func()
}
func(w checkingWorkspaceWriter)WriteHeader(code int){w.check();w.ResponseRecorder.WriteHeader(code)}
func(w checkingWorkspaceWriter)Write(p []byte)(int,error){w.check();return w.ResponseRecorder.Write(p)}
type checkingWorkspaceJSON struct{check func(); fail bool}
func(v checkingWorkspaceJSON)MarshalJSON()([]byte,error){v.check();if v.fail{return nil,errors.New("private fixture")};return []byte(`{"ok":true}`),nil}

func TestWorkspaceResponseSlotOrdering(t *testing.T){
 for _,code:=range []int{200,400,409,422,502,503}{t.Run(http.StatusText(code),func(t *testing.T){
  ch:=make(chan struct{},1);var slot,other workspaceSlot
  if !slot.acquire(ch){t.Fatal("acquire failed")};defer slot.release()
  if other.acquire(ch){t.Fatal("concurrent computation accepted")}
  rec:=httptest.NewRecorder()
  writer:=checkingWorkspaceWriter{rec,func(){if len(ch)!=0{t.Fatal("slot retained during response")}}}
  sendWorkspaceJSON(writer,code,checkingWorkspaceJSON{check:func(){if len(ch)!=1{t.Fatal("released before serialization")}}},&slot)
  if rec.Code!=code||rec.Body.String()!="{\"ok\":true}\n"{t.Fatal(rec.Code,rec.Body.String())}
  if !other.acquire(ch){t.Fatal("next request rejected")};defer other.release()
  slot.release();if len(ch)!=1{t.Fatal("old request released new owner's slot")}
 })}
}
func TestWorkspaceResponseEncodingFailure(t *testing.T){
 ch:=make(chan struct{},1);var slot workspaceSlot;slot.acquire(ch);defer slot.release()
 rec:=httptest.NewRecorder();writer:=checkingWorkspaceWriter{rec,func(){if len(ch)!=0{t.Fatal("slot retained")}}}
 sendWorkspaceJSON(writer,200,checkingWorkspaceJSON{check:func(){if len(ch)!=1{t.Fatal("slot released too early")}},fail:true},&slot)
 if rec.Code!=500||rec.Body.String()!="{\"error\":\"Response encoding failed\"}\n"||!json.Valid(rec.Body.Bytes()){t.Fatal(rec.Code,rec.Body.String())}
}
func TestWorkspaceResponseWithoutSlot(t *testing.T){
 ch:=make(chan struct{},1);var owner,other workspaceSlot;owner.acquire(ch);defer owner.release()
 rec:=httptest.NewRecorder();sendWorkspaceJSON(rec,429,map[string]string{"error":"busy"},&other)
 if rec.Code!=429||len(ch)!=1{t.Fatal("busy response released active request")}
}
