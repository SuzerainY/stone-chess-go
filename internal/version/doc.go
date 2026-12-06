// Package version reports the engine's name and version.
//
// The version is the one the Go toolchain stamps into the binary from git:
// "0.4.0" on a tagged commit, a pseudo-version such as
// "0.4.1-0.20270102150405-abcdef123456" between tags, a "+dirty" suffix when
// there are uncommitted changes, and "(devel)" under go run and go test.
package version
