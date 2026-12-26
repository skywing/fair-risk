#!/bin/bash
# FAIR TUI (Go) — macOS double-click launcher.
# Builds the current code and starts the terminal app. Requires Go 1.26+.

cd "$(dirname "$0")" || exit 1

if ! command -v go >/dev/null 2>&1; then
  echo "Go is required. Install it:"
  echo "  • brew install go        (Homebrew)"
  echo "  • https://go.dev/dl/      (official installer)"
  read -r -p "Press return to close…" _
  exit 1
fi

echo "▸ Building (the first run downloads dependencies)…"
go build -o fairtui . || { echo "build failed"; read -r -p "Press return…" _; exit 1; }

clear
exec ./fairtui
