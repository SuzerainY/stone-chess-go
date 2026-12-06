// Package version reports the engine's name and version.
package version

import (
	"runtime/debug"
	"strings"
)

// Name is the engine name reported over UCI.
const Name = "Stone"

// Author is the author string reported over UCI.
const Author = "the Stone Chess authors"

// version is set at build time from `git describe`:
//
//	go build -ldflags "-X github.com/SuzerainY/stone-chess-go/internal/version.version=v0.1.0" ./cmd/stone
//
// The Makefile does this. Without it, String falls back to the VCS
// revision that the Go toolchain stamps into the binary.
var version string

// String returns the version without a leading "v", for example "0.4.0",
// "0.4.0-12-gabc1234", or "dev-abc1234-dirty" for a build without ldflags.
func String() string {
	if version != "" {
		return strings.TrimPrefix(version, "v")
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	var rev string
	var dirty bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return "dev"
	}
	if len(rev) > 7 {
		rev = rev[:7]
	}
	v := "dev-" + rev
	if dirty {
		v += "-dirty"
	}
	return v
}

// Full returns the name and version, for example "Stone 0.4.0".
func Full() string {
	return Name + " " + String()
}
