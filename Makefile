.PHONY: build run clean tidy test lint version release cross

# Version info (injected via ldflags)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD   ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
MODULE  := github.com/zhangli/ds-craft

GOPROXY := https://goproxy.cn,direct

# ldflags: strip debug info + inject version
LDFLAGS := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.BuildTime=$(BUILD)

# Output binary
BIN := ds-craft
ifeq ($(OS),Windows_NT)
	BIN := ds-craft.exe
endif

build:
	cd cmd/ds-craft && go build -ldflags="$(LDFLAGS)" -trimpath -o ../../$(BIN)

build-fast:
	cd cmd/ds-craft && go build -ldflags="$(LDFLAGS)" -trimpath -gcflags="-l" -o ../../$(BIN)

build-upx: build-fast
	upx --best $(BIN) 2>/dev/null || echo "upx not found, skipping compression"

run:
	go run ./cmd/ds-craft/

test:
	go test ./... -v -count=1

test-short:
	go test ./... -short -count=1

lint:
	golangci-lint run ./... 2>/dev/null || go vet ./...

tidy:
	go mod tidy

clean:
	rm -f $(BIN)
	rm -rf dist/

version:
	@echo "Version:   $(VERSION)"
	@echo "Commit:    $(COMMIT)"
	@echo "Built:     $(BUILD)"

install: build
	cp $(BIN) $(GOPATH)/bin/ 2>/dev/null || cp $(BIN) /usr/local/bin/ 2>/dev/null || echo "Copy $(BIN) to your PATH manually"

# Cross-compilation
cross:
	@echo "Building for multiple platforms..."
	GOOS=linux   GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -trimpath -o dist/ds-craft-linux-amd64   ./cmd/ds-craft/
	GOOS=linux   GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -trimpath -o dist/ds-craft-linux-arm64   ./cmd/ds-craft/
	GOOS=darwin  GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -trimpath -o dist/ds-craft-darwin-amd64  ./cmd/ds-craft/
	GOOS=darwin  GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -trimpath -o dist/ds-craft-darwin-arm64  ./cmd/ds-craft/
	GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -trimpath -o dist/ds-craft-windows-amd64.exe ./cmd/ds-craft/
	@echo "Done. Binaries in dist/"

release: test cross
	@echo "Release $(VERSION) built successfully"
