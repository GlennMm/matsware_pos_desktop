package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// TerminalState holds the persistent registration state for this device.
type TerminalState struct {
	DeviceID          string `json:"device_id"`
	ServerURL         string `json:"server_url"`
	AdminURL          string `json:"admin_url"`
	TillID            string `json:"till_id"`
	Status            string `json:"status"` // "registered", "active", "decommissioned"
	RegistrationToken string `json:"registration_token,omitempty"`
	ActivationToken   string `json:"activation_token,omitempty"`
	RegisteredAt      string `json:"registered_at,omitempty"`
	ActivatedAt       string `json:"activated_at,omitempty"`
	AppVersion        string `json:"app_version"`
	DeviceModel       string `json:"device_model"`
}

const terminalFileName = "terminal.json"

// configDir returns the path to ~/.config/matsware-pos (or platform equivalent),
// creating it if it does not exist.
func configDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "matsware-pos")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// LoadTerminalState reads the saved terminal state from disk.
// Returns nil (not an error) if the file does not exist yet.
func LoadTerminalState() (*TerminalState, error) {
	dir, err := configDir()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, terminalFileName))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var state TerminalState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

// SaveTerminalState writes the terminal state to disk atomically.
func SaveTerminalState(state *TerminalState) error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, terminalFileName+".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, terminalFileName))
}

// ClearTerminalState removes the saved terminal state file.
func ClearTerminalState() error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(dir, terminalFileName))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
