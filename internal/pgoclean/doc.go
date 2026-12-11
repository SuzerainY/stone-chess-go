// Package pgoclean removes the directories of absolute paths from a CPU
// profile, so the PGO profile committed as cmd/stone/default.pgo names no
// directory of the machine that recorded it, such as a user's home.
//
// A profile is a gzipped protocol buffer (pprof's profile.proto). Every
// string it holds, file names included, sits in one table: field 6 of the
// top-level message, a repeated string. Clean copies every other field byte
// for byte and rewrites only the strings that start with an absolute path,
// "/" or "\" or a drive letter, to what follows their last separator:
// "C:\Windows\Temp\bench.test.exe" becomes "bench.test.exe". The table's indices
// don't change, so every reference into it stays valid. go build reads only
// function names, lines and sample weights from the profile, so the result
// optimises exactly as the original does. A build with -trimpath already
// records module-relative source files; what is left is the executable and
// libraries that the operating system mapped.
//
// The input is a file the toolchain wrote, but Clean still returns an error
// for any malformed field instead of trusting lengths.
package pgoclean
