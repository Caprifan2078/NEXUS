//go:build !windows

package main

import (
 "os/exec"
 "runtime"
)

func openLocalBrowser(address string)error{
 name:="xdg-open"
 if runtime.GOOS=="darwin"{name="open"}
 cmd:=exec.Command(name,address)
 if err:=cmd.Start();err!=nil{return err}
 go func(){_ = cmd.Wait()}()
 return nil
}
