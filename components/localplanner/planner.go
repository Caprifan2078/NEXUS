// Package localplanner generates data-only audit plans through loopback Ollama.
// It never reads user files, executes tools, or downloads models.
package localplanner

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "regexp"
 "strconv"
 "strings"
 "time"
 "unicode/utf16"
 "unicode/utf8"
)

const Schema = "nexus-audit-plan-v1"
const MaxTask = 8192
const maxReply = 256 << 10
var ErrUnsupported = errors.New("model returned an explicit empty plan")
var namePattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,127}$")
var tools = []string{"duplicates", "integrity", "search"}

type Step struct {
 Tool string
 Query string
 CaseSensitive bool
}
func (s Step) MarshalJSON() ([]byte,error) {
 if s.Tool == "search" {
  return json.Marshal(map[string]any{"tool":s.Tool,"query":s.Query,"caseSensitive":s.CaseSensitive})
 }
 return json.Marshal(map[string]any{"tool":s.Tool})
}
type Plan struct {
 Schema string `json:"schema"`
 Steps []Step `json:"steps"`
}

// strictValue rejects duplicate keys, trailing input and excessive nesting.
// Reject replacement runes conservatively, including lossy surrogate decoding.
func strictValue(raw []byte, limit int) (any,error) {
 if len(raw)>limit || !utf8.Valid(raw) { return nil,errors.New("invalid or oversized JSON") }
 d:=json.NewDecoder(bytes.NewReader(raw)); d.UseNumber()
 var parse func(int)(any,error)
 parse=func(depth int)(any,error){
  if depth>16{return nil,errors.New("JSON nesting limit")}
  tok,err:=d.Token();if err!=nil{return nil,err}
  switch v:=tok.(type){
  case json.Delim:
   switch v {
   case '{':
    out:=map[string]any{}
    for d.More(){
     k,e:=d.Token();if e!=nil{return nil,e}
     key,ok:=k.(string);if !ok||strings.ContainsRune(key,utf8.RuneError){return nil,errors.New("invalid JSON key")}
     if _,exists:=out[key];exists{return nil,errors.New("duplicate JSON key")}
     item,e:=parse(depth+1);if e!=nil{return nil,e};out[key]=item
    }
    end,e:=d.Token();if e!=nil||end!=json.Delim('}'){return nil,errors.New("invalid object ending")};return out,nil
   case '[':
    out:=[]any{}
    for d.More(){item,e:=parse(depth+1);if e!=nil{return nil,e};out=append(out,item)}
    end,e:=d.Token();if e!=nil||end!=json.Delim(']'){return nil,errors.New("invalid array ending")};return out,nil
   default:return nil,errors.New("unexpected delimiter")
   }
  case string:
   if strings.ContainsRune(v,utf8.RuneError){return nil,errors.New("invalid or unsupported Unicode")}
   return v,nil
  default:return v,nil
  }
 }
 value,err:=parse(0);if err!=nil{return nil,err}
 if _,err=d.Token();err!=io.EOF{return nil,errors.New("trailing JSON")}
 return value,nil
}
func object(v any,keys ...string)(map[string]any,bool){
 m,ok:=v.(map[string]any);if !ok||len(m)!=len(keys){return nil,false}
 for _,k:=range keys{if _,ok=m[k];!ok{return nil,false}}
 return m,true
}
func jsTrim(s string) string {
 return strings.Trim(s,"\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff")
}
func ParsePlan(raw []byte)(Plan,error){
 fail:=func()(Plan,error){return Plan{},errors.New("invalid audit plan")}
 value,err:=strictValue(raw,4096);if err!=nil{return Plan{},err}
 m,ok:=object(value,"schema","steps");if !ok||m["schema"]!=Schema{return fail()}
 steps,ok:=m["steps"].([]any);if !ok||len(steps)>3{return fail()}
 if len(steps)==0{return Plan{},ErrUnsupported}
 seen:=map[string]Step{}
 for _,v:=range steps{
  item,ok:=v.(map[string]any);if !ok{return fail()}
  tool,ok:=item["tool"].(string);if !ok{return fail()}
  if _,ok=seen[tool];ok{return fail()}
  step:=Step{Tool:tool}
  switch tool{
  case "duplicates","integrity":
   if _,ok=object(v,"tool");!ok{return fail()}
  case "search":
   if _,ok=object(v,"tool","query","caseSensitive");!ok{return fail()}
   q,valid:=item["query"].(string);cs,validCS:=item["caseSensitive"].(bool)
   if !valid||!validCS||jsTrim(q)==""||len(utf16.Encode([]rune(q)))>160||strings.ContainsAny(q,"\r\n\x00"){return fail()}
   step.Query=q;step.CaseSensitive=cs
  default:return fail()
  }
  seen[tool]=step
 }
 p:=Plan{Schema:Schema,Steps:[]Step{}}
 for _,tool:=range tools{if step,ok:=seen[tool];ok{p.Steps=append(p.Steps,step)}}
 return p,nil
}

