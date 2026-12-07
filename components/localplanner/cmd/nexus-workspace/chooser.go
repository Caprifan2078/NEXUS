package main

import "errors"

type startupSelection struct {
 executable string
 gguf string
 cancelled bool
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
func selectStartup(d startupDialogs)(startupSelection,error){
 for{
  mode,e:=d.engine();if e!=nil{return startupSelection{},e}
  switch mode{
  case chooseCancel:return startupSelection{cancelled:true},nil
  case chooseOllama:return startupSelection{},nil
  case chooseGGUF:
   exe,e:=d.file(true);if e!=nil{return startupSelection{},e};if exe==""{continue}
   model,e:=d.file(false);if e!=nil{return startupSelection{},e};if model==""{continue}
   return startupSelection{executable:exe,gguf:model},nil
  default:return startupSelection{},errors.New("invalid engine selection")
  }
 }
}
