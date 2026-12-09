// Package gauntlet prepares the reference-engine gauntlet
// (roadmap P6, Phase 3): Stone plays each anchor, an engine with a published
// CCRL Blitz rating, in its own fastchess block. It is a tool package: the
// engine never imports it, and it runs other engines only as separate
// processes, through uciclient.
//
// The engine list. A tab-separated file kept outside the repository, because
// it holds paths. Its first line is the header
// "name, ccrl, error, sha256, path, options" (tab-separated), then one row per
// engine: name, CCRL Blitz rating, the CCRL error (95%), the SHA-256 of the
// binary, its absolute path, and then any number of UCI options, one
// Name=value per column. The first row is Stone, with empty ccrl, error,
// sha256 and path: the gauntlet builds Stone itself. Every other row is an
// anchor, and there must be at least one. CRLF line ends are accepted. Names
// are unique without regard to case, an option is set at most once per row,
// and every error names its line.
//
// Paths. Every engine path, Stone's binary included, must be absolute and
// free of spaces. fastchess 1.8.3 on Windows starts an engine with
// CreateProcess and an unquoted command line, so a space would make Windows
// guess where the program name ends and pass the rest to the engine as
// arguments.
//
// Prepare reads the list and checks every engine before any game, because
// fastchess only warns about an option it cannot set and then plays on at
// the engine's default (Halogen 3.0 would play at a 1 MB Hash). Each
// anchor's binary must match its SHA-256, and every engine, Stone included,
// must accept each of its options through uciclient.SetOption within 10 s.
// The SHA-256 names the binary, so the list's name is only the name in the
// games and is not compared with the engine's "id name", which some engines
// garble (Halogen 3.0 sends "id name Halogen3.0 author Kieren Pearson").
// Prepare reports every engine that
// fails, not only the first. Only when all pass does it write the fastchess
// arguments, one per line, to stone.args and to anchor-<slug>.args for each
// anchor, and return the slugs in row order. A slug is the anchor's name in
// lower case with each run of other characters than a-z and 0-9 turned into
// one hyphen, so it is safe as a file name and a shell word; two anchors
// with the same slug, or a name with no letter or digit, are refused.
package gauntlet
