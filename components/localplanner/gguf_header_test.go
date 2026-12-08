package localplanner

import(
 "encoding/binary"
 "os"
 "path/filepath"
 "testing"
)
func fixtureGGUF(marker string)[]byte{
 raw:=make([]byte,128);copy(raw,[]byte("GGUF"));binary.LittleEndian.PutUint32(raw[4:8],3);binary.LittleEndian.PutUint64(raw[8:16],1);copy(raw[64:],marker);return raw
}
func TestGGUFHeader(t *testing.T){
 dir:=t.TempDir();path:=filepath.Join(dir,"model.gguf")
 for _,mode:=range []string{"v2","v3","truncated","magic","version","big endian","zero tensors","huge tensors","huge metadata","combined overflow"}{
  t.Run(mode,func(t *testing.T){
   raw:=fixtureGGUF("")
   switch mode{
   case "v2":binary.LittleEndian.PutUint32(raw[4:8],2)
   case "truncated":raw=raw[:12]
   case "magic":raw[0]='X'
   case "version":binary.LittleEndian.PutUint32(raw[4:8],4)
   case "big endian":binary.BigEndian.PutUint32(raw[4:8],3)
   case "zero tensors":binary.LittleEndian.PutUint64(raw[8:16],0)
   case "huge tensors":binary.LittleEndian.PutUint64(raw[8:16],^uint64(0))
   case "huge metadata":binary.LittleEndian.PutUint64(raw[16:24],^uint64(0))
   case "combined overflow":binary.LittleEndian.PutUint64(raw[8:16],4);binary.LittleEndian.PutUint64(raw[16:24],1)
   }
   if e:=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}
   h,e:=readGGUFHeader(path);ok:=mode=="v2"||mode=="v3"
   if (e==nil)!=ok{t.Fatalf("%s: %v",mode,e)}
   if ok&&(h.size!=128||h.tensors!=1||h.metadata!=0){t.Fatal(h)}
  })
 }
}
