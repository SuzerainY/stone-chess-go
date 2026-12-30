# Targets for CI, releases and OpenBench, which builds with `make EXE=<path>`.

EXE     ?= stone
GOAMD64 ?= v3
VERSION ?= $(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null || echo dev)
LINT    := go tool -modfile=tools/go.mod golangci-lint
LINTBIN := go tool -modfile=tools/go.mod -n golangci-lint
WASM    := GOOS=js GOARCH=wasm
V3      := GOAMD64=v3
BUILD   := go build -trimpath
RACE    := scripts/ci/race.txt

export GOEXPERIMENT := simd

.PHONY: build check check-pr lint vet fmt test test-plain test-race test-race-pr test-race-shard test-scripts \
	perft-deep perft-baseline bench wasm-bench wasm-test simd nnue-refresh pgo release clean

build:
	GOAMD64=$(GOAMD64) $(BUILD) -o $(EXE) ./cmd/stone

check: lint vet test perft-deep wasm-bench wasm-test simd nnue-refresh

check-pr: lint vet test-plain test-race-pr test-scripts perft-deep wasm-bench wasm-test simd nnue-refresh

lint:
	$(LINT) run ./...
	$(WASM) "$$($(LINTBIN))" run ./...

vet:
	go vet ./...
	GOOS=darwin GOARCH=arm64 go vet ./...
	GOOS=darwin GOARCH=arm64 go build ./...
	$(WASM) go vet ./...

fmt:
	$(LINT) fmt ./...

test: test-race test-scripts

test-plain:
	go test ./...

test-race:
	$(V3) go test -race ./...

test-race-pr:
	$(V3) go test -race $$(awk '!/^#/ && $$3 == "all" { print "./" $$2 }' $(RACE))
	awk '!/^#/ && $$3 ~ /^\^/ { print "./" $$2, $$3 }' $(RACE) | \
		while read -r pkg run; do $(V3) go test -race -run "$$run" "$$pkg" || exit 1; done

test-race-shard:
	test -n "$(SHARD)"
	$(V3) go test -race $$(awk -v shard="$(SHARD)" '!/^#/ && $$1 == shard { print "./" $$2 }' $(RACE))

test-scripts:
	sh scripts/ci/base_test.sh
	sh scripts/ci/check-bench_test.sh
	sh scripts/ci/changed-files_test.sh
	sh scripts/ci/check-pgo_test.sh
	sh scripts/ci/check-simd_test.sh
	sh scripts/ci/check-release_test.sh
	sh scripts/ci/check-position-types-release_test.sh
	sh scripts/ci/check-position-types-answers_test.sh
	sh scripts/ci/lane_test.sh
	sh scripts/ci/verdict_test.sh
	sh scripts/ci/wasm-bench_test.sh
	sh scripts/bot-start_test.sh
	sh scripts/check-games_test.sh
	sh scripts/check-starts_test.sh
	sh scripts/conversion-gate_test.sh
	sh scripts/evidence_test.sh
	sh scripts/fetch-book_test.sh
	sh scripts/gauntlet_test.sh
	sh scripts/ltc-batch_test.sh
	sh scripts/machine_test.sh
	sh scripts/match-nps_test.sh
	sh scripts/nps-ab_test.sh
	sh scripts/sprt_test.sh
	sh scripts/worktree-build_test.sh

perft-deep:
	go test -list '^TestPerftDeepSet$$' ./internal/board | grep -qx TestPerftDeepSet
	STONE_PERFT_DEEP=1 go test -count=1 -run '^TestPerftDeepSet$$' ./internal/board

perft-baseline: build
	sh scripts/perft-baseline.sh ./$(EXE)

bench: build
	./$(EXE) bench

wasm-bench: build
	$(WASM) $(BUILD) -o $(EXE).wasm ./cmd/stone
	sh scripts/ci/wasm-bench.sh ./$(EXE) ./$(EXE).wasm

wasm-test:
	PATH="$$(go env GOROOT)/lib/wasm:$$PATH" $(WASM) go test -run Wasm ./...

simd:
	$(V3) go vet ./...
	$(V3) "$$($(LINTBIN))" run ./...
	$(V3) go test ./internal/eval/nnue/...

nnue-refresh:
	go test -tags nnuerefresh ./internal/eval/nnue/...
	go test -tags nnuerefresh -count=1 -run '^TestBenchCountIsTheFingerprint$$' ./internal/bench

pgo:
	tmp=$$(mktemp -d) && . scripts/worktree-build.sh && . scripts/machine.sh && record_profile . "$$tmp/cpu.pprof" && \
	go run ./cmd/pgoclean "$$tmp/cpu.pprof" cmd/stone/default.pgo; \
	status=$$?; rm -rf "$$tmp"; exit $$status

release:
	mkdir -p dist
	GOOS=linux   GOARCH=amd64 GOAMD64=v3 $(BUILD) -o dist/stone-$(VERSION)-linux-amd64-v3       ./cmd/stone
	GOOS=windows GOARCH=amd64 GOAMD64=v3 $(BUILD) -o dist/stone-$(VERSION)-windows-amd64-v3.exe ./cmd/stone
	$(WASM) $(BUILD) -o dist/stone-wasm-$(VERSION)-js-wasm.wasm ./cmd/stone-wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/stone-wasm-$(VERSION)-wasm_exec.js

clean:
	rm -rf dist $(EXE) $(EXE).exe $(EXE).wasm
