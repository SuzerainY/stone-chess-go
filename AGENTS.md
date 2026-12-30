# AGENTS.md

Stone is a UCI chess engine in Go, aiming for the top 100 of the CCRL Blitz and 40/15 rating lists on one CPU. The plan is in [docs/roadmap.md](docs/roadmap.md); branches, commits, testing evidence and releases are in [CONTRIBUTING.md](CONTRIBUTING.md). These rules apply to every change, by people and agents alike, and the parts that can be checked are enforced by tests and lint.

## Commands

Every command runs with `GOEXPERIMENT=simd`, as the Makefile and CI set it, so builds and tests use the AVX2 kernels that ship: set it once per shell (`export GOEXPERIMENT=simd`, or `$env:GOEXPERIMENT = "simd"` in PowerShell). Without it the scalar kernels build and pass the same tests.

| Task | Command |
|---|---|
| Test, including the repository rules | `go test ./...` |
| Lint, including the format check | `go tool -modfile=tools/go.mod golangci-lint run ./...` |
| Lint the browser build | `GOOS=js GOARCH=wasm "$(go tool -modfile=tools/go.mod -n golangci-lint)" run ./...` |
| Vet, here, for arm64 and for the browser | `go vet ./...`, `GOOS=darwin GOARCH=arm64 go vet ./...` and `GOOS=js GOARCH=wasm go vet ./...` |
| Format | `go tool -modfile=tools/go.mod golangci-lint fmt ./...` |
| Build | `GOAMD64=v3 go build -o stone ./cmd/stone` (`stone.exe` on Windows) |
| Vet, lint and test the AVX2 kernels' build (`GOAMD64=v3`) | `make simd` |
| Bench | `./stone bench` |
| Check the browser build's bench count against the native one, under Node | `make wasm-bench` |
| Run the browser build's tests under Node | `make wasm-test` |
| Refresh the PGO profile (release gate) | `make pgo` |
| What CI runs on a pull request (Linux, macOS) | `make check-pr` |
| Everything CI runs on `main` and nightly, with every package under the race detector (Linux, macOS) | `make check` |

A change is finished when tests, vet and lint pass with zero findings. CI runs the same commands.

## Layout

```
cmd/stone/         the engine's entry point only: connects stdin and stdout to uci
cmd/stone-wasm/    the engine's entry point in a browser's web worker: connects its messages to uci
cmd/<tool>/        testing and data tools, one binary each; logic beyond a small main goes in internal/<tool>/
internal/
  chess/           (Phase 1) squares, pieces, colours, bitboards, moves, attack tables
  board/           (Phase 1) position, FEN, Zobrist keys, make/unmake, legal move generation, perft
  eval/            (Phase 2) static evaluation; eval/nnue/ from Phase 5, with the embedded net file
  search/          (Phase 2) search, transposition table, move ordering, time management
  bench/           the fixed benchmark whose node count is the Bench fingerprint
  uci/             the UCI loop: the only place the engine's input is parsed; tools reuse its position parser
  positiontypes/   position types: names a position's types from its board alone, for the tools and the papers
  training/        what cmd/training runs, one package a job: openings/ makes and checks our opening book
  version/         engine name and the version Go stamps from git
  conventions/     tests that enforce this file
docs/              roadmap and long-form documents; experiments/ holds the rules of our experiments
scripts/           shell scripts for CI and testing
tools/             a separate Go module that pins development tools
.claude/           Claude Code team agents (agents/), project settings, agent memory (agent-memory/)
train/             (Phase 5) bullet training configuration
```

Packages marked with a phase are created in that phase, not before. Go code lives only under `cmd/` and `internal/`. Tools are not part of the engine: the engine never imports them, and they never change the bench count.

Nothing in the repository is tied to one machine. It holds no home-directory paths, and anything outside it, such as fastchess, an opening book or a releases folder, is passed in as an argument or an environment variable.

## Architecture

Packages form layers. A package imports only packages below it, and the standard library. There are no third-party Go dependencies.

```
cmd/stone, cmd/stone-wasm → uci → bench → search → eval → board → chess
                                └→ version
```

The exact table is `layers` in [internal/conventions/conventions_test.go](internal/conventions/conventions_test.go). A new package is added to that table in the same change, listing what it may import.

A tool under `cmd/` sits above the engine, beside `cmd/stone`, and imports only the packages its row in the table lists.

## Finding related code

- A package's purpose and invariants are in its `doc.go`. Read it first.
- One concept per file, named after the concept: `fen.go`, `zobrist.go`, `tt.go`.
- Tests sit beside the code they test: `fen.go` and `fen_test.go`. Benchmarks go in the same test file. Test data goes in the package's `testdata/`.
- No catch-all names for packages or files: `util`, `utils`, `common`, `helper`, `helpers`, `misc`, `shared`, `base`, `lib`.

## Comments

Go code has no comments except:
- the package doc comment, in `doc.go`: what the package owns, its invariants, and any non-obvious constraint with its reason;
- `//go:` directives.

Everything else is said with names, types and tests:
- a named constant instead of a magic number;
- a named function instead of a comment explaining a block;
- a test instead of "do not change this".

No TODOs, no commented-out code, no `//nolint`. Non-Go files (YAML, shell, Makefile) have at most a one-line purpose comment.

Go assembly (`.s` files) follows the Go rule: its only comments are `//go:build` lines. `#define` names constants, and arguments keep the names of their Go declaration, such as `a_base+0(FP)`.

## Code standards

