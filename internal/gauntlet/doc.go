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
// The protocol options (murphy's protocol) are checked against what each
// engine advertises, so a default never stands in for them: every engine
// that has a Hash option sets Hash=128 and every engine that has a Threads
// option sets Threads=1, Stone included, in the list, written in any case.
// An anchor without a Hash option plays at its built-in table size, or with
// no table at all (Blunder 4.0.0 has none), as CCRL played it, and its
// SHA-256 fixes that size. An option an engine does not have is refused,
// so Threads is never more than 1.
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
// block starts: Stone's build, profile and row of the engine list, the book,
// fastchess and the conditions, the same in every block), anchor.txt (the
// anchor's own row of the list, also the script's, which refuses a run where
// a played anchor's row has changed or left the list, so anchors can be
// added to a run without touching its blocks), block.txt (the script's watch
// of the machine),
// events.ndjson (fastchess -events, schema 1), fastchess.log, speed.txt (the
// placement and both engines' speed, for people; this package does not read
// it), and faults.tsv when someone has recorded the cause of a fault.
// Estimate reads every block. Unknown event types are skipped; a game started
// twice, ended twice or never started, or a result other than 1-0, 0-1 or
// 1/2-1/2, makes the stream unreadable. Aborted games do not count as
// finished.
//
// The watch (murphy's protocol: the machine stays idle for the whole block).
// block.txt has the lines "start <time>", "at start: <state>", one
// "sample <time>: <state>" per sample, "end <time>", "at end: <state>" and
// "fastchess exit <status>", with times in UTC as 2006-01-02T15:04:05Z. The
// script checks the machine before and after fastchess and samples it about
// every 60 s while fastchess plays, the first sample as the block starts. A
// state is "idle"; "unwatched" when no process was listed at all, since a
// running machine lists at least the sampler, so ps failed or its listing
// was cut short; or the classes it saw, each once, in the form
// "stone: <names>; anchor: <names>; engines: <names>; tools: <names>". stone
// is the run's own Stone binary and anchor the block's own anchor, which
// only the checks report: either one still running after fastchess has
// ended (fastchess waits for its engines to exit) did not exit on quit.
// engines are any other engine, any anchor's binary other than the block's
// own, any program in the anchors' common folder, and a second fastchess.
// tools are Python, Go, the compiler, linker, linter and Go tests. The
// script compares paths in the form cygpath -m gives, where it exists, and
// paths and names in any case without a final ".exe": Windows lists native
// programs started from a POSIX shell by their POSIX path, under its mounts
// and without the ".exe". A block whose block.txt has no sample or no end
// check, has two consecutive times among start, samples and end more than
// three sampling intervals apart (sampling stopped, or the machine slept),
// was unwatched at a check or in a sample, saw the run's own Stone or the
// block's own anchor, or saw an engine is invalid and is replayed; the run's
// own Stone, if it happens again, asks for Stone to be fixed. The sampler
// ends before the end time is taken, so the times are in order, and the one
// late sample a Ctrl-C may leave just before the end counts like any other.
// Tools only ask, in a REVIEW line, for the block's games to be read before
// the result is published. Any other line, or a time in another form, makes
// block.txt unreadable, naming its line.
//
// BlockStatuses judges each block on its own, for scripts/gauntlet.sh to
// decide what to play: missing when it has no identity.txt; stone-fault when
// it has a Stone fault that faults.tsv does not explain, because then Stone
// must be fixed and every block rerun, never this block replayed; invalid
// when its files cannot be read or the rules below fail it otherwise; and
// valid when they pass it. The checks across blocks are the script's, which
// refuses to add a block whose identity.txt differs from the others'.
//
// A block is valid when its tournament ended "completed" with every planned
// game finished, every round is one pair (two games between Stone and that
// anchor from the same start position and book moves, colours swapped),
// it has no Stone fault and no fault outside Stone, and its anchor faults
// are at most 1% of its games (2 of 250, 4 of 400). Across blocks,
// identity.txt, the fastchess version and the number of planned games must
// be identical, and each round must open the same way in every block: the
// seed fixes the opening sequence only for one fastchess version, and
// blocks of different builds, engines or sizes do not mix. The estimator
// accepts any size; the script fixes it before the run.
//
// Faults (murphy's ruling). A fault is any game whose termination is not
// "normal", that is, not mate, stalemate, repetition, the 50-move rule or
// insufficient material. A fault that Stone won is the anchor's: fastchess
// marks the failing engine as the loser, and such a fault cannot hide a
// Stone error in the score; Stone stealing the anchor's CPU would show as a
// cluster, which the 1% limit and the REVIEW line catch. A fault that Stone
// lost or drew is Stone's until a person who has read the log records
// another cause in the block's faults.tsv: the header "game, cause, reason"
// (tab-separated), then one row per such fault with its fastchess game
// number, the cause "anchor" or "external", and a reason that is not blank.
// There is no cause "stone": leaving a fault out is how it stays Stone's, so
// the file can only move a fault away from Stone in writing. Every anchor
// fault keeps the score fastchess gave it, counts toward the anchor's 1%,
// and is printed with its basis (fastchess's charge, or the row's line and
// reason), with a REVIEW line for its block. A fault recorded as external
// keeps the block invalid and asks for only that block to be replayed, as
// identity.txt must match. A Stone fault asks for Stone to be fixed and every
// block rerun. A row that names a game that is no Stone fault fails the
// block; a malformed row, a game recorded twice or an unknown cause makes
// the file unreadable, naming its line. Every block with a fault prints the
// lines of its fastchess.log that name Stone.
//
// The fit (murphy's protocol). It runs only when every block is valid.
// Stone's rating R solves sum_i (S_i - N_i p_i(R)) = 0, the
// maximum-likelihood rating with each anchor fixed at its CCRL rating R_i,
// where S_i is Stone's points in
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
// z_i = (S_i - N_i p_i) / sqrt(M_i v_i).
//
// The scale fit, a diagnostic only. It fits p_i = 1 / (1 + 10^(s (R_i - R)
// / 400)) by maximum likelihood over both s and R: for each s, bisection
// over a bracket widened by 1 / s solves R as above, and a golden-section
// search over s in [0.3, 2] maximises that profile log-likelihood
// sum_i S_i ln p_i + (N_i - S_i) ln(1 - p_i). It needs three different
// anchor ratings: through two the curve passes exactly, leaving every z_i
// at 0 and nothing to test, and through one it passes at any s. The report
// prints s, its R and R minus the estimate as part of the systematic error,
// never as a correction, and a scale-fit z_i per anchor with the same
// denominator. The estimate stays the one-parameter fit. A scale-fit |z_i|
// above 2.5, s outside 0.67 to 1.5, a scale fit that could not be made, or
// a draw rate outside 5% to 50% asks for the games to be read before the
// result is published; none of them fails the run.
//
// The band line (CONTRIBUTING.md section 4, anchors are added) counts the
// played anchors rated from 100 to 350 above the estimate and from 100 to
// 350 below it, both ends included, and names each side with fewer than two,
// so the test for adding anchors is read off the report, not worked out.
// Choosing the anchors to add is not this package's.
//
// The report prints the table, the estimate, the band line and the scale
// fit, the anchor faults and the log lines, then REVIEW and FAIL lines, and
// PASS or FAIL last. While any block is missing or invalid, it prints no
// table, estimate, band line or scale fit, only the faults, the log lines and
// the FAIL lines: blocks may be played on separate evenings, and a partial
// number must never be what decides to stop a run, replay a block or add an
// anchor.
package gauntlet
