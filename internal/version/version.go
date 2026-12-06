package version

import (
	"runtime/debug"
	"strings"
)

const (
	Name   = "Stone"
	Author = "the Stone Chess authors"
)

func String() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}

func Full() string {
	return Name + " " + String()
}
