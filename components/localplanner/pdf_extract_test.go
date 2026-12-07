package localplanner

import (
 "bytes"
 "context"
 "fmt"
 "strings"
 "testing"
)

func samplePDF() []byte {
 var b bytes.Buffer
 b.WriteString("%PDF-1.4\n")
 objects:=[]string{
  "<< /Type /Catalog /Pages 2 0 R >>",
  "<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
  "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Resources << /Font << /F1 5 0 R >> >> /Contents 6 0 R >>",
  "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Resources << /Font << /F1 5 0 R >> >> /Contents 7 0 R >>",
  "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
 }
 for _,s:=range []string{"BT /F1 12 Tf 20 250 Td (NEXUS first page) Tj ET\n","BT /F1 12 Tf 20 250 Td (Second page) Tj ET\n"}{objects=append(objects,fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream",len(s),s))}
 offsets:=[]int{0}
 for i,s:=range objects{offsets=append(offsets,b.Len());fmt.Fprintf(&b,"%d 0 obj\n%s\nendobj\n",i+1,s)}
 start:=b.Len();fmt.Fprintf(&b,"xref\n0 %d\n0000000000 65535 f \n",len(offsets))
 for _,n:=range offsets[1:]{fmt.Fprintf(&b,"%010d 00000 n \n",n)}
 fmt.Fprintf(&b,"trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",len(offsets),start)
 return b.Bytes()
}
func TestPDFExtraction(t *testing.T){
 p:=FindPDFExtractor()
 if p==nil{t.Skip("optional Poppler dependency not installed")}
 result,err:=p.Extract(context.Background(),samplePDF())
 if err!=nil||!strings.Contains(result,"NEXUS first page")||!strings.Contains(result,"Second page")||strings.Count(result,"\f")!=2{t.Fatalf("result %q error %v",result,err)}
 for _,input:=range [][]byte{[]byte("not pdf"),[]byte("%PDF-1.4\nbroken"),make([]byte,MaxPDFBytes+1)}{
  if _,err=p.Extract(context.Background(),input);err==nil{t.Fatal("accepted invalid PDF")}
 }
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,err=p.Extract(ctx,samplePDF());err==nil{t.Fatal("accepted cancelled request")}
}
func TestBoundedPDFOutput(t *testing.T){
 w:=&boundedPDFOutput{limit:4}
 if n,e:=w.Write([]byte("abcd"));n!=4||e!=nil{t.Fatal(n,e)}
 if n,e:=w.Write([]byte("x"));n!=0||e==nil||w.buf.Len()!=4{t.Fatal(n,e)}
}
