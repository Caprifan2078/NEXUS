package localplanner

import (
 "encoding/json"
 "fmt"
 "reflect"
 "testing"
)

func TestAllEvidenceSelectionMasks(t *testing.T){
 // Exhaust all 3^3 possible source values and 8 source selection masks.
 codes:=[]string{"AB-123","CD-456","EF-789"};n:=0
 for _,a:=range codes{for _,b:=range codes{for _,c:=range codes{for mask:=0;mask<8;mask++{
  sc:=extractionCase{Sources:[]string{a,b,c},Expected:map[string]extractionValue{"value":{}}}
  flags:=map[string]bool{}; selected:=[]int{};distinct:=map[string]bool{}
  for i,s:=range sc.Sources{yes:=mask&(1<<i)!=0;flags[fmt.Sprintf("s%d",i+1)]=yes;if yes{selected=append(selected,i+1);distinct[s]=true}}
  raw,_:=json.Marshal(map[string]any{"value":flags});got,chosen,ok:=resolveSelection(string(raw),sc)
  want:=extractionValue{"NO_DATA",0};if len(distinct)==1{want=extractionValue{sc.Sources[selected[0]-1],selected[0]}}
  if !ok||got["value"]!=want||!reflect.DeepEqual(chosen["value"],selected){t.Fatal(sc.Sources,mask,got,chosen,want)};n++
 }}}}
 t.Logf("exhaustive masks: %d",n)
}
