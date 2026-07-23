.PHONY: build test vet clean install

BINARY   := ink
MAIN     := ./cmd/ink
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE     ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS  := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)
UPX      := $(shell which upx 2>/dev/null)

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) $(MAIN)

test:
	go test ./... -count=1

vet:
	go vet ./...

clean:
	rm -f $(BINARY)
	rm -rf dist/

install:
	go install -ldflags "$(LDFLAGS)" $(MAIN)

# Cross-compile + compress for all targets
release:
	@mkdir -p dist
	GOOS=darwin  GOARCH=amd64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_darwin_amd64       $(MAIN)
	GOOS=darwin  GOARCH=arm64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_darwin_arm64       $(MAIN)
	GOOS=linux   GOARCH=amd64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_linux_amd64        $(MAIN)
	GOOS=linux   GOARCH=arm64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_linux_arm64        $(MAIN)
	GOOS=linux   GOARCH=386    go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_linux_386          $(MAIN)
	GOOS=linux   GOARCH=arm GOARM=6 go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_linux_armv6   $(MAIN)
	GOOS=linux   GOARCH=arm GOARM=7 go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_linux_armv7   $(MAIN)
	GOOS=windows GOARCH=amd64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_windows_amd64.exe  $(MAIN)
	GOOS=windows GOARCH=386    go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)_windows_386.exe    $(MAIN)
	@if [ -n "$(UPX)" ]; then upx -q --best --force-macos dist/*; fi
	@ls -lh dist/
	@echo "Done."
