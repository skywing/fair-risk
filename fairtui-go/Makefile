BINARY := fairtui

SAMPLE := sample-data/home

.PHONY: run sample build clean tidy install test test-verbose

run:
	go run .

# Open 100 made-up scenarios, kept apart from your own. Delete $(SAMPLE) to start again.
sample: build | $(SAMPLE)
	HOME="$(CURDIR)/$(SAMPLE)" ./$(BINARY)

$(SAMPLE):
	go run ./sample-data $(SAMPLE)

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
