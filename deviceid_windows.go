//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/sys/windows/registry"
)

// getDeviceID returns a stable, unique identifier for this machine.
// It reads the Windows MachineGuid from the registry first; if that
// fails it falls back to a generated UUID persisted in the config directory.
func getDeviceID() (string, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Cryptography`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		guid, _, err := k.GetStringValue("MachineGuid")
		if err == nil && guid != "" {
			return "windows-" + guid, nil
		}
	}

	// Fallback: generate and persist a UUID.
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "device-id")
	data, err := os.ReadFile(path)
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
