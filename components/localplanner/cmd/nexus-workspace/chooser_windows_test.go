package main
import("testing";"unsafe")
func TestOpenFileNameLayout(t *testing.T){
 want:=uintptr(88);if unsafe.Sizeof(uintptr(0))==8{want=152}
 if size:=unsafe.Sizeof(openFileNameW{});size!=want{t.Fatalf("OPENFILENAMEW size %d want %d",size,want)}
}
