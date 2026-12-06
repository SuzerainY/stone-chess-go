# Stone Chess

Stone is a UCI chess engine written in Go. It is built to play blitz and rapid on Lichess as a BOT, and aims for 2700 human-equivalent strength. See the [roadmap](RoadMap.md) for the plan and the current phase.

**Status:** Roadmap Phase 0. The engine speaks UCI but cannot play yet.

## Building

Requires Go 1.27. `go.mod` pins the exact toolchain version, and the `go` command downloads it if needed.

```sh
# Any platform
go build -o stone ./cmd/stone        # stone.exe on Windows

# With make (Linux, macOS, CI, OpenBench): stamps the version from git and targets x86-64-v3 (AVX2)
make                    # builds ./stone
make EXE=path/to/stone  # OpenBench-style build
make release            # linux and windows binaries in dist/
```

## Running

```sh
./stone          # speaks UCI on stdin/stdout; use it from any UCI GUI or lichess-bot
./stone bench    # runs the fixed benchmark and prints "<nodes> nodes <nps> nps"
```

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) sets out branch names, commit messages, the testing each change needs, versions and releases. After cloning, turn on the commit-message hook:

```sh
git config core.hooksPath .githooks
```

## Ground rules

- **Licence:** MIT ([LICENSE](LICENSE)).
- **Original code:** Stone takes ideas and techniques from other engines and the chess programming literature, but never their code.
- **Training data:** neural networks are trained only on public-domain (CC0) data and Stone's own games ([roadmap](RoadMap.md), P4).
