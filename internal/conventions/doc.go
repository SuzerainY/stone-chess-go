// Package conventions enforces the repository rules in AGENTS.md as tests:
// where Go code lives, which comments are allowed, the package dependency
// layers and banned catch-all names. It also checks that the committed PGO
// profile names no user directory, because the repository holds no user paths.
//
// The layers table in conventions_test.go is the architecture. A new package
// must be added to it, listing the internal packages it may import.
package conventions
