//go:build !linux && !windows
package localplanner
func lockRecoveryFile(string)(func(),error){return nil,ErrRecoveryConflict}
