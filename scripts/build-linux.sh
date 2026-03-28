#!/usr/bin/env bash
set -euo pipefail

echo "==> Building MATSwarePOS for Linux (amd64)"

# Check for required GTK/WebKit libraries
for pkg in gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev; do
  if ! pkg-config --exists "${pkg#lib}" 2>/dev/null && ! command -v "$pkg" &>/dev/null; then
    : # best-effort check; wails will give a clearer error if missing
  fi
done

# Check for wails
if ! command -v wails &>/dev/null; then
  echo "ERROR: wails not found. Install it with: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
  exit 1
fi

wails build -platform linux/amd64 -o MATSwarePOS-linux-amd64

echo ""
echo "✓ Done. Output: build/bin/MATSwarePOS-linux-amd64"
