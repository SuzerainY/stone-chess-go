// Package conventions enforces the repository rules in AGENTS.md as tests:
// where Go code lives, which comments are allowed, the package dependency
// layers, banned catch-all names and home-directory paths.
//
// The layers table in conventions_test.go is the architecture. A new package
// must be added to it, listing the internal packages it may import.
//
// The home-directory rule reads the files git tracks, so it needs git. Files
// git ignores, such as personal settings and local agent memory, may hold
// machine paths.
package conventions
