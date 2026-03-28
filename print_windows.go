//go:build windows

package main

import (
	"fmt"
	"os/exec"
)

// printFile sends a file to the default printer using PowerShell.
func printFile(filePath string) error {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		fmt.Sprintf("Get-Content -Raw '%s' | Out-Printer", filePath))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("Out-Printer failed: %v — %s", err, out)
	}
	return nil
}
