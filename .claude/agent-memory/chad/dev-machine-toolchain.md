---
name: dev-machine-toolchain
description: Windows dev PC quirks that affect test runs and speed measurements (GOAMD64 default, Smart App Control now off, mutant scripting, CI triggers)
metadata:
  type: project
---

On the Windows dev PC (checked 2026-12-06, go1.27.4, Ryzen 7 5800X): `go env GOAMD64` is `v1`, while the Makefile and releases use `v3`.

**Why:** a bench or NPS figure built without `GOAMD64=v3` is not comparable to release builds or to CI's `make build`.
**How to apply:** set `GOAMD64=v3` and `-trimpath` explicitly for every NPS measurement on this machine, and state it in the report.

Smart App Control (SAC) was turned off on 2026-12-06 by the user's decision, after it had blocked most test binaries, fuzz workers and built `stone.exe` files. The old workarounds are retired: fresh `GOTMPDIR` folders, `(cached)` evidence, and `go run` harnesses (which were blocked too).

**How to apply:** run `go test` and `stone.exe` directly. If "An Application Control policy has blocked this file" ever reappears, for example because a Windows update turned SAC back on, stop and tell Angela. Don't work around it.

Mutation runs: a sed mutant whose pattern contains the delimiter (`|=` with `s|...|`) silently fails to apply, and the run then passes on unmutated code. That looks like a surviving mutant. Use perl and `cmp` the file against a backup before each run, and print "NOT APPLIED" if they are identical.

The commit-msg hook rejects a first line over 72 characters. On 2026-12-06 a rejected commit was chained with `;` to push, checkout and merge commands, which then ran on the wrong state. They were harmless no-ops that time. Chain anything after `git commit` with `|| exit 1`, and assert the branch name before each step.

GOAMD64=v3 release binaries (go1.27.4 `runtime/asm_amd64.s`, `rt0_go`): before any Go code runs, CPUID/XGETBV check v2 (SSE3, SSSE3, CX16, SSE4.1/4.2, POPCNT, LAHF) plus AVX, AVX2, BMI1, BMI2, F16C, FMA, LZCNT, MOVBE, OSXSAVE and OS YMM state. On failure it writes "This program can only be run on AMD64 processors with v3 microarchitecture support." to stderr and exits 1, so no SIGILL; a GUI may only show the engine failing to start. Roughly Intel Haswell (2013) and AMD Excavator (2015) onward; many pre-2020 Pentium, Celeron and Atom chips lack AVX.

`FuzzParseFEN -fuzztime=60s` runs 16 workers at about 449k execs/s.

CI (`.github/workflows/ci.yml`) runs only on `pull_request` and pushes to `main`, so pushing a feature branch produces no test evidence until a PR is opened.
