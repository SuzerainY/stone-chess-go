# Build targets for CI, releases and OpenBench.
# OpenBench builds engines with `make EXE=<output path>`; keep that working.
# On Windows without make, use: go build -o stone.exe ./cmd/stone

EXE     ?= stone
GOAMD64 ?= v3
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PKG     := github.com/SuzerainY/stone-chess-go
LDFLAGS := -s -w -X $(PKG)/internal/version.version=$(VERSION)
BUILD   := go build -trimpath -ldflags "$(LDFLAGS)"

.PHONY: build test vet fmt-check bench release clean

build:
	GOAMD64=$(GOAMD64) $(BUILD) -o $(EXE) ./cmd/stone

test:
	go test ./...

vet:
	go vet ./...

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

bench: build
	./$(EXE) bench

# Release binaries (CONTRIBUTING.md, section 7).
release:
	mkdir -p dist
	GOOS=linux   GOARCH=amd64 GOAMD64=v3 $(BUILD) -o dist/stone-$(VERSION)-linux-amd64-v3       ./cmd/stone
	GOOS=windows GOARCH=amd64 GOAMD64=v3 $(BUILD) -o dist/stone-$(VERSION)-windows-amd64-v3.exe ./cmd/stone

clean:
	rm -rf dist $(EXE) $(EXE).exe
