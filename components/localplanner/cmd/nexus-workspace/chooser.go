package main

import "errors"

type startupSelection struct {
 executable string
 gguf string
 cancelled bool
 remember bool
}
type engineChoice int
const (
 chooseCancel engineChoice = iota
 chooseOllama
 chooseGGUF
)
type startupDialogs interface {
 engine()(engineChoice,error)
 file(bool)(string,error)
}

// No process starts until both file choices have succeeded.
type startupOptions struct{
 recent func()(startupSelection,bool,error)
 confirm func(startupSelection)(startupSelection,bool,error)
}
func selectStartup(d startupDialogs)(startupSelection,error){return selectStartupWithOptions(d,startupOptions{})}
func selectStartupWithOptions(d startupDialogs,options startupOptions)(startupSelection,error){
 for{
  mode,e:=d.engine();if e!=nil{return startupSelection{},e}
  switch mode{
  case chooseCancel:return startupSelection{cancelled:true},nil
  case chooseOllama:return startupSelection{},nil
  case chooseGGUF:
   if options.recent!=nil{
    selection,use,e:=options.recent();if e!=nil{return startupSelection{},e}
    if selection.cancelled{continue}
    if use{return selection,nil}
   }
   exe,e:=d.file(true);if e!=nil{return startupSelection{},e};if exe==""{continue}
   model,e:=d.file(false);if e!=nil{return startupSelection{},e};if model==""{continue}
   selected:=startupSelection{executable:exe,gguf:model}
   if options.confirm!=nil{
    checked,ok,e:=options.confirm(selected);if e!=nil{return startupSelection{},e};if !ok{continue};selected=checked
   }
   return selected,nil
  default:return startupSelection{},errors.New("invalid engine selection")
  }
 }
}
