// Package conventions enforces the repository rules in AGENTS.md as tests:
// where Go code lives, which comments are allowed, the package dependency
// layers, banned catch-all names, home-directory paths, the hot functions
// that must stay inlinable, the race list and the Go toolchain.
//
// The layers table in conventions_test.go is the architecture. A new package
// must be added to it, listing the internal packages it may import.
//
// The home-directory rule reads the files git tracks, so it needs git. Files
// git ignores, such as personal settings and local agent memory, may hold
// machine paths. It reads text only: a file holding a NUL byte is binary, as
// git judges it, and a match in compressed bytes is noise. The committed PGO
// profile, which is binary, has its own test: it decompresses the profile and
// checks that it names no user directory.
//
// The race list, scripts/ci/race.txt, puts every package in one shard of
// the race-detector run on main and says what of it races on a pull request:
// all of it, the tests a -run pattern names, or none. A package whose own code
// starts a goroutine must race on pull requests unless the list names it a
// tool, and a test that starts one must race too, so new concurrency cannot
// lose its race coverage unnoticed. A goroutine is a go statement or a call
// of a method named Go, as sync.WaitGroup has. The browser's tests never run
// under the race detector, so they are left out, and a -run pattern must
// name at least one test, because go test passes when it names none.
//
// The toolchain rule holds CI to the Go version that go.mod's toolchain line
// names. That line only upgrades: under the default GOTOOLCHAIN=auto a newer
// Go builds with itself, so a runner with a later patch would build releases
// that no longer match go.mod. Every workflow that sets up Go therefore sets
// GOTOOLCHAIN to that version in its top-level env, and names it nowhere
// else, so no job overrides it. tools/go.mod names the same toolchain.
//
// The release-tag rule keeps a build's name a release's: the Makefile's
// default VERSION comes from git describe matching only tags that start
// "v" and a digit, so a tag that marks something else, such as a version of
// the position-type list, never names a binary. The test runs the Makefile's
// own describe flags in a new repository holding both kinds of tag.
//
// The experiment rule makes what ships run the AVX2 kernels: every workflow
// that sets up Go sets GOEXPERIMENT to simd in its top-level env, and the
// Makefile exports it to every target, each naming it nowhere else, so no
// job or target builds without it. A plain go command without it still
// builds and tests the scalar kernels, as arm64 and amd64 below v3 always
// do.
//
// The inlining rule reads the compiler's own verdicts from
// go build -gcflags=-m=2 on the hot functions' packages, so it needs the go
// command, which go test puts on PATH. It builds with -pgo=off: PGO raises the
// inline budget of functions its profile marks hot, so a function that fits
// only under PGO would pass, yet not inline in tests, tools or a build without
// the profile. It builds for amd64 at x86-64-v3 with GOEXPERIMENT=simd, on any
// host, because that is the build the releases ship and the bench profile is
// recorded from: the net's SIMD kernels exist only there, and their scalar
// fallbacks, which other builds use, are not what the profile measures. A
// function is named by its package's path below internal/, as eval/nnue.row,
// so packages that share a last element stay apart.
package conventions