**Design the edge cases away; don't branch on them.**
- Validate once, at the boundary (UCI commands, FEN strings). Inside the engine, types guarantee validity: no defensive checks, no "can't happen" branches.
- Make invalid states unrepresentable: typed `Square`, `Piece`, `Color` and `Move`, with packed values behind accessors.
- Use tables and masks instead of `if` and `switch` chains. For example: size tables so a "no square" sentinel has a valid entry and lookups need no guard; update castling rights with a mask per square; index by colour instead of writing code twice, once per side.
- Write each search heuristic or pruning rule as a small named function, so the search reads as a list of them.

**Errors**
- Return errors and wrap them with context, such as `fmt.Errorf("parse fen %q: %w", s, err)`. Handle them at the boundary.
- Never ignore an error. Never use `panic` or `recover`. Only `main` logs or exits.

**Structure**
- No package-level mutable state. Precomputed tables are package-level values built by functions, never in `init()`.
- No interface until a second implementation exists. No speculative options, parameters or abstractions.
- Every `switch` on an enum lists every case.

**Limits** (set in [.golangci.yml](.golangci.yml)): cyclomatic complexity 10, cognitive complexity 15, `if` nesting 3, functions at most 50 lines and 30 statements, lines at most 120 characters.
- If code doesn't fit within a limit, restructure the code.
- Never suppress a finding or loosen a rule to land a change. Changing a rule is a separate PR that explains why.

**Performance**
- The search allocates nothing on the heap. Tests check this with `testing.AllocsPerRun`. The one exception is a browser build's pause, under WebAssembly below.
- Hot functions stay within the compiler's inline budget without PGO. `hotFunctions` in [internal/conventions/inline_test.go](internal/conventions/inline_test.go) names them, from the bench profile, and the test fails when one stops inlining. Restructure the function; remove it from the list only when a profile shows it is no longer hot.
- Back speed claims with bench NPS figures ([CONTRIBUTING.md](CONTRIBUTING.md), section 4).

**Assembly** ([roadmap](docs/roadmap.md), P8)
- Hand-written assembly replaces a Go kernel only when the kernel is at least 5% of the bench CPU profile, the projected bench gain (its share × (1 − 1/speed-up)) is at least 3%, and what it computes is frozen: for a net kernel, the current release net's architecture, unchanged through one retraining generation. The one exception is a stub of a few instructions that Go cannot emit, such as the transposition table's prefetch.
- `<concept>_amd64.s` holds the assembly and `<concept>_amd64.go` its declarations, each marked `//go:noescape` so its arguments stay on the stack. The Go version keeps its own name in `<concept>.go`, and `<concept>_other.go` (`//go:build !amd64`) uses it on every other architecture, so arm64 builds, such as macOS on Apple silicon, need no assembly. Assembly that needs more than x86-64-v1, such as AVX2, builds under `//go:build amd64.v3` instead, with `!amd64.v3` on the fallback, and its tests run with `GOAMD64=v3`.
- A fuzz test beside it, seeded with the edge cases, checks that the assembly and the Go version agree bit for bit. A stub with no result, such as a prefetch, has a test that calls it.
- `go vet ./...` passes: its asmdecl check holds the assembly's argument names, offsets and frame size to the Go declaration. The lint does not run that check.
- Each lands as its own `perf` change, with the evidence CONTRIBUTING.md section 4 asks of one: the `NPS:` trailer from `scripts/nps-ab.sh`, and an STC SPRT where that section requires it. A kernel's description also gives its profile share and projected gain.

**WebAssembly** ([roadmap](docs/roadmap.md), Phase 5)
- Code that only a browser build needs, such as `syscall/js`, goes in `<concept>_wasm.go` under `//go:build js && wasm`. `<concept>_other.go` (`//go:build !(js && wasm)`) holds what every other target runs, so the native build never sees `syscall/js`.
- Where the native version must cost nothing, it is an empty method on a zero-size type, and the change shows that the native machine code of the functions that call it is unchanged.
- A wasm search allocates only when it pauses for the browser: 5 objects a pause, all inside `syscall/js`, with at most about 60 pauses a second. Between pauses it allocates nothing, and a test checks this.
- The wasm files' tests run as a `GOOS=js GOARCH=wasm` build under Node, and vet and lint run for that target as well, because the native run does not see those files.
- Every test in a `_wasm_test.go` file has `Wasm` in its name, because `make wasm-test` runs `go test -run Wasm ./...`; a test in `internal/conventions` checks this.

## Tests

- Tests are the specification. Every behaviour has a test, and each test's name states the behaviour, for example `TestQuitStopsReading`.
- Move generation is specified by the perft suite.
- Make/unmake must restore the position and hash exactly; property tests check this.
- Boundary parsers (UCI, FEN) get fuzz tests.
- Use table-driven tests when cases share a shape.

## Team

Work is done by three roles. In Claude Code they are agents in `.claude/agents/`, and every session starts as Angela.

| Role | Brings | Engaged on |
|---|---|---|
| **Angela**, product lead | Organisation, research, open collaboration; decides what is built and when | Every session; frames each problem and makes the decisions |
| **Murphy**, grandmaster consultant | Chess truth; "will this help Stone Chess achieve world-class performance?" | Every decision |
| **Chad**, lead developer | Code quality, low-level performance, measurement | Every design, implementation and review |

Every decision considers both the chess view and the engineering view. Disagreements are passed between the two openly before a decision is made. The user owns the project and can overrule any decision.

## Workflow

- Branches, commit messages and PRs follow [CONTRIBUTING.md](CONTRIBUTING.md) sections 2–5. Turn on the commit-msg hook once per clone: `git config core.hooksPath .githooks`.
- Every PR description ends with `Bench: <nodes>` from `stone bench`. A change that alters the count needs SPRT evidence, unless it changes only the bench itself (CONTRIBUTING.md section 4).
- Keep a change to one idea. Leave no stray files, debug output or dead code.
