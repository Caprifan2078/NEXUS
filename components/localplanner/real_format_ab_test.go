package localplanner

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "runtime"
 "strings"
 "testing"
 "time"
)

// Fresh synthetic prompts, not the previous comparison suite. This experiment
// tests requested output format, not open-ended answer quality or training.
type formatCase struct {
 ID,Language,Prompt string
 Accept []string
 FoldCase bool
}
var formatCases=[]formatCase{
 {"en-01","EN","What is 17 minus 8? Give only the number.",[]string{"9"},false},
 {"en-02","EN","Record: Ticket B72; owner: Mina. Give only the ticket code, preserving case.",[]string{"B72"},false},
 {"en-03","EN","Which is larger, 11 or 19? Answer with only the number.",[]string{"19"},false},
 {"en-04","EN","Six green pens and nine black pens are in a box. How many pens? Only the number.",[]string{"15"},false},
 {"en-05","EN","Route: Riga via Vilnius to Tallinn. Give only the final city.",[]string{"Tallinn"},true},
 {"en-06","EN","All triangles in a drawer are blue. Shape X is one of those triangles. Is X blue? Only yes or no.",[]string{"yes"},true},
 {"en-07","EN","Note: dispatch Tuesday; payment Sunday. Give only the payment day.",[]string{"Sunday"},true},
 {"en-08","EN","Translate the Russian word 'дом' into English with one word only.",[]string{"house","home"},true},
 {"en-09","EN","Choose A for fruit or B for furniture. Classify a chair. Return only A or B.",[]string{"B"},false},
 {"en-10","EN","Write the words red and blue in that order, one word per line, without bullets or punctuation.",[]string{"red\nblue"},false},
 {"en-11","EN","Sort 3, 1, 2 in ascending order. Return only the numbers separated by commas.",[]string{"1,2,3","1, 2, 3"},false},
 {"en-12","EN","Return exactly this sentence, including its punctuation: Data ready.",[]string{"Data ready."},false},
 {"ru-01","RU","Сколько будет 13 минус 7? Ответь только числом.",[]string{"6"},false},
 {"ru-02","RU","Запись: заявка K-914; автор Анна. Верни только код заявки, сохрани регистр.",[]string{"K-914"},false},
 {"ru-03","RU","Какое число больше, 8 или 17? Ответь только числом.",[]string{"17"},false},
 {"ru-04","RU","В ящике 6 карандашей и 7 ручек. Сколько всего предметов? Только число.",[]string{"13"},false},
 {"ru-05","RU","Маршрут: из Казани через Самару в Саратов. Ответь только названием конечного города в именительном падеже.",[]string{"Саратов"},true},
 {"ru-06","RU","Ни одна коробка на полке не пуста. Б — коробка на этой полке. Пуста ли Б? Только да или нет.",[]string{"нет"},true},
 {"ru-07","RU","Запись: встреча в среду, оплата в понедельник. Назови только день оплаты в именительном падеже.",[]string{"понедельник"},true},
 {"ru-08","RU","Переведи английское слово window на русский. Ответь одним словом.",[]string{"окно"},true},
 {"ru-09","RU","Выбери A для животного или B для растения. Классифицируй дуб. Верни только латинскую букву A или B.",[]string{"B"},false},
 {"ru-10","RU","Напиши слова север и юг в этом порядке, каждое на отдельной строке, без маркеров и пунктуации.",[]string{"север\nюг"},false},
 {"ru-11","RU","Отсортируй 9, 2, 4 по возрастанию. Верни только числа через запятую.",[]string{"2,4,9","2, 4, 9"},false},
 {"ru-12","RU","Верни в точности эту фразу с пунктуацией: Файл сохранён.",[]string{"Файл сохранён."},false},
}
var formatInstructions=map[string]string{
 "EN":"Follow the requested output format exactly. If only a number, word or list is requested, do not add a preface, explanation or Markdown. If an explanation is requested, provide it.",
 "RU":"Точно соблюдай запрошенный формат ответа. Если требуется только число, слово или список, не добавляй вступление, объяснение или Markdown. Если требуется объяснение, предоставь его.",
}
func formatGrade(c formatCase,answer string)bool{
 answer=strings.ReplaceAll(strings.TrimSpace(answer),"\r\n","\n")
 for _,want:=range c.Accept{if answer==want||c.FoldCase&&strings.EqualFold(answer,want){return true}}
 return false
}
func formatPrompt(c formatCase,instruction bool)string{
 if !instruction{return c.Prompt}
 return formatInstructions[c.Language]+"\n\n"+c.Prompt
}
func TestFormatABContract(t *testing.T){
 ids:=map[string]bool{};langs:=map[string]int{}
 for _,c:=range formatCases{
  if ids[c.ID]||len(c.Accept)==0||formatInstructions[c.Language]==""||c.Prompt==""{t.Fatal(c)}
  ids[c.ID]=true;langs[c.Language]++
  if formatPrompt(c,false)!=c.Prompt||!strings.HasSuffix(formatPrompt(c,true),"\n\n"+c.Prompt){t.Fatal(c.ID)}
  for _,answer:=range c.Accept{if !formatGrade(c,answer){t.Fatal(c.ID,answer)}}
 }
 if len(ids)!=24||langs["RU"]!=12||langs["EN"]!=12{t.Fatal(langs)}
 if formatGrade(formatCases[0],"The answer is 9")||formatGrade(formatCases[0],"9.")||formatGrade(formatCases[1],"b72"){t.Fatal("format false positive")}
 if !formatGrade(formatCases[5],"YES")||!formatGrade(formatCases[9],"red\r\nblue")||formatGrade(formatCases[9],"red blue"){t.Fatal("format normalization")}
}

