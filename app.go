package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	goruntime "runtime"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	discoveryPort    = 41234
	multicastAddr    = "239.255.255.250"
	broadcastAddr    = "255.255.255.255"
	discoveryMsg     = "DISCOVER_MATSWAREPOS"
	defaultAdminPort = 80
	defaultAPIPort   = 80
	appVersion       = "1.0.0"
	pollInterval     = 5 * time.Second
)

// App struct
type App struct {
	ctx           context.Context
	discoveredURL string
	mu            sync.Mutex
	stopDiscovery chan struct{}
	terminalState *TerminalState
	stopPolling   chan struct{}
	stopHeartbeat chan struct{}
	printServer   *PrintServer
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Start the local print server so the web admin can POST receipts.
	a.printServer = NewPrintServer()
	go func() {
		if err := a.printServer.Start(); err != nil && err != http.ErrServerClosed {
			runtime.LogWarningf(ctx, "[PrintServer] failed to start: %v", err)
		}
	}()

	// Load saved terminal state from disk.
	state, err := LoadTerminalState()
	if err != nil {
		runtime.LogWarningf(ctx, "[Terminal] failed to load state: %v", err)
	}
	a.terminalState = state

	if state != nil {
		switch state.Status {
		case "active":
			if state.AdminURL != "" {
				runtime.LogInfof(ctx, "[Terminal] already active, redirecting to %s", state.AdminURL)
				a.startHeartbeat()
				go func() {
					time.Sleep(300 * time.Millisecond)
					runtime.EventsEmit(a.ctx, "terminal:active", state.AdminURL)
				}()
				return
			}
		case "registered":
			if state.ServerURL != "" {
				runtime.LogInfof(ctx, "[Terminal] pending activation, resuming poll for %s", state.TillID)
				go func() {
					time.Sleep(300 * time.Millisecond)
					runtime.EventsEmit(a.ctx, "terminal:pending", state.TillID)
				}()
				a.startActivationPolling()
				return
			}
		}
	}

	// No usable saved state — start network discovery.
	a.startDiscovery()
}

// shutdown is called when the app is closing.
func (a *App) shutdown(ctx context.Context) {
	// Stop heartbeat goroutine.
	a.mu.Lock()
	if a.stopHeartbeat != nil {
		close(a.stopHeartbeat)
		a.stopHeartbeat = nil
	}
	state := a.terminalState
	a.mu.Unlock()

	// Send an offline heartbeat so the backend marks the terminal offline immediately.
	if state != nil && state.ServerURL != "" && state.TillID != "" && state.Status == "active" {
		_ = sendOfflineHeartbeat(state.ServerURL, state.TillID)
	}

	// Shut down the local print server.
	if a.printServer != nil {
		_ = a.printServer.Stop(ctx)
	}
}

// ── Bound methods (exposed to frontend JS) ──────────────────────────────────

// GetDiscoveredURL is called by the frontend on load to handle
// the case where the server was found before the frontend was ready.
func (a *App) GetDiscoveredURL() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.discoveredURL
}

// GetAppVersion returns the application version string.
func (a *App) GetAppVersion() string {
	return appVersion
}

// GetTerminalState returns the saved terminal state as a JSON string,
// or an empty string if no state exists.
func (a *App) GetTerminalState() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.terminalState == nil {
		return ""
	}
	data, err := json.Marshal(a.terminalState)
	if err != nil {
		return ""
	}
	return string(data)
}

