package localplanner

import (
 "bytes"
 "context"
 "errors"
 "image"
 _ "image/jpeg"
 _ "image/png"
 "os/exec"
 "path/filepath"
 "strings"
 "time"
 "unicode/utf8"
)

const MaxOCRBytes = 8 << 20
const MaxOCRText = 512 << 10
type OCRExtractor struct{path string;langs map[string]bool}

func FindOCRExtractor()*OCRExtractor{
 path,e:=exec.LookPath("tesseract");if e!=nil||!filepath.IsAbs(path){return nil}
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,path,"--list-langs")
 out,errout:=&boundedPDFOutput{limit:64<<10},&boundedPDFOutput{limit:64<<10}
 cmd.Stdout=out;cmd.Stderr=errout;cmd.WaitDelay=2*time.Second
 if e=cmd.Run();e!=nil{return nil}
 langs:=map[string]bool{}
 for _,line:=range strings.Fields(out.buf.String()){if line=="rus"||line=="eng"{langs[line]=true}}
 if len(langs)==0{return nil}
 return &OCRExtractor{path:path,langs:langs}
}
func(o *OCRExtractor)Supports(lang string)bool{
 if o==nil{return false}
 switch lang{case "eng","rus":return o.langs[lang];case "rus+eng":return o.langs["rus"]&&o.langs["eng"]}
 return false
}
func validateOCRImage(data []byte)error{
 if len(data)<8||len(data)>MaxOCRBytes{return errors.New("image size limit")}
 c,format,e:=image.DecodeConfig(bytes.NewReader(data))
 if e!=nil||(format!="png"&&format!="jpeg")||c.Width<1||c.Height<1||c.Width>8192||c.Height>8192||int64(c.Width)*int64(c.Height)>16000000{return errors.New("invalid or oversized raster image")}
 return nil
}
func(o *OCRExtractor)Extract(ctx context.Context,data []byte,lang string)(string,error){
 if !o.Supports(lang){return "",errors.New("unsupported OCR language")}
 if e:=validateOCRImage(data);e!=nil{return "",e}
 ctx,cancel:=context.WithTimeout(ctx,60*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,o.path,"stdin","stdout","-l",lang,"--psm","6")
 cmd.Stdin=bytes.NewReader(data)
 out,stderr:=&boundedPDFOutput{limit:MaxOCRText},&boundedPDFOutput{limit:64<<10}
 cmd.Stdout=out;cmd.Stderr=stderr;cmd.WaitDelay=2*time.Second
 if e:=cmd.Run();e!=nil||ctx.Err()!=nil{return "",errors.New("OCR failed")}
 raw:=out.buf.Bytes()
 if !utf8.Valid(raw)||bytes.Contains(raw,[]byte{0}){return "",errors.New("invalid OCR text")}
 return string(raw),nil
}
