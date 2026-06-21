BINARY := fairtui

.PHONY: run build clean tidy install test test-verbose

run:
	go run .

build:
	go build -o $(BINARY) .

test:
	go test ./...

test-verbose:
	go test -v ./...

# Cross-compile a universal-ish set of macOS binaries.
build-mac:
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY)-arm64 .
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY)-amd64 .

tidy:
	go mod tidy

install:
	go install .

clean:
	rm -f $(BINARY) $(BINARY)-arm64 $(BINARY)-amd64
