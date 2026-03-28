//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

// printFile sends a file to the default printer using CUPS commands.
func printFile(filePath string) error {
	// Try lp first (standard CUPS), fall back to lpr.
	if path, err := exec.LookPath("lp"); err == nil {
		cmd := exec.Command(path, filePath)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("lp failed: %v — %s", err, out)
		}
		return nil
	}

	if path, err := exec.LookPath("lpr"); err == nil {
		cmd := exec.Command(path, filePath)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("lpr failed: %v — %s", err, out)
		}
		return nil
	}

	return fmt.Errorf("no print command found (install CUPS: lp or lpr)")
}
