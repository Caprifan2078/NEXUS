package localplanner

import (
 "strings"
 "testing"
)

func TestCatalogEvidence(t *testing.T){
 for _,tt:=range []struct{id,digest,version string;available uint64;known,warn,shown bool}{
  {"qwen25-05b",catalogEvidenceByID["qwen25-05b"].digest,"b12894",625496064,true,false,true},
  {"qwen25-15b",catalogEvidenceByID["qwen25-15b"].digest,"b12894",1950253055,true,true,true},
  {"qwen3-4b",catalogEvidenceByID["qwen3-4b"].digest,"b12894",4<<30,true,true,true},
  {"qwen3-4b",catalogEvidenceByID["qwen3-4b"].digest,"b12894",0,false,false,true},
  {"qwen3-4b",catalogEvidenceByID["qwen3-4b"].digest,"b12894",0,true,true,true},
  {"qwen3-4b","bad","b12894",0,true,false,false},
  {"qwen3-4b",catalogEvidenceByID["qwen3-4b"].digest,"new",0,true,false,false},
  {"unknown","bad","b12894",0,true,false,false},
 }{
  got:=catalogEvidenceNote(tt.id,tt.digest,tt.version,tt.available,tt.known)
  if (got!="")!=tt.shown||strings.Contains(got,"ВНИМАНИЕ")!=tt.warn{t.Fatal(tt,got)}
  if tt.shown&&(!strings.Contains(got,"исторический замер")||!strings.Contains(got,catalogEvidenceRun)){t.Fatal(got)}
 }
}

func TestCatalogEvidenceMeasuredValues(t *testing.T){
 for _,tt:=range []struct{id,peak,rate,score string}{
  {"qwen25-05b","0.58","31.3","7/16"},
  {"qwen25-15b","1.82","22.8","14/16"},
  {"qwen3-4b","5.30","9.0","14/16"},
 }{
  got:=catalogEvidenceNote(tt.id,catalogEvidenceByID[tt.id].digest,catalogEvidenceRuntime,0,false)
  for _,want:=range []string{tt.peak,tt.rate,tt.score}{if !strings.Contains(got,want){t.Fatal(tt,got)}}
 }
}

func TestCatalogEvidenceIntegration(t *testing.T){
 if PinnedLlamaVersion!=catalogEvidenceRuntime{t.Skip("historical reference belongs to a different runtime")}
 models:=CatalogModels()
 if len(models)!=len(catalog){t.Fatal("catalog shape changed",len(models),len(catalog))}
 for i,entry:=range catalog{
  if models[i].ID!=entry.ID{t.Fatal("catalog order changed",models[i].ID,entry.ID)}
  evidence,exists:=catalogEvidenceByID[entry.ID]
  if !exists||entry.digest!=evidence.digest{continue}
  note:=catalogEvidenceNote(entry.ID,entry.digest,PinnedLlamaVersion,0,false)
  if !strings.Contains(models[i].MemoryNote,note){t.Fatal("missing historical reference",entry.ID)}
  if strings.Contains(entry.MemoryNote,catalogEvidenceRun){t.Fatal("catalog source mutated",entry.ID)}
 }
}
