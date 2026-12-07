package localplanner

import (
 "bytes"
 "image"
 "image/png"
 "testing"
)
func TestOCRValidation(t *testing.T){
 var b bytes.Buffer
 if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,32,32)));e!=nil{t.Fatal(e)}
 if e:=validateOCRImage(b.Bytes());e!=nil{t.Fatal(e)}
 if e:=validateOCRImage([]byte("not an image"));e==nil{t.Fatal("accepted invalid input")}
 b.Reset();if e:=png.Encode(&b,image.NewRGBA(image.Rect(0,0,8193,1)));e!=nil{t.Fatal(e)}
 if e:=validateOCRImage(b.Bytes());e==nil{t.Fatal("accepted oversized input")}
 o:=&OCRExtractor{langs:map[string]bool{"eng":true}}
 if !o.Supports("eng")||o.Supports("rus")||o.Supports("rus+eng")||o.Supports("eng --psm 0"){t.Fatal("invalid language validation")}
}
