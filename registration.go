package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

// RegisterRequest matches the backend's RegisterTillRequest DTO.
type RegisterRequest struct {
	DeviceID    string `json:"deviceId"`
	DeviceModel string `json:"deviceModel"`
	DeviceName  string `json:"deviceName,omitempty"`
	AppVersion  string `json:"appVersion"`
	TillName    string `json:"tillName"`
	Description string `json:"description,omitempty"`
	BranchID    string `json:"branchId"`
}

// RegisterResponse matches the backend's RegisterTillResponse DTO.
type RegisterResponse struct {
	TillID     string `json:"tillId"`
	TillNumber string `json:"tillNumber"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

// StatusResponse matches the backend's TillStatusResponse DTO.
type StatusResponse struct {
	TillID      string `json:"tillId"`
	Status      string `json:"status"`
	IsActivated bool   `json:"isActivated"`
	CanOperate  bool   `json:"canOperate"`
	Message     string `json:"message,omitempty"`
}

// registerTerminal calls POST /api/tills/register on the backend.
// It handles 201 (created), 409 (already registered), and other status codes.
func registerTerminal(serverURL string, req RegisterRequest) (*RegisterResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := serverURL + "/api/tills/register"
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusCreated, http.StatusOK:
		var result RegisterResponse
		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, fmt.Errorf("parse response: %w", err)
		}
		return &result, nil

	case http.StatusConflict:
		// 409 = already registered; server should include the existing till_id.
		var result RegisterResponse
		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, fmt.Errorf("already registered but could not parse response: %w", err)
		}
		return &result, nil

	case http.StatusNotFound:
		return nil, fmt.Errorf("server does not support terminal registration (404). Please update the backend")

	default:
		return nil, fmt.Errorf("registration failed: HTTP %d — %s", resp.StatusCode, string(respBody))
	}
}

// checkTerminalStatus polls GET /api/tills/{tillID}/status for activation state.
func checkTerminalStatus(serverURL, tillID, registrationToken string) (*StatusResponse, error) {
	url := fmt.Sprintf("%s/api/tills/%s/status", serverURL, tillID)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if registrationToken != "" {
		req.Header.Set("Authorization", "Bearer "+registrationToken)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("terminal_deleted")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status check failed: HTTP %d — %s", resp.StatusCode, string(respBody))
	}

	var result StatusResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("parse status response: %w", err)
	}
	return &result, nil
}

// sendOfflineHeartbeat marks the terminal as offline on the backend.
func sendOfflineHeartbeat(serverURL, tillID string) error {
	return doHeartbeat(serverURL, tillID, false)
}

// sendHeartbeat marks the terminal as online on the backend.
func sendHeartbeat(serverURL, tillID string) error {
	return doHeartbeat(serverURL, tillID, true)
}

func doHeartbeat(serverURL, tillID string, isOnline bool) error {
	body := []byte(fmt.Sprintf(`{"isOnline":%v}`, isOnline))
	url := fmt.Sprintf("%s/api/tills/%s/heartbeat", serverURL, tillID)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("heartbeat failed: HTTP %d — %s", resp.StatusCode, string(respBody))
	}
	return nil
}
