//go:build !windows

package main
import "errors"
func chooseEngine()(startupSelection,error){return startupSelection{},errors.New("native engine chooser is available on Windows only")}
func showStartupError(string){}
