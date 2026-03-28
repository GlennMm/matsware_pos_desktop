#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "========================================"
echo "  MATSwarePOS — Build All Platforms"
echo "========================================"
echo ""

FAILED=()

run_build() {
  local name="$1"
  local script="$2"
  echo "----------------------------------------"
  if bash "$script"; then
    echo "  ✓ $name build succeeded"
  else
    echo "  ✗ $name build FAILED"
    FAILED+=("$name")
  fi
  echo ""
}

run_build "Windows" "$SCRIPT_DIR/build-windows.sh"
run_build "Linux"   "$SCRIPT_DIR/build-linux.sh"
run_build "macOS"   "$SCRIPT_DIR/build-darwin.sh"

echo "========================================"
if [ ${#FAILED[@]} -eq 0 ]; then
  echo "  All builds succeeded."
  echo ""
  echo "  Artifacts in build/bin/:"
  ls -lh "$(dirname "$SCRIPT_DIR")/build/bin/" 2>/dev/null || true
else
  echo "  Failed builds: ${FAILED[*]}"
  exit 1
fi
echo "========================================"
