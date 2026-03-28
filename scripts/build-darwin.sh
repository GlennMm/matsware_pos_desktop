#!/usr/bin/env bash
set -euo pipefail

echo "==> Building MATSwarePOS for macOS"

# Check for wails
if ! command -v wails &>/dev/null; then
  echo "ERROR: wails not found. Install it with: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
  exit 1
fi

# macOS cross-compilation from Linux requires osxcross.
# If not on macOS, check for the osxcross toolchain.
if [[ "$(uname)" != "Darwin" ]]; then
  if ! command -v o64-clang &>/dev/null && ! command -v x86_64-apple-darwin-clang &>/dev/null; then
    echo "ERROR: macOS cross-compilation requires osxcross."
    echo "       See: https://github.com/tpoechtrager/osxcross"
    echo "       Alternatively, run this build on a macOS machine."
    exit 1
  fi
fi

# Build universal binary (Intel + Apple Silicon) when on macOS
if [[ "$(uname)" == "Darwin" ]]; then
  echo "  Building amd64..."
  wails build -platform darwin/amd64 -o MATSwarePOS-darwin-amd64
  echo "  Building arm64..."
  wails build -platform darwin/arm64 -o MATSwarePOS-darwin-arm64
  echo "  Creating universal binary..."
  lipo -create -output build/bin/MATSwarePOS-darwin-universal \
    build/bin/MATSwarePOS-darwin-amd64 \
    build/bin/MATSwarePOS-darwin-arm64
  echo ""
  echo "✓ Done. Output: build/bin/MATSwarePOS-darwin-universal"
else
  # Cross-compiling from Linux — single arch only
  ARCH="${1:-amd64}"
  wails build -platform "darwin/${ARCH}" -o "MATSwarePOS-darwin-${ARCH}"
  echo ""
  echo "✓ Done. Output: build/bin/MATSwarePOS-darwin-${ARCH}"
fi