// RegisterTerminal performs automatic terminal registration with the backend.
// Returns an empty string on success or an error message on failure.
func (a *App) RegisterTerminal(serverURL, adminURL string) string {
	deviceID, err := getDeviceID()
	if err != nil {
		return fmt.Sprintf("Failed to get device ID: %v", err)
	}

	deviceModel := fmt.Sprintf("%s/%s", goruntime.GOOS, goruntime.GOARCH)

	hostname, _ := os.Hostname()
	tillName := fmt.Sprintf("Desktop — %s", hostname)

	req := RegisterRequest{
		DeviceID:    deviceID,
		DeviceModel: deviceModel,
		DeviceName:  hostname,
		AppVersion:  appVersion,
		TillName:    tillName,
		BranchID:    "00000000-0000-0000-0000-000000000000", // placeholder — admin assigns real branch on activation
	}

	resp, err := registerTerminal(serverURL, req)
	if err != nil {
		return err.Error()
	}

	state := &TerminalState{
		DeviceID:          deviceID,
		ServerURL:         serverURL,
		AdminURL:          adminURL,
		TillID:            resp.TillID,
		Status:            resp.Status,
		RegistrationToken: resp.TillNumber,
		RegisteredAt:      time.Now().UTC().Format(time.RFC3339),
		AppVersion:        appVersion,
		DeviceModel:       deviceModel,
	}

	if err := SaveTerminalState(state); err != nil {
		runtime.LogWarningf(a.ctx, "[Terminal] failed to save state: %v", err)
	}

	a.mu.Lock()
	a.terminalState = state
	a.mu.Unlock()

	if resp.Status == "Active" {
		// Instant activation (unlikely but possible).
		runtime.EventsEmit(a.ctx, "terminal:activated", adminURL)
	} else {
		runtime.EventsEmit(a.ctx, "terminal:registered", resp.TillID)
		a.startActivationPolling()
	}

	return ""
}

// ResetTerminal clears all saved terminal state and restarts discovery.
func (a *App) ResetTerminal() {
	a.mu.Lock()
	if a.stopPolling != nil {
		close(a.stopPolling)
		a.stopPolling = nil
	}
	a.terminalState = nil
	a.mu.Unlock()

	_ = ClearTerminalState()
	runtime.EventsEmit(a.ctx, "terminal:reset")
	a.startDiscovery()
}

// Rediscover stops any running discovery and starts a fresh one.
func (a *App) Rediscover() {
	a.mu.Lock()
	if a.stopDiscovery != nil {
		close(a.stopDiscovery)
	}
	a.discoveredURL = ""
	a.mu.Unlock()

	runtime.EventsEmit(a.ctx, "discovery:restarted")
	a.startDiscovery()
}

// ShowManualConnect emits an event to show the manual connection form.
func (a *App) ShowManualConnect() {
	runtime.EventsEmit(a.ctx, "show:manual-form")
}

// ForgetServer clears the discovered URL, terminal state, and emits events.
func (a *App) ForgetServer() {
	a.mu.Lock()
	a.discoveredURL = ""
	a.mu.Unlock()
	_ = ClearTerminalState()
	runtime.EventsEmit(a.ctx, "server:forgotten")
}

// CopyServerURL copies the current server URL to the system clipboard.
func (a *App) CopyServerURL() {
	a.mu.Lock()
	url := a.discoveredURL
	a.mu.Unlock()
	if url != "" {
		runtime.ClipboardSetText(a.ctx, url)
	}
}

// ToggleFullscreen toggles the window between fullscreen and windowed mode.
func (a *App) ToggleFullscreen() {
	runtime.WindowToggleMaximise(a.ctx)
}

// ReloadPage emits an event to reload the webview content.
func (a *App) ReloadPage() {
	runtime.EventsEmit(a.ctx, "page:reload")
}

// ── Internal methods ─────────────────────────────────────────────────────────

func (a *App) startActivationPolling() {
	stopCh := make(chan struct{})
	a.mu.Lock()
	if a.stopPolling != nil {
		close(a.stopPolling)
	}
	a.stopPolling = stopCh

	serverURL := ""
	tillID := ""
	token := ""
	adminURL := ""
	if a.terminalState != nil {
		serverURL = a.terminalState.ServerURL
		tillID = a.terminalState.TillID
		token = a.terminalState.RegistrationToken
		adminURL = a.terminalState.AdminURL
	}
	a.mu.Unlock()

	if serverURL == "" || tillID == "" {
		return
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				runtime.LogErrorf(a.ctx, "[Polling] panic: %v\n%s", r, debug.Stack())
			}
		}()

		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				resp, err := checkTerminalStatus(serverURL, tillID, token)
				if err != nil {
					if err.Error() == "terminal_deleted" {
						runtime.LogWarningf(a.ctx, "[Polling] terminal deleted on server, resetting")
						a.mu.Lock()
						a.terminalState = nil
						a.mu.Unlock()
						_ = ClearTerminalState()
						runtime.EventsEmit(a.ctx, "terminal:reset")
						a.startDiscovery()
						return
					}
					runtime.LogWarningf(a.ctx, "[Polling] status check error: %v", err)
					continue
				}

				switch resp.Status {
				case "Active":
					runtime.LogInfof(a.ctx, "[Polling] terminal activated!")
					a.mu.Lock()
					if a.terminalState != nil {
						a.terminalState.Status = "active"
						a.terminalState.ActivatedAt = time.Now().UTC().Format(time.RFC3339)
						_ = SaveTerminalState(a.terminalState)
					}
					a.mu.Unlock()
					a.startHeartbeat()
					runtime.EventsEmit(a.ctx, "terminal:activated", adminURL)
					return

				case "Decommissioned":
					runtime.LogWarningf(a.ctx, "[Polling] terminal decommissioned")
					a.mu.Lock()
					if a.terminalState != nil {
						a.terminalState.Status = "decommissioned"
						_ = SaveTerminalState(a.terminalState)
					}
					a.mu.Unlock()
					runtime.EventsEmit(a.ctx, "terminal:decommissioned")
					return
				}
			}
		}
	}()
}

