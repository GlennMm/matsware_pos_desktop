#!/usr/bin/env bash
set -euo pipefail

echo "==> Building MATSwarePOS for Windows (amd64)"

# Check for MinGW cross-compiler (required for CGo on Windows)
if ! command -v x86_64-w64-mingw32-gcc &>/dev/null; then
  echo "ERROR: mingw-w64 cross-compiler not found."
  echo "       Install it with: sudo pacman -S mingw-w64-gcc"
  exit 1
fi

# Check for wails
if ! command -v wails &>/dev/null; then
  echo "ERROR: wails not found. Install it with: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
  exit 1
fi

wails build -platform windows/amd64 -o MATSwarePOS-windows-amd64.exe

echo ""
echo "✓ Done. Output: build/bin/MATSwarePOS-windows-amd64.exe"
