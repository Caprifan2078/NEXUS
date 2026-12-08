package localplanner

import (
 "context"
 "errors"
 "strings"
 "unicode/utf8"
)

const MaxChatBytes = 8192
const MaxChatReply = 32768

type ChatMessage struct {
 Role string `json:"role"`
 Content string `json:"content"`
}
type ChatReply struct {
 Text string `json:"text"`
 Truncated bool `json:"truncated"`
 Metrics *ChatMetrics `json:"metrics,omitempty"`
}

func validChat(messages []ChatMessage) bool {
 if len(messages)==0||len(messages)>15||len(messages)%2==0{return false}
 total:=0
 for i,m:=range messages{
  role:="user";if i%2==1{role="assistant"}
  if m.Role!=role||!utf8.ValidString(m.Content)||jsTrim(m.Content)==""||strings.ContainsRune(m.Content,0)||strings.ContainsRune(m.Content,utf8.RuneError){return false}
  total+=len(m.Content);if total>MaxChatBytes{return false}
 }
 return true
}

func parseChatRequest(value any)(string,[]ChatMessage,error){
 fail:=errors.New("invalid chat request")
 m,ok:=object(value,"model","messages");if !ok{return "",nil,fail}
 model,ok:=m["model"].(string);if !ok||!validName(model){return "",nil,fail}
 raw,ok:=m["messages"].([]any);if !ok||len(raw)>15{return "",nil,fail}
 messages:=make([]ChatMessage,0,len(raw))
 for _,v:=range raw{
  item,ok:=object(v,"role","content");if !ok{return "",nil,fail}
  role,ok:=item["role"].(string);content,ok2:=item["content"].(string);if !ok||!ok2{return "",nil,fail}
  messages=append(messages,ChatMessage{Role:role,Content:content})
 }
 if !validChat(messages){return "",nil,fail}
 return model,messages,nil
}

// Chat is text only: no tools, commands, attachments or model downloads.
func(c *Client)Chat(ctx context.Context,model string,messages []ChatMessage)(ChatReply,error){
 if !validName(model)||!validChat(messages){return ChatReply{},errors.New("invalid chat request")}
 ctx,cancel:=context.WithTimeout(ctx,c.http.Timeout);defer cancel()
 names,e:=c.Models(ctx);if e!=nil{return ChatReply{},e}
 found:=false;for _,name:=range names{if name==model{found=true;break}}
 if !found{return ChatReply{},errors.New("model not installed locally")}
 body:=map[string]any{"model":model,"stream":false,"messages":messages,"options":map[string]any{"num_predict":1024}}
 r,e:=c.request(ctx,"POST","/api/chat",body);if e!=nil{return ChatReply{},e}
 reason:=r["done_reason"]
 if r["done"]!=true||(reason!=nil&&reason!="stop"&&reason!="length"){return ChatReply{},errors.New("incomplete chat response")}
 m,ok:=r["message"].(map[string]any);if !ok||m["role"]!="assistant"{return ChatReply{},errors.New("invalid chat message")}
 if calls:=m["tool_calls"];calls!=nil{a,ok:=calls.([]any);if !ok||len(a)!=0{return ChatReply{},errors.New("unexpected tool calls")}}
 text,ok:=m["content"].(string);if !ok||!validChatReply(text){return ChatReply{},errors.New("invalid chat text")}
 return ChatReply{Text:text,Truncated:reason=="length",Metrics:ollamaChatMetrics(r)},nil
}
func validChatReply(text string)bool{return utf8.ValidString(text)&&jsTrim(text)!=""&&len(text)<=MaxChatReply&&!strings.ContainsRune(text,0)&&!strings.ContainsRune(text,utf8.RuneError)}
