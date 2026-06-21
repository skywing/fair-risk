#!/bin/bash
# FAIR TUI (Go) — macOS double-click launcher.
# Builds (first run) and starts the terminal app. Requires Go 1.21+.

cd "$(dirname "$0")" || exit 1

if ! command -v go >/dev/null 2>&1; then
  echo "Go is required. Install it:"
  echo "  • brew install go        (Homebrew)"
  echo "  • https://go.dev/dl/      (official installer)"
  read -r -p "Press return to close…" _
  exit 1
fi

echo "▸ Resolving modules (first run downloads dependencies)…"
go mod tidy || { echo "go mod tidy failed"; read -r -p "Press return…" _; exit 1; }

if [ ! -f "./fairtui" ]; then
  echo "▸ Building…"
  go build -o fairtui . || { echo "build failed"; read -r -p "Press return…" _; exit 1; }
fi

clear
exec ./fairtui
