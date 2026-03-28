package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const printServerAddr = "127.0.0.1:41235"

// PrintServer is a local HTTP server that accepts receipt data and prints it.
type PrintServer struct {
	srv *http.Server
}

// NewPrintServer creates a PrintServer bound to 127.0.0.1:41235.
func NewPrintServer() *PrintServer {
	mux := http.NewServeMux()

	ps := &PrintServer{
		srv: &http.Server{
			Addr:    printServerAddr,
			Handler: mux,
		},
	}

	mux.HandleFunc("/print", cors(ps.handlePrint))
	mux.HandleFunc("/status", cors(ps.handleStatus))

	return ps
}

// Start begins listening. Blocks until the server shuts down.
func (ps *PrintServer) Start() error {
	return ps.srv.ListenAndServe()
}

// Stop gracefully shuts down the server.
func (ps *PrintServer) Stop(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return ps.srv.Shutdown(shutdownCtx)
}

// ── Handlers ────────────────────────────────────────────────────────────────

type printResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (ps *PrintServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, printResponse{Success: true, Message: "ready"})
}

func (ps *PrintServer) handlePrint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, printResponse{Success: false, Message: "POST required"})
		return
	}

	var data ReceiptData
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		writeJSON(w, http.StatusBadRequest, printResponse{Success: false, Message: "invalid JSON: " + err.Error()})
		return
	}

	if data.InvoiceNumber == "" {
		writeJSON(w, http.StatusBadRequest, printResponse{Success: false, Message: "invoiceNumber is required"})
		return
	}

	// Format the receipt as plain text.
	text := formatReceipt(&data, defaultReceiptWidth)

	// Write to a temp file.
	tmpDir := os.TempDir()
	tmpFile := filepath.Join(tmpDir, fmt.Sprintf("receipt_%s.txt", data.InvoiceNumber))
	if err := os.WriteFile(tmpFile, []byte(text), 0644); err != nil {
		writeJSON(w, http.StatusInternalServerError, printResponse{Success: false, Message: "failed to write temp file: " + err.Error()})
		return
	}
	defer os.Remove(tmpFile)

	// Send to the OS default printer.
	if err := printFile(tmpFile); err != nil {
		writeJSON(w, http.StatusInternalServerError, printResponse{Success: false, Message: "print failed: " + err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, printResponse{Success: true, Message: "receipt sent to printer"})
}

// ── Helpers ─────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// cors wraps a handler with permissive CORS headers.
// Safe because the server only listens on 127.0.0.1.
func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}
