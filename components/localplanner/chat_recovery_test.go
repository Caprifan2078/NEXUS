//go:build linux || windows
package localplanner
import("encoding/json";"errors";"os";"path/filepath";"strings";"testing")
func TestRecoveryLifecycle(t *testing.T){
 root:=filepath.Join(t.TempDir(),"chats");store:=NewChatStore(root)
 initial,e:=store.Recovery();if e!=nil||initial.Revision!=""||initial.Chat!=nil{t.Fatal(initial,e)}
 if _,e=os.Stat(root);!os.IsNotExist(e){t.Fatal("read created directory")}
 first,e:=store.SetRecovery("",json.RawMessage(storedFixture));if e!=nil{t.Fatal(e)}
 secondRaw:=strings.Replace(storedFixture,"черновик","новый черновик",1)
 second,e:=NewChatStore(root).SetRecovery(first.Revision,json.RawMessage(secondRaw));if e!=nil{t.Fatal(e)}
 if _,e=store.SetRecovery(first.Revision,json.RawMessage(storedFixture));!errors.Is(e,ErrRecoveryConflict){t.Fatal("stale writer accepted",e)}
 loaded,e:=NewChatStore(root).Recovery();if e!=nil||loaded.Revision!=second.Revision||string(loaded.Chat)!=secondRaw{t.Fatal(loaded,e)}
 if _,e=store.SetRecovery(second.Revision,json.RawMessage("{}"));e==nil{t.Fatal("invalid snapshot accepted")}
 release,e:=lockRecoveryFile(filepath.Join(root,".recovery-lock"));if e!=nil{t.Fatal(e)}
 _,e=NewChatStore(root).SetRecovery(second.Revision,json.RawMessage(storedFixture));release()
 if e==nil{t.Fatal("competing writer accepted")}
 if e=os.WriteFile(recoverySlot(root,1),[]byte("torn record"),0600);e!=nil{t.Fatal(e)}
 loaded,e=NewChatStore(root).Recovery();if e!=nil||loaded.Revision!=first.Revision{t.Fatal("previous slot not recoverable",loaded,e)}
 cleared,e:=store.SetRecovery(first.Revision,json.RawMessage("null"));if e!=nil{t.Fatal(e)}
 loaded,e=NewChatStore(root).Recovery();if e!=nil||loaded.Revision!=cleared.Revision||string(loaded.Chat)!="null"{t.Fatal("forgotten record reappeared",loaded,e)}
 items,e:=store.List();if e!=nil||len(items)!=0{t.Fatal("recovery leaked into manual snapshots",items,e)}
}
