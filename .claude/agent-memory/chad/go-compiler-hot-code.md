---
name: go-compiler-hot-code
description: go1.27.4 inliner/PGO/alignment/asm-ABI facts, measured PGO gain (+10.4%), -m=2 inline report, lint lacks asmdecl, profile staleness check, check-bench STC skip (2026-12-11)
metadata:
  type: reference
---

Read from `C:\Program Files\Go\src\cmd` (go1.27.4) on 2026-12-10:
- Inliner (`compile/internal/inline/inl.go`): budget 80; a non-inlined call costs 57; functions containing `defer`, `go` or `recover` never inline; callers over 5000 nodes ("big") only take inlinees of cost ≤ 20. Functions with SIMD params get 3× budget, closures capturing SIMD values 16×.
- PGO: hot call sites (top 99% CDF of edge weight) may inline callees up to cost 2000, but never into a big caller; devirtualises interface and func-value calls (`PGODevirtualize=2`); aligns loop headers of PGO-hot functions to 64 B when ≤ 31 B remain in the line (`AlignHot`, amd64 only). No profile-driven block layout beyond that.
- Without PGO no loop is aligned (`maxLoopPad = 0` in obj/x86/asm6.go); functions are 32-byte aligned (link/internal/amd64 `funcAlign`).
- amd64 leaf functions with frames under StackSmall (128 B) become NOSPLIT automatically, Go and asm alike (obj6.go).
- ABI selectors (`<ABIInternal>`) in asm are runtime-only; user asm is ABI0, reached through a compiler wrapper. Measured: empty asm call 1.33 ns vs 0.27 ns loop overhead, so about 1.1 ns per call. Asm never inlines.
- GOAMD64=v3 changes: TZCNT/LZCNT without CMOV fix-ups, ANDN/BLSI/BLSR/BLSMSK, SHLX/SARX loads, MOVBE, FMA fusion; v2+ makes POPCNT unconditional.
- `make` with a variable size stays on the stack up to 32 B (`VariableMakeThreshold`); explicit vars up to 128 KB, implicit 64 KB.

Measured 2026-12-10 (origin/main e6856d5, 5800X, GOAMD64=v3, Defender scanning, shared machine): `stone bench` 13,333,455 nodes; no-PGO median 6.20 Mnps, PGO from a 20× bench-test CPU profile 6.85 Mnps, **+10.4%, 7/7 interleaved pairs faster**. Cause: AGENTS.md size limits split move generation into helpers of cost 82–445 (makeNormal, addKnightMoves, generate...), none inlined without PGO.

**How to apply:** PGO is the first and cheapest perf item; re-profile when hot code moves. Keep hot helpers under cost 80 where it is natural, check with `-gcflags=-m=2`. Related: [[code-placement-noise]], [[nnue-kernel-cost]].

Committing a PGO profile (2026-12-10, PR build/pgo-default-profile):
- `go build -pgo=<file>` always runs `go tool preprofile` on the file (cmd/go/internal/work/action.go), and preprofile reads only pprof. A "GO PREPROFILE V1" text file, path-free and diffable, fails with "unknown wire type: 7", although the compiler itself accepts that format.
- A pprof from `go test -cpuprofile` holds absolute paths. `-trimpath` removes the source paths, but the mapping still names the test binary where `go test` ran it (GOTMPDIR, the user's Temp on Windows, so the account name). DLL mappings are generic C:\WINDOWS paths.
- `go test -o <dir>/` copies the binary there but still runs it from the build cache.
- With `-trimpath` and an auto-selected `default.pgo`, `go version -m` shows `build -pgo=default.pgo`.
- Is a committed profile stale after a merge? If `git diff --stat <profile's base> HEAD` touches no engine package, it is exact. To check names, `go tool pprof -raw default.pgo` prints a Locations section with full function names; grep each hotFunctions entry as `<module>/internal/<pkg>.<name>` exactly (2026-12-11: all 44 present).
- A text regex over every tracked file hits the gzipped profile by chance (a tilde-slash pair in compressed bytes, 2026-12-11); the home-path rule now skips files holding a NUL byte.
- Builds are reproducible: at 25fdd84 with go1.27.4, `make build`'s and `make release`'s windows commands gave the exact SPRT binary from worktree-build.sh (SHA-256 6eaa41b4…). Same commit, toolchain, -trimpath and GOAMD64 means the same bytes, so "ship = tested" can be proved by hash.
- PGO bias in A/B builds: both sides auto-use their own tree's committed default.pgo, so code a PR adds runs without profile help while the base fits its profile exactly. Adopted 2026-12-11 (tools/sprt-fresh-pgo): record_profile gives each SPRT side a fresh profile, recorded at idle, and make pgo uses the same function. A 20-run profile takes about 36 s on the 5800X. Not yet measured: the NPS spread between fresh profiles of one commit (`nps-ab.sh --fresh-pgo HEAD out HEAD`).
- `scripts/ci/check-bench.sh` exits before parsing `STC:` when base and head bench match, so an unchanged-bench PR's STC line is never validated by CI. To check one, rerun with the description's `Bench:` line and head set to another count.

Inline report and assembly tooling (2026-12-10, go1.27.4, test/inlined-hot-functions):
- `go build -gcflags=-m=2` output is replayed from the build cache on a hit, byte-identical, so a test that parses it costs 0.13 s warm; 3.5 s with an empty GOCACHE (std deps compile). Header lines `# <importpath>` precede each package's diagnostics; paths print as `internal\chess/x.go` on Windows.
- `-m=2` gives `can inline F with cost N as: ...` and `cannot inline F: <reason>`; `-m=1` has no costs. PGO raises "can inline" for hot functions, so check with `-pgo=off`.
- Costs of the 44 hot helpers were identical for linux/windows/darwin amd64, darwin/arm64 and GOAMD64=v3. Near budget: orderKey 76, GenerateLegal 70, repetition 65, InCheck 64; TT `probe` 78 at 4ef1e13.
- golangci-lint (pinned in tools/go.mod) does not report asmdecl findings: a wrong `b_base+32(FP)` failed `go vet` and passed the lint. `go test`'s vet subset skips asmdecl too, so asm needs an explicit `go vet ./...`.
- Bench profiles on Windows show 2.2–2.9% under `runtime.morestack → newstack → gopreempt_m → goschedImpl → wakep → startm → semawakeup` (main 2.2%, TT branch 2.9%, 2026-12-11): sysmon preempts the one long-running search goroutine every 10 ms and the requeue wakes an idle M. 290 ms over ~1460 preemptions is ~200 µs each, implausible for SetEvent, so it may be a Windows profiler artifact. Unverified; check on Linux or with GOMAXPROCS=1 before treating it as a perf lead.