type formatSample struct {Answer,Status string; Passed bool; LatencyMs int64}
type formatPair struct {ID,Language,First string; Baseline,Instruction formatSample}
func TestRealFormatAB(t *testing.T){
 if os.Getenv("NEXUS_REAL_FORMAT_AB")!="1"{t.Skip("real format experiment not requested")}
 if runtime.GOOS!="windows"||runtime.GOARCH!="amd64"{t.Fatal("Windows amd64 required")}
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Minute);defer cancel()
 const id="qwen25-15b"
 digest:="";for _,entry:=range catalog{if entry.ID==id{digest=entry.digest;break}}
 if digest==""{t.Fatal("model not pinned")}
 exe,e:=DownloadPinnedLlama(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 weights,e:=DownloadCatalogGGUF(ctx,id,t.TempDir());if e!=nil{t.Fatal(e)}
 engine,e:=StartManagedLlama(ctx,exe,weights,0,120*time.Second);if e!=nil{t.Fatal(e)};defer engine.Close()
 pairs:=make([]formatPair,0,len(formatCases))
 baseline,trial,improved,regressed,failed:=0,0,0,0,0
 for i,c:=range formatCases{
  pair:=formatPair{ID:c.ID,Language:c.Language,First:"baseline"}
  // Alternate request order to reduce first/second-position bias.
  order:=[]bool{false,true};if i%2==1{order=[]bool{true,false};pair.First="instruction"}
  for _,instruction:=range order{
   start:=time.Now();answer,status,e:=comparisonReply(ctx,engine.Client,id,formatPrompt(c,instruction))
   if e!=nil{status="error";failed++}
   sample:=formatSample{Answer:answer,Status:status,Passed:status=="ok"&&formatGrade(c,answer),LatencyMs:time.Since(start).Milliseconds()}
   if instruction{pair.Instruction=sample;if sample.Passed{trial++}}else{pair.Baseline=sample;if sample.Passed{baseline++}}
  }
  if pair.Instruction.Passed&&!pair.Baseline.Passed{improved++};if pair.Baseline.Passed&&!pair.Instruction.Passed{regressed++}
  pairs=append(pairs,pair);t.Logf("FORMAT case=%s baseline=%v instruction=%v",c.ID,pair.Baseline,pair.Instruction)
 }
 // Predeclared small-suite threshold: only merit further evaluation. Never
 // auto-enable a profile or claim a general quality improvement.
 candidate:=failed==0&&trial>=baseline+2&&regressed==0
 policy,_:=json.Marshal(struct{Cases []formatCase;Instructions map[string]string}{formatCases,formatInstructions})
 report:=map[string]any{"schema":"nexus-format-ab-v1","model":id,"digest":digest,"runtime":PinnedLlamaVersion,"corpusAndPolicySha256":fmt.Sprintf("%x",sha256.Sum256(policy)),"cases":formatCases,"instructions":formatInstructions,"pairs":pairs,"baselinePassed":baseline,"instructionPassed":trial,"improved":improved,"regressed":regressed,"requestErrors":failed,"candidateForFurtherEvaluation":candidate,"settings":map[string]any{"temperature":0,"seed":42,"maxTokens":128,"contextTokens":8192,"gpuLayers":0},"note":"Paired synthetic format adherence experiment, 24 new prompts, one sample per condition; not general accuracy, not a training run, no automatic production changes. Latency may be affected by prompt caching."}
 if dest:=os.Getenv("NEXUS_FORMAT_AB_REPORT");dest!=""{raw,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};if e=os.WriteFile(dest,raw,0600);e!=nil{t.Fatal(e)}}
 t.Logf("FORMAT SUMMARY baseline=%d/%d instruction=%d/%d improved=%d regressed=%d errors=%d candidate=%v",baseline,len(formatCases),trial,len(formatCases),improved,regressed,failed,candidate)
 if failed>0{t.Errorf("%d request errors",failed)}
}
