//go:build !unix

package main

import "os/exec"

// Without process groups the timeout kills only sh. WaitDelay covers children.
func setProcessGroup(cmd *exec.Cmd) {}
