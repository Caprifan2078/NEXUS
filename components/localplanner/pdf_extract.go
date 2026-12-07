package localplanner

import (
 "bytes"
 "context"
 "errors"
 "os"
 "os/exec"
 "runtime"
 "path/filepath"
 "strings"
 "time"
 "unicode/utf8"
)

const MaxPDFBytes = 8 << 20
const MaxPDFText = 512 << 10

// PDFExtractor is optional. Resolve only a trusted executable from the user's
// configured PATH; never download, invoke a shell or accept a document path.
type PDFExtractor struct { path string }

func FindPDFExtractor() *PDFExtractor {
 path,err:=exec.LookPath("pdftotext")
 if err!=nil||!filepath.IsAbs(path){return nil}
 return &PDFExtractor{path:path}
}

type boundedPDFOutput struct { buf bytes.Buffer; limit int }
func (w *boundedPDFOutput) Write(p []byte)(int,error){
 if len(p)>w.limit-w.buf.Len(){return 0,errors.New("PDF output limit")}
 return w.buf.Write(p)
}

// Extract handles only the first 100 pages; no password guessing or OCR.
// Use stdin on Unix; on Windows use a private temporary input file because
// some Windows Poppler builds do not support piped PDF input.
func (p *PDFExtractor) Extract(ctx context.Context,data []byte)(string,error){
 if p==nil||len(data)<5||len(data)>MaxPDFBytes||!bytes.HasPrefix(data,[]byte("%PDF-")){return "",errors.New("invalid PDF")}
 ctx,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 input:="-"
 if runtime.GOOS=="windows"{
  dir,err:=os.MkdirTemp("","nexus-pdf-");if err!=nil{return "",errors.New("PDF temporary directory unavailable")}
  defer os.RemoveAll(dir)
  input=filepath.Join(dir,"input.pdf")
  if err=os.WriteFile(input,data,0600);err!=nil{return "",errors.New("PDF temporary input unavailable")}
 }
 cmd:=exec.CommandContext(ctx,p.path,"-f","1","-l","100","-enc","UTF-8","-eol","unix",input,"-")
 if input=="-"{cmd.Stdin=bytes.NewReader(data)}
 out,stderr:=&boundedPDFOutput{limit:MaxPDFText},&boundedPDFOutput{limit:64<<10}
 cmd.Stdout=out;cmd.Stderr=stderr;cmd.WaitDelay=2*time.Second
 if err:=cmd.Run();err!=nil||ctx.Err()!=nil{return "",errors.New("PDF extraction failed")}
 // Do not claim a complete result after Poppler reports a parsing error.
 if strings.Contains(stderr.buf.String(),"Syntax Error"){return "",errors.New("PDF syntax error")}
 raw:=out.buf.Bytes()
 if !utf8.Valid(raw)||bytes.Contains(raw,[]byte{0}){return "",errors.New("invalid extracted text")}
 return string(raw),nil
}