type Client struct{
 base string
 http *http.Client
 apiKey string
}
func NewClient(port int, timeout time.Duration)(*Client,error){
 if port<1||port>65535||timeout<time.Second||timeout>600*time.Second{return nil,errors.New("invalid local connection settings")}
 addr:=net.JoinHostPort("127.0.0.1",strconv.Itoa(port))
 transport:=&http.Transport{Proxy:nil,DisableKeepAlives:true,DisableCompression:true,
  DialContext:(&net.Dialer{Timeout:timeout}).DialContext,MaxResponseHeaderBytes:32<<10}
 return &Client{base:"http://"+addr,http:&http.Client{Transport:transport,Timeout:timeout,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}},nil
}
func(c *Client)request(ctx context.Context,method,path string,body any)(map[string]any,error){
 var reader io.Reader
 if body!=nil{data,e:=json.Marshal(body);if e!=nil{return nil,e};reader=bytes.NewReader(data)}
 req,e:=http.NewRequestWithContext(ctx,method,c.base+path,reader);if e!=nil{return nil,e}
 req.Header.Set("Accept","application/json");if c.apiKey!=""{req.Header.Set("Authorization","Bearer "+c.apiKey)};if body!=nil{req.Header.Set("Content-Type","application/json")}
 res,e:=c.http.Do(req);if e!=nil{return nil,fmt.Errorf("local Ollama request: %w",e)};defer res.Body.Close()
 if res.StatusCode!=200{return nil,&localEngineHTTPError{status:res.StatusCode}}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,maxReply+1));if e!=nil{return nil,e}
 v,e:=strictValue(raw,maxReply);if e!=nil{return nil,e}
 out,ok:=v.(map[string]any);if !ok{return nil,errors.New("invalid Ollama response")};return out,nil
}
func validName(s string)bool{return namePattern.MatchString(s)&&!strings.Contains(strings.ToLower(s),"cloud")}
func remote(v any)bool{if v==nil{return false};s,ok:=v.(string);return !ok||s!=""}
func(c *Client)Models(ctx context.Context)([]string,error){
 inventory,e:=c.Inventory(ctx);if e!=nil{return nil,e}
 names:=make([]string,0,len(inventory))
 for _,model:=range inventory{names=append(names,model.Name)}
 return names,nil
}

