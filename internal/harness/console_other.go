//go:build !windows

package harness

import "os/exec"

func hideConsole(cmd *exec.Cmd) {}
