// Package gauntlet prepares and scores the reference-engine gauntlet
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
// Prepare reports every engine that fails, not only the first. Only when all
// pass does it write the fastchess arguments, one per line, to stone.args
// and to anchor-<slug>.args for each anchor, and return the slugs in row
// order. A slug is the anchor's name in lower case with each run of other
// characters than a-z and 0-9 turned into one hyphen, so it is safe as a
// file name and a shell word; two anchors with the same slug, or a name with
// no letter or digit, are refused.
//
// The run. Each anchor's block lives in <run-dir>/<slug>/ and holds
// identity.txt (what was played, written by scripts/gauntlet.sh before the
// block starts), events.ndjson (fastchess -events, schema 1) and
// fastchess.log. Estimate reads every block. Unknown event types are
// skipped; a game started twice, ended twice or never started, or a result
// other than 1-0, 0-1 or 1/2-1/2, makes the stream unreadable. Aborted games
// do not count as finished.
//
// A block is valid when its tournament ended "completed" with every planned
// game finished, every round is one pair (two games between Stone and that
// anchor from the same start position and book moves, colours swapped),
// Stone has no abnormal ending, and the anchor's abnormal endings are at
// most 1% of its games. An ending is abnormal when its termination is not
// "normal" (time forfeit, illegal move, disconnect, stall). It is charged to
// the side that lost, and a drawn one to Stone: a fault is Stone's until
// shown otherwise. Anchor faults keep the score fastchess gave and are
// listed. Each Stone fault is printed with the lines of the block's
// fastchess.log that name Stone, so the games and log can be read before a
// block is replayed. Across blocks, identity.txt and the fastchess version
// must be identical, and each round must open the same way in every block:
// the seed fixes the opening sequence only for one fastchess version, and
// blocks of different builds or engines do not mix.
//
// The fit (murphy's protocol). Only valid blocks enter it. Stone's rating R
// solves sum_i (S_i - N_i p_i(R)) = 0, the maximum-likelihood rating with
// each anchor fixed at its CCRL rating R_i, where S_i is Stone's points in
// N_i games and p_i(R) = 1 / (1 + 10^((R_i - R) / 400)), draws counting
// half. The sum falls as R rises, so bisection over [min R_i - 4000,
// max R_i + 4000] finds the root; a total score of 0% or 100% has none. The
// games' standard error is sqrt(sum_i M_i v_i) / J, with v_i the sample
// variance of the M_i pair scores (0 to 2 points, so pairs count as the
// units they are) and J = (ln 10 / 400) sum_i N_i p_i (1 - p_i). The anchors'
// standard error is sqrt(sum_i (w_i s_i)^2), with w_i anchor i's share of
// that information and s_i its CCRL error / 1.96. The report gives 1.96
// times both combined, and 1.96 times the games' error alone, which is the
// one for comparing Stone versions against the same anchors because the
// anchors' error cancels there. Per anchor it gives the score, draw rate,
// expected score, performance R_i + 400 log10(s / (1 - s)), weight and
// z_i = (S_i - N_i p_i) / sqrt(M_i v_i). A |z_i| above 2.5, or a draw rate
// outside 5% to 50%, asks for the games to be read before the result is
// published; neither fails the run.
//
// The report prints the table, the estimate, the anchor faults and Stone's
// log lines, then REVIEW and FAIL lines, and PASS or FAIL last.
package gauntlet
