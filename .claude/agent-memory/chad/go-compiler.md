---
name: go-compiler
description: Go 1.27.4 inliner, PGO, assembly and build facts read from source or measured; recheck on a Go upgrade
metadata:
  type: reference
---

**Inliner**
- Budget 80; a call that isn't inlined costs 57, so a wrapper containing one rarely inlines. Functions with `defer`, `go` or `recover` never do. A caller over 5,000 nodes takes only callees of cost 20 or less.
- PGO raises the budget to 2,000 for hot call sites only. It adds no block layout beyond aligning hot loops.
- `-gcflags=-m=2` prints costs; check with `-pgo=off`, because PGO changes "can inline". The output is replayed from the build cache, so it is cheap to run.
- `-d=pgodebug=1` names the call sites allowed by the hot budget.
- Passing a value in can save a load and bring a function under budget: `soleBlockers` went from 82 to 66 when given the occupancy.

**PGO**
- **One build proves nothing about inlining.** `negamax` inlined into `moves` in two of four builds of one commit, each from its own profile, with no measurable difference in speed. Its cost moved between 1,023 and 2,034.
- `go build -pgo` reads only pprof, not the preprocessed text format.
- With `-trimpath`, the profile's base name goes into the binary, so the same profile under another name gives different bytes.
- A pprof from `go test` names the test binary's temporary path, which can hold an account name; `cmd/pgoclean` removes it.

**Builds**
- The same commit, toolchain, flags and profile give the same bytes in any directory, so a hash proves "shipped = tested".
- An untracked file in the tree adds `+dirty`. Build outside it.
- `GOAMD64=v3` binaries check the CPU first and exit 1 with a message on an older one, so a GUI only sees an engine that won't start.

**Code generation**
- Entries of a package-level `var` array are loaded from memory even for a constant index, because Go treats the array as mutable. Only constants fold. `Bitboard.Shift` pays this.
- A table held by value saves a pointer load and a nil check against a pointer to it.
- A slice parameter added to share a hot generator cost 2.5%.
- Calling a shared helper twice instead of one loop cost `IsDraw` 1 ns of 6.
- A call through a function-value table leaks its pointer arguments: a local passed by `&` escapes and allocates on every call. Board's `IsLegal` did this with a table by move kind; an exhaustive `switch` fixed it.

**Assembly and SIMD**
- A call to user assembly costs about 1.1 ns and never inlines. The lint and `go test` skip the asmdecl check; only `go vet` runs it.
- `archsimd` has the multiply-add, saturating multiply-add, min, max and shift operations that an int16 accumulator and a one-layer output need. On AVX2 it has no int16-to-int8 pack, and it has no VNNI operation.
- It trails assembly because each address takes its own instruction and loops aren't unrolled. Unrolling in source made it slower.
- Load from pointers to fixed-size arrays: slice loads keep a length check.
