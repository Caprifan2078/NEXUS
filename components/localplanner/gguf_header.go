package localplanner

import (
 "encoding/binary"
 "errors"
 "io"
 "os"
)

// Fixed header only, based on the upstream GGUF specification.
// Never allocate from metadata or tensor counts; the engine validates the rest.
// Little endian v2/v3 only, as used by the supported Windows/Linux runtimes.
type ggufHeader struct{size int64;version uint32;tensors,metadata uint64}
func readGGUFHeader(path string)(ggufHeader,error){
 f,e:=os.Open(path);if e!=nil{return ggufHeader{},errors.New("cannot open GGUF")};defer f.Close()
 stat,e:=f.Stat();if e!=nil||!stat.Mode().IsRegular()||stat.Size()<24{return ggufHeader{},errors.New("truncated GGUF header")}
 var raw [24]byte
 if _,e=io.ReadFull(f,raw[:]);e!=nil||string(raw[:4])!="GGUF"{return ggufHeader{},errors.New("invalid GGUF signature")}
 h:=ggufHeader{size:stat.Size(),version:binary.LittleEndian.Uint32(raw[4:8]),tensors:binary.LittleEndian.Uint64(raw[8:16]),metadata:binary.LittleEndian.Uint64(raw[16:24])}
 if h.version!=2&&h.version!=3{return ggufHeader{},errors.New("unsupported GGUF version or byte order")}
 // Even an empty-name, zero-dimensional tensor record needs 24 bytes;
 // metadata has an 8-byte key length, 4-byte type, and at least one value byte.
 remaining:=uint64(stat.Size()-24)
 if h.tensors==0||h.tensors>remaining/24{return ggufHeader{},errors.New("invalid GGUF tensor count or truncated file")}
 remaining-=h.tensors*24
 if h.metadata>remaining/13{return ggufHeader{},errors.New("invalid GGUF metadata count or truncated file")}
 return h,nil
}
