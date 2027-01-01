---
name: go-compiler
description: Go 1.27.4 inliner, PGO, assembly and build facts read from source or measured; recheck on a Go upgrade
metadata:
  type: reference
---

**Inliner**
- Budget 80; a call that isn't inlined costs 57, so a wrapper containing one rarely inlines. Functions with `defer`, `go` or `recover` never do. A caller over 5,000 nodes takes only callees of cost 20 or less.
- PGO raises the budget to 2,000 for hot call sites only. It adds no block layout beyond aligning hot loops.
- `-gcflags=-m=2` prints costs; check with `-pgo=off`, because PGO changes "can inline". It is replayed from the build cache, so cheap.
- `-d=pgodebug=1` names the hot call sites.
- Passing a value in can bring a function under budget: `soleBlockers` went from 82 to 66 given the occupancy.

**PGO**
- **One build proves nothing about inlining.** `negamax` inlined into `moves` in two of four builds of one commit, each from its own profile, with no measurable difference in speed. Its cost moved between 1,023 and 2,034.
- `go build -pgo` reads only pprof, not the preprocessed text format.
- The profile matches functions by import path. The /v2 rename with the old profile cut pgodebug hot lines from 474 to 87; rewriting the string table (pgoclean's walk) restored identical -m output.
- With `-trimpath`, the profile's base name goes into the binary, so the same profile under another name gives different bytes.

**What each Go choice costs on the bench** (main 490616f, 9 paired runs beside the bot, SD 6-9% a pair, 2026-12-23): `-gcflags=all=-B` +1.0%, so bounds checks are gone from the hot code; `-pgo=off` -5.5%; GOAMD64=v1 -11%; GOMAXPROCS=1 0%. The profile's morestack/gopreempt chain (4%) didn't show as a cost.

**Builds**
- The same commit, toolchain, flags and profile give the same bytes in any directory, so a hash proves "shipped = tested".
- An untracked file in the tree adds `+dirty`. Build outside it.

**Code generation**
- Entries of a package-level `var` array are loaded from memory even for a constant index, because Go treats the array as mutable. Only constants fold. `Bitboard.Shift` pays this.
- A slice parameter added to share a hot generator cost 2.5%.
- An array of 2+ elements never travels in registers; a struct of up to 9 words does. Eval's pawn defects as a returned `[5]int`, twice through calls, cost 47 ns per Evaluate in overlapping MOVUPS copies; a returned struct of four bitboards cost 17 (2026-12-21).
- A call through a function-value table leaks its pointer arguments: a local passed by `&` escapes and allocates on every call. Board's `IsLegal` did this with a table by move kind; an exhaustive `switch` fixed it.
- An index of a `uint8` enum type only drops its bounds check when the table has 256 entries. Build a derived per-type table once instead.

**Assembly and SIMD**
- A call to user assembly costs about 1.1 ns and never inlines. The lint and `go test` skip the asmdecl check; only `go vet` runs it.
- `archsimd` has the multiply-add, saturating multiply-add, min, max and shift operations that an int16 accumulator and a one-layer output need. On AVX2 it has no int16-to-int8 pack, and it has no VNNI operation.
- It trails assembly: one instruction per address, no unrolling (unrolling in source was slower).
- Load from pointers to fixed-size arrays: slice loads keep a length check.
- pprof samples on the instructions just after a CALL are skid from the callee, not a cost there. Returning a 64-byte struct showed 0.78 s at the copy; loading it in place gave 0 ns in BenchmarkEvaluate (2026-12-19).
- GOAMD64=v3 lets the compiler fuse float multiply-adds (FMA), so exact float tests can differ in the last digit: the texel exact-loss test failed at v3 only. An explicit `float64(a*b)` rounds and forbids fusion (the spec says so); the race fix ca2c946 uses it so the suite passes at both.
