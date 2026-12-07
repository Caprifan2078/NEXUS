//go:build !windows

package localplanner

import "os/exec"

// Other platforms retain the explicit kill and wait path.
func protectManagedProcess(_ *exec.Cmd)(func(),error){return func(){},nil}
