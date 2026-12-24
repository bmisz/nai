package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// This func is stolen and modified from my Glotnit project.
// Hence why it has a windows section for a Nix OS program.
func executeCommand(command string, extra []string, verbose bool) error {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		fullcommand := strings.Join(append([]string{command}, extra...), " ")
		c = exec.Command("cmd", "/C", fullcommand)
	} else {
		args := append([]string{"-c", command + ` "$@"`, "sh"}, extra...)
		c = exec.Command("sh", args...)
	}
	if verbose {
		c.Stdout = os.Stdout
		c.Stdin = os.Stdin
		c.Stderr = os.Stderr
	} else {
		c.Stdout = io.Discard
		c.Stdin = os.Stdin
		c.Stderr = io.Discard
	}

	if err := c.Run(); err != nil {
		return fmt.Errorf("%w: From the run command:", err)
	}
	return nil
}
