// Training makes the data that Stone's nets are trained on, one job per
// subcommand.
//
// "training book -out <dir> [-lines 500000] [-seed 1] [-margin 50]
// [-first-ply-nodes 200000] [-first-ply-window 30] [-workers n]" makes the
// opening book described in internal/training/openings and writes it to <dir>,
// which it creates if needed: the lines as UCI moves, the same lines as PGN,
// their final positions as EPD, and SHA256SUMS with the hash of each. After
// each round it logs how many drafts it has accepted and why it turned the
// others down. The same code, lines and recipe give the same files on every
// machine and with any number of workers.
//
// "training book-check [-workers n] <dir>" first compares the files in <dir>
// with SHA256SUMS. It then checks the book, writes its statistics to stdout
// and fails if the book breaks one of its rules.
//
// "training games -out <dir> [-games 200000] [-seed 1] [-nodes 20000]
// [-soft-nodes 0] [-random-plies 8] [-ply-cap 1000]
// [-starts <file> | -book <file>] [-attacking-rate 0] [-locked-rate 0]
// [-workers n]" plays the self-play games described in
// internal/training/selfplay, each move searched to at most -nodes and, with
// a -soft-nodes limit, starting no new depth after that many, from
// -random-plies random plies, a count or a range such as 6-9 from which each
// game draws its own, with starts that a 5,000-node search scores beyond 300
// centipawns either way drawn again, and a 16 MB table. It writes header.txt
// first: the recipe, the engine's version, its bench count and the
// evaluation's fingerprint, the embedded net's SHA-256. A directory
// whose header.txt differs is another run's, and is refused. The games go in
// chunks of 1,000, each gzipped as games-NNNNNN.txt.gz, written under a
// .partial name and renamed when complete, so a run that is stopped and
// started again plays only the chunks it lacks and writes the same files.
// SHA256SUMS, with the hash of the header and of every chunk, is written when
// the last chunk is. With -starts, a starts file as selfplay.ParseStarts reads it,
// half the games are attacking games played from those starts, as
// internal/training/selfplay describes, and the header names the file by its
// SHA-256. It needs a start for each attacking game, half the games, and
// every start shorter than the ply cap. With -book, the UCI file that
// training book wrote, 45 games in 85 start from one of its lines and 2 to 4
// random plies, as internal/training/selfplay describes, and the header names
// the book by its SHA-256 and its count of lines. It needs every line and
// its random plies shorter than the ply cap, and refuses -starts with it.
// -attacking-rate and -locked-rate set the branches per 10,000 games from the
// attacking and locked positions games reach at plies 16 to 30, each at most
// 20,000, as internal/training/selfplay describes, and the header names them.
// Branching needs a ply cap above 32, and refuses -starts.
//
// "training games-summary <dir>" reads and checks every chunk written so far,
// from the first until one is missing, and writes the header and the
// summary: results, White's score, endings, the share of starts drawn again,
// overall, for each kind of start and for standard starts by their count of
// random plies, the length of the games, the games
// identical to an earlier one, the start mix, and for attacking and locked
// positions the share of games reaching them at plies 16 to 30, the rate that
// share calls for, and the branches planned, written and dropped, and their
// redraws.
//
// "training games-pgn [-first 0] [-count 20] <dir>" writes those games as PGN.
//
// "training label-replay [-labels 20000] [-cut 2000] [-seed 1] [-workers n]
// <games dir>" reads and checks every chunk of a labelled games run twice,
// first counting its labels and those the hard node cap cut, then searching
// a sample of each again as internal/training/labelreplay describes. It
// refuses a run without a soft node limit, and a run whose header names
// another bench count or evaluation than this engine's, because its searches
// would differ. It writes the header, the seed and the counts, then the
// report.
//
// "training labels-summary <games dir>" reads and checks every chunk of a
// labelled games run, from the first until one is missing, and writes the
// header and, for each group of positions internal/training/labelstats
// names, its labels, the share the hard node cap cut, the share with the
// repetition flag, and the median and tenth-percentile depth. It refuses a
// run without a soft node limit.
//
// "training netdata -out <new dir> <games dir>" reads and checks every chunk
// of a labelled games run twice, from the first until one is missing, and
// selects a network's positions from it as internal/training/netdata
// describes: first the training set, then the validation set, which keeps no
// position the training set kept. It refuses a run without a soft node
// limit. It makes <new dir>, refusing one that exists, and writes train.bin
// and validation.bin, each position a 32-byte bullet board, each under a
// .partial name until every chunk is read, then summary.txt: the games'
// header, then for each set its counts.
//
// "training relabel -nodes <n> -soft-nodes <n> -out <new dir> [-workers n]
// <games dir>" selects the positions training netdata would, from a labelled
// run whose header names this engine's bench count and evaluation, and
// searches each again at the new limits, as internal/training/relabel
// describes. A position whose new search's best move captures or promotes,
// or whose new label is a mate, beyond the score limit or cut by the hard
// limit, is left out of both, and the summary counts each. It makes <new dir>, refusing one
// that exists, and writes for each set <set>.bin, the kept positions under
// the run's labels, and <set>-relabelled.bin, the same positions in the same
// order under the new labels, each under a .partial name until every chunk
// is read, then summary.txt: the games' header, the new limits, and for each
// set netdata's counts and the relabelling's.
//
// "training net-shuffle [-seed 1] -out <new file> <bullet file>" reads a
// file of bullet boards that training netdata wrote, refusing it if any
// record isn't one, and writes them to <new file> in the order Shuffle draws
// from the seed, under a .partial name until it is complete. It refuses a
// file that exists. Two files with as many positions shuffled with one seed
// keep their positions side by side.
//
// "training imbalance-positions -out <new file> <games dir>" collects the
// imbalance probe's candidates from the held-out games of a labelled run, as
// internal/training/imbalance describes. It writes the probe file to <new
// file>, refusing one that exists, and to stdout each imbalance's candidates
// and minimum.
//
// "training imbalance-topup -engine <path> -games <games dir> -out <new file>
// [-nodes 1000000] [-jobs 1] -pgn <dir>... <labelled probe file>" tops up each
// imbalance that the labelled probe keeps fewer positions of than its minimum,
// as internal/training/imbalance describes. It reads the run in <games dir> as
// training netdata does, to know its training set, then the .pgn files under
// each -pgn directory, in the order given and each directory's files in lexical
// order of their paths, its subdirectories included, each position's source the
// directory's name. It labels the candidates as imbalance-label does, a few for
// each job at a time, and writes the probe with the positions it took to <new
// file>, refusing one that exists, and to stdout each imbalance's kept
// positions before and after, its minimum and whether it reached it, and each
// source's candidates, labelled, added and kept positions. A probe with no
// imbalance short of its minimum is written as it is, without reading the run.
//
// "training imbalance-label -engine <path> -out <new file> [-nodes 1000000]
// [-jobs 1] <probe file>" refuses to run unless this build's hand-written
// evaluation is the probe's baseline, `v1.0.0`'s. It searches each position of a probe
// file with the reference engine and writes the file again to <new file>,
// refusing one that exists, headed by the hand-written evaluation's
// fingerprint, each line with the engine's win, draw and loss chances and
// that evaluation's score.
//
// "training imbalance-probe -k <k> -net <file> -scale <s> <labelled probe
// file>" selects and scores the probe with the stored baseline scores and
// with the net, read with scale <s>, through one sigmoid of scale <k>, and
// writes the engine's version, the net's SHA-256, the scale and the report.
// It never evaluates with this build's evaluation. It fails if the net fails
// the probe's gate.
//
// "training drawn-positions -out <new file> <games dir>" collects the
// drawn-endings set's candidates from the held-out games of a labelled run,
// as internal/training/drawnendings describes. It writes them to <new file>,
// refusing one that exists, and their count to stdout.
//
// "training drawn-label -out <new file> <positions file>" refuses to run
// unless this build's hand-written evaluation is the set's baseline,
// `v1.0.0`'s, or if
// <new file> exists. It asks Lichess's tablebase about the candidates the
// selection could still take, writes a progress line to stderr every 50
// positions, and writes the positions it asked about to <new file>, headed
// by the hand-written evaluation's fingerprint, each with its category and
// that evaluation's score. When a section is short of its minimum it still
// writes the file, then fails.
//
// "training drawn-probe -net <file> -scale <s> <labelled file>" selects the
// set's draws and scores them with the stored baseline scores and with the
// net, read with scale <s>, and writes the engine's version, the net's
// SHA-256, the scale and the report. Its flags are for review: it fails
// only when it cannot read or score the set.
//
// "training tag-report [-set train|validation] [-one-in 1] [-seed 1] [-values
// <file>] <games dir>" replays a labelled run through the netdata selector,
// as training netdata does, so the n-th position kept is record n of that
// set's file, and tags each one with internal/positiontypes. A
// validation report replays the run twice, the first time for the training
// set's keys. It writes the report internal/training/tagreport describes,
// headed by the tags' version and fingerprint, the SHA-256 of the run's
// header.txt, the set and the sample. -one-in and -seed take each record into
// the counts or not by its index alone. -values names a value file keyed by
// record index; its kind and SHA-256 go in the head, and a net's error on the
// train set, values for the other set or a value past the set's last record
// are refused.
//
// "training depth-gain -shallow <file> -deep <file> -chosen <new file> <games
// dir>" replays a labelled run's training set through the netdata selector,
// pairs each position with the two label files training relabel wrote for
// that set, the run's own labels and the deeper ones, and tags it with
// internal/positiontypes. It writes the report
// internal/training/depthgain describes to stdout and the chosen types, one
// name a line, to the new file. Both start with the tags' version and full
// fingerprint. The report's head also names the tool's version, the SHA-256
// of the run's SHA256SUMS, which the games must match file for file, the
// SHA-256 of each label file, and how many positions were paired and how
// many the relabel left out. An existing -chosen file, games that differ from
// their sums, and label files that do not pair are refused.
//
// "training gain-share -shallow <file> -deep <file> -chosen <file> <games
// dir>" pairs the same positions as depth-gain and writes to stdout the gain
// shares internal/training/depthgain describes for the types of a chosen file
// depth-gain wrote, under the same head and the SHA-256 of that file. A
// chosen file for another position types list, or naming a type this list
// lacks, is refused.
//
// "training tag-corpus -out <new dir> -version <x.y.z> [-real 0] [-tags
// all|<tag,...>] [-corpus <corpus.txt.gz>] [-versions <versions.txt>] <games
// dir>" replays a labelled run's training set, as training netdata selects
// it, and draws positiontypes' corpus lines from it with
// internal/training/tagcorpus: -real records from the whole set, then for
// each tag in -tags its members and non-members, never a line the -corpus
// file already holds. It reads the boards only.
// Into the new directory it writes corpus.txt.gz, which is the -corpus file
// with the new lines appended, release.txt, the versions-file entry for
// -version over that corpus with the SHA-256 of the run's header.txt as its
// source, and draws.txt, how many members and non-members of each tag the
// set held. A tag not drawn now keeps the all-members mark of -versions'
// last entry, whose bits must name the table's tags. Every refusal of the
// arguments, the -corpus and -versions files and an existing -out comes
// before the games are read.
//
// "training type-examples -out <new dir> -commit <draw commit> <games dir>"
// replays a labelled run's training set in the same way and draws the boards
// of the position types paper from it with internal/training/typeexamples,
// reading the boards only. Into the new directory it writes examples.json,
// the chosen boards, and draw.json, every candidate of every board, both
// headed by the list's version and fingerprint, the SHA-256 of the embedded
// corpus and of the run's header.txt, the seed patterns and -commit; draw.json
// also names the program's version. It prints how many boards were drawn,
// how many took the fallback, and how many games and positions more than one
// board shows. An existing -out is refused before the games are read.
//
// "training type-counts -out <new dir> -commit <commit> <games dir>" replays
// a labelled run's training set in the same way and counts, with
// internal/training/typecounts, the position types of every position it
// holds, reading the boards only: no score, label, result or gain. Nothing
// is sampled. Into the new directory it writes run.txt, naming the list's
// version and fingerprint, the SHA-256 of the run's header.txt, the
// selection, -commit, the program's version and the number of positions;
// types.tsv, each type's count; pairs.tsv, every pair of types; and
// steps.tsv, each threshold step beside its type's published count. It
// prints the positions counted. An existing -out is refused before the
// games are read.
//
// -workers defaults to the number of logical CPUs.
//
// The commands that need this engine's bench count, games, label-replay and
// relabel, ask a function given to runWith for it. main gives one that runs
// the bench, once a command, so a header can carry no other count. The tests
// share one run of it, since each bench takes about a second, and many times
// that under the race detector.
package main
