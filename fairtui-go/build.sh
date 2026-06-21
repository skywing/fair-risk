#!/bin/bash
# Build a standalone, dependency-free binary for the current platform.
# Output: ./fairtui  (≈8–12 MB, no Go runtime needed to run it).
cd "$(dirname "$0")" || exit 1
set -e
go mod tidy
CGO_ENABLED=0 go build -ldflags="-s -w" -o fairtui .
echo "✓ built ./fairtui  ($(du -h fairtui | cut -f1))"
echo "  run it with:  ./fairtui"
echo
echo "Cross-compile examples:"
echo "  GOOS=darwin  GOARCH=arm64 go build -o fairtui-mac-arm64 ."
echo "  GOOS=darwin  GOARCH=amd64 go build -o fairtui-mac-intel ."
echo "  GOOS=linux   GOARCH=amd64 go build -o fairtui-linux ."
echo "  GOOS=windows GOARCH=amd64 go build -o fairtui.exe ."