func (a *App) startHeartbeat() {
	stopCh := make(chan struct{})
	a.mu.Lock()
	if a.stopHeartbeat != nil {
		close(a.stopHeartbeat)
	}
	a.stopHeartbeat = stopCh

	serverURL := ""
	tillID := ""
	if a.terminalState != nil {
		serverURL = a.terminalState.ServerURL
		tillID = a.terminalState.TillID
	}
	a.mu.Unlock()

	if serverURL == "" || tillID == "" {
		return
	}

	go func() {
		// Send initial heartbeat immediately.
		if err := sendHeartbeat(serverURL, tillID); err != nil {
			runtime.LogWarningf(a.ctx, "[Heartbeat] initial: %v", err)
		} else {
			runtime.LogInfof(a.ctx, "[Heartbeat] terminal online")
		}

		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				if err := sendHeartbeat(serverURL, tillID); err != nil {
					runtime.LogWarningf(a.ctx, "[Heartbeat] %v", err)
				}
			}
		}
	}()
}

func (a *App) startDiscovery() {
	stopCh := make(chan struct{})
	a.mu.Lock()
	a.stopDiscovery = stopCh
	a.mu.Unlock()

	go func() {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: 0})
		if err != nil {
			runtime.LogErrorf(a.ctx, "[Discovery] bind error: %v", err)
			return
		}
		defer conn.Close()

		enableBroadcast(conn) // platform-specific helper

		var discovered int32
		done := make(chan struct{})

		sendProbe := func() {
			for _, target := range []string{
				fmt.Sprintf("%s:%d", multicastAddr, discoveryPort),
				fmt.Sprintf("%s:%d", broadcastAddr, discoveryPort),
			} {
				dst, _ := net.ResolveUDPAddr("udp4", target)
				_, _ = conn.WriteToUDP([]byte(discoveryMsg), dst)
			}
		}

		// Probe sender goroutine — retries every 5s until server is found
		go func() {
			sendProbe()
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					sendProbe()
				case <-done:
					return
				case <-stopCh:
					return
				}
			}
		}()

		// Response reader — blocks until a valid server announcement arrives
		buf := make([]byte, 4096)
		for {
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				select {
				case <-done:
					return
				case <-stopCh:
					return
				default:
					continue
				}
			}
			var msg struct {
				Service  string `json:"service"`
				Host     string `json:"host"`
				APIPort  int    `json:"apiPort,omitempty"`
				AdminURL string `json:"adminUrl,omitempty"`
			}
			if err := json.Unmarshal(buf[:n], &msg); err != nil {
				continue
			}
			if msg.Service == "matswarepos-api" && msg.Host != "" {
				if atomic.CompareAndSwapInt32(&discovered, 0, 1) {
					close(done)
					adminURL := msg.AdminURL
					if adminURL == "" {
						adminURL = fmt.Sprintf("http://%s", msg.Host)
					}
					apiPort := msg.APIPort
					if apiPort == 0 {
						apiPort = defaultAPIPort
					}
					apiURL := fmt.Sprintf("http://%s:%d", msg.Host, apiPort)
					runtime.LogInfof(a.ctx, "[Discovery] server found: admin=%s api=%s", adminURL, apiURL)
					a.mu.Lock()
					a.discoveredURL = adminURL
					a.mu.Unlock()
					runtime.EventsEmit(a.ctx, "server:discovered", adminURL, apiURL)
					return
				}
			}
		}
	}()
}