const formatJSON = `{"type":"object","additionalProperties":false,"required":["schema","steps"],"properties":{"schema":{"const":"nexus-audit-plan-v1"},"steps":{"type":"array","minItems":0,"maxItems":3,"items":{"oneOf":[{"type":"object","additionalProperties":false,"required":["tool"],"properties":{"tool":{"enum":["duplicates","integrity"]}}},{"type":"object","additionalProperties":false,"required":["tool","query","caseSensitive"],"properties":{"tool":{"const":"search"},"query":{"type":"string","minLength":1,"maxLength":160},"caseSensitive":{"type":"boolean"}}}]}}}}`
const systemPrompt="Translate the user's task into a NEXUS read-only audit plan. Use duplicates for exact duplicate detection, integrity for SHA-256 manifest generation, search for literal text search. Include only explicitly requested operations. For unsupported, destructive, ambiguous or mixed supported/unsupported requests, return empty steps. Copy the entire literal search phrase verbatim from the task, excluding its surrounding quotation marks. Never invent a search phrase or add paths, commands or tools. Search is case-insensitive unless explicitly requested. Return JSON only. Do not execute anything. Schema: "+formatJSON
// Recognize only simple, whole-task quoted search commands. More complex tasks
// retain ordinary substring grounding, rather than guessing which quotation is meant.
var quotedSearch = regexp.MustCompile(`(?i)^[ \t]*(?:найди(?:[ \t]+(?:буквальную[ \t]+фразу|буквальный[ \t]+текст|фразу|слово|текст))?|find|search(?:[ \t]+(?:for(?:[ \t]+the[ \t]+literal[ \t]+phrase)?|literally(?:[ \t]+for)?))?)[ \t]+(?:«([^«»\r\n]+)»|“([^“”\r\n]+)”|"([^"\r\n]+)"|'([^'\r\n]+)'|‘([^‘’\r\n]+)’)(?:[ \t]+(?:(с[ \t]+уч[её]том[ \t]+регистра|with[ \t]+case[ \t]+sensitivity|case-sensitive)|без[ \t]+уч[её]та[ \t]+регистра|case-insensitive))?[ \t]*[.!?]?[ \t]*$`)
// Enforce exact intent only where the complete command matches a narrow grammar.
func validateTaskPlan(task string,plan Plan)error{
 if match:=quotedSearch.FindStringSubmatch(task);match!=nil{
  phrase:=""
  for _,value:=range match[1:6]{if value!=""{phrase=value;break}}
  if len(plan.Steps)!=1||plan.Steps[0].Tool!="search"||plan.Steps[0].Query!=phrase{
   return errors.New("search phrase must appear verbatim in the task and be the only requested operation")
  }
  if plan.Steps[0].CaseSensitive!=(match[6]!=""){return errors.New("search case sensitivity does not match the task")}
 }
 for _,step:=range plan.Steps{
  if step.Tool=="search"&&!strings.Contains(task,step.Query){return errors.New("search phrase must appear verbatim in the task")}
 }
 return nil
}
const repairPrompt="The previous reply did not satisfy the plan schema or literal search grounding. Try once more using only the original task. Copy the complete search text exactly, excluding surrounding quotation marks. Match the requested case sensitivity and do not add unrequested steps. Return an empty steps array if the task is unsupported or ambiguous. Return only the required JSON."
func(c *Client)Generate(ctx context.Context,model,task string)(Plan,error){
 if !validName(model)||!utf8.ValidString(task)||jsTrim(task)==""||len(task)>MaxTask||strings.ContainsRune(task,0){return Plan{},errors.New("invalid model or task")}
 names,e:=c.Models(ctx);if e!=nil{return Plan{},e}
 found:=false;for _,name:=range names{if name==model{found=true;break}}
 if !found{return Plan{},errors.New("model not installed locally or marked remote")}
 // The initial inference and its optional repair share one timeout budget.
 ctx,cancel:=context.WithTimeout(ctx,c.http.Timeout);defer cancel()
 for attempt:=0;attempt<2;attempt++{
  prompt:=systemPrompt;if attempt==1{prompt+=" "+repairPrompt}
  body:=map[string]any{"model":model,"stream":false,"format":json.RawMessage(formatJSON),
   "messages":[]map[string]string{{"role":"system","content":prompt},{"role":"user","content":task}},
   "options":map[string]any{"temperature":0,"num_predict":1024}}
  r,e:=c.request(ctx,"POST","/api/chat",body);if e!=nil{return Plan{},e}
  if r["done"]!=true||(r["done_reason"]!=nil&&r["done_reason"]!="stop"){return Plan{},errors.New("incomplete model response")}
  m,ok:=r["message"].(map[string]any);if !ok||m["role"]!="assistant"{return Plan{},errors.New("invalid model message")}
  if calls,exists:=m["tool_calls"];exists&&calls!=nil{a,ok:=calls.([]any);if !ok||len(a)!=0{return Plan{},errors.New("unexpected tool calls")}}
  text,ok:=m["content"].(string);if !ok{return Plan{},errors.New("missing plan text")}
  plan,err:=ParsePlan([]byte(text))
  if errors.Is(err,ErrUnsupported){return Plan{},err}
  if err==nil{err=validateTaskPlan(task,plan)}
  if err==nil{return plan,nil}
  if attempt==1||ctx.Err()!=nil{return Plan{},err}
 }
 return Plan{},errors.New("invalid audit plan")
}
