// Package conventions enforces the repository rules in AGENTS.md as tests:
// where Go code lives, which comments are allowed, the package dependency
// layers, banned catch-all names, home-directory paths and the hot functions
// that must stay inlinable.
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
// The inlining rule reads the compiler's own verdicts from
// go build -gcflags=-m=2 on the hot functions' packages, so it needs the go
// command, which go test puts on PATH. It builds with -pgo=off: PGO raises the
// inline budget of functions its profile marks hot, so a function that fits
// only under PGO would pass, yet not inline in tests, tools or a build without
// the profile.
package conventions
