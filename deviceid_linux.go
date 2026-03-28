//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// getDeviceID returns a stable, unique identifier for this machine.
// It reads /etc/machine-id first; if that fails it falls back to a
// generated UUID persisted in the config directory.
func getDeviceID() (string, error) {
	data, err := os.ReadFile("/etc/machine-id")
	if err == nil {
		id := strings.TrimSpace(string(data))
		if id != "" {
			return "linux-" + id, nil
		}
	}

	// Fallback: generate and persist a UUID.
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "device-id")
	data, err = os.ReadFile(path)
	if err == nil {
		id := strings.TrimSpace(string(data))
		if id != "" {
			return id, nil
		}
	}

	id := "generated-" + uuid.New().String()
	_ = os.WriteFile(path, []byte(id), 0o644)
	return id, nil
}
