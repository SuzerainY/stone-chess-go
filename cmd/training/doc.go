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
// the last chunk is. With -starts, a file that training attack-starts wrote,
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
// "training attack-starts -out <new file> [-per-pool 7500] [-seed 1] <games
// dir>" reads and checks every chunk of a games run and draws from them the
// starts of attacking games, as internal/training/positions describes. It
// refuses a file that exists, and a draw with no start, and writes how many
// candidates each pool had and how many were drawn.
//
// "training positions -out <new dir> <games dir>..." reads and checks every
// chunk of each games run in turn, from the first until one is missing, and
// draws the tuner's positions from them as internal/training/positions
// describes, a later run keeping no position an earlier one kept. It
// makes <new dir>, refusing one that exists, and writes train.txt and
// held-out.txt, one labelled position a line, each under a .partial name
// until every chunk is read, then summary.txt: for each run, its header,
// then how many games were read and left out unfinished, how many positions
// each rule refused or passed, how many repeated a position already met, and
// how many each set kept.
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
// describes. A position whose new label is a mate, beyond the score limit or
// cut by the hard limit is left out of both. It makes <new dir>, refusing one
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
// "training texel-k <positions dir>" reads train.txt and writes the scale K
// that best fits the current weights to its results, and the loss at it, as
// internal/training/texel describes. K is found once and then fixed.
//
// "training texel-fit -k <k> -out <file> [-new term] [-epochs 1000]
// [-rate 1] [-workers n] <positions dir>" reads train.txt and held-out.txt
// and fits the weights from the current ones, once for each pull toward
// them in the tuner's grid. It writes the losses of the current weights and
// of each fit, rounded, then the chosen pull, the one with the lowest
// held-out loss, and the chosen weights' held-out loss through the
// evaluation's exact integer arithmetic, and writes those weights to <file>
// as internal/eval's weightvalues.go. With -new, naming a texel.Term,
// danger or pawn-structure, it fits in two stages, the base without the
// term and then the term alone, reports each stage's pulls and choice, then
// the term's gain, and writes the second stage's chosen weights. In the
// second stage each pull's line is followed by the term's fitted weights, by
// their identifiers, so a check that fails at a pull can be read against the
// weights that failed it.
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
// "training shelter-residuals -k <k> -decide <positions file> [-inform
// <positions file>]" runs the residual check internal/training/shelter
// describes on each file of labelled positions, one "FEN result" a line. It
// writes the engine's version, its bench count and the hand-written
// evaluation's fingerprint, then for each file its SHA-256 and its table, and the stop
// rule's verdict for the -decide file alone; the -inform file is reported
// apart, for information only.
//
// "training residuals -k <k> -patterns <pattern,...> -decide <positions
// file> [-before <report file>]" runs the residual check
// internal/training/residuals describes on one file of labelled positions,
// for the patterns named, such as isolated,backward,doubled or
// rook-open,rook-half-open. It writes the engine's version, its bench count,
// the hand-written evaluation's fingerprint and the patterns, then the file's SHA-256, its
// table, the sides showing each pair of patterns, each pattern's population
// and one gate line for each pattern. With -before, naming this command's
// report from before the fit on the same file and patterns, it also applies
// the after-fit gate; a report on another file or other patterns is refused.
//
// "training tag-report [-set train|validation] [-one-in 1] [-seed 1] [-values
// <file>] <games dir>" replays a labelled run through the netdata selector,
// as training netdata does, so the n-th position kept is record n of that
// set's file, and tags each one with internal/training/positiontags. A
// validation report replays the run twice, the first time for the training
// set's keys. It writes the report internal/training/tagreport describes,
// headed by the tags' version and fingerprint, the SHA-256 of the run's
// header.txt, the set and the sample. -one-in and -seed take each record into
// the counts or not by its index alone. -values names a value file keyed by
// record index; its kind and SHA-256 go in the head, and a net's error on the
// train set, values for the other set or a value past the set's last record
// are refused.
//
// "training tag-corpus -out <new dir> -version <x.y.z> [-real 0] [-tags
// all|<tag,...>] [-corpus <corpus.txt.gz>] [-versions <versions.txt>] <games
// dir>" replays a labelled run's training set, as training netdata selects
// it, and draws positiontags' corpus lines from it with
// internal/training/tagcorpus: -real records from the whole set, then for
// each tag in -tags its members and non-members. It reads the boards only.
// Into the new directory it writes corpus.txt.gz, which is the -corpus file
// with the new lines appended, release.txt, the versions-file entry for
// -version over that corpus with the SHA-256 of the run's header.txt as its
// source, and draws.txt, how many members and non-members of each tag the
// set held. A tag not drawn now keeps the all-members mark of -versions'
// last entry, whose bits must name the table's tags. Every refusal of the
// arguments, the -corpus and -versions files and an existing -out comes
// before the games are read.
//
// -workers defaults to the number of logical CPUs.
package main
