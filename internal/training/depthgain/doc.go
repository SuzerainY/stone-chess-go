// Package depthgain measures, for each position type, how much a deeper
// label gains over a shallower one on the same positions, beyond what the
// type's context predicts, and chooses the types whose labels to deepen. It
// is step 1 of the first proof in docs/experiments/net-data.md. It is a tool
// package: the engine never imports it, and it opens no file.
//
// The inputs are two label files that training relabel writes for one set:
// the run's own shallow labels and the same positions with deep labels, in
// the same order. An Aligner pairs them with the positions netdata selects
// from the run's games, in order: a selected position whose bullet board is
// the next shallow record was kept by the relabel, and the next deep record
// must hold the same board with only its score changed. Any other selected
// position was left out by the relabel's verdicts and is counted. Both files
// must end together, and every record must be paired. A left-out position
// whose board equals the next kept one's would pair in its place; the
// selected positions of a set have distinct keys, so the two can differ only
// in what a bullet board does not hold, such as castling rights.
//
// A label's error is the squared gap between its win chance,
// 1/(1+exp(-score/145)), and the game's result for the side to move: 1, 1/2
// or 0. A position's gain is its shallow label's error minus its deep
// label's. Its change is the gap between the two labels' win chances. Its
// swing, as in the label-depth trial, is the gap between its shallow win
// chance and the win chance of the game's next label, seen from the same
// side, with that score clipped to netdata.ScoreLimit; a position whose game
// has no next label has a swing of 0.
//
// A cell is one phase band, one men bucket and one material level, 36 in
// all. A type's gain beyond context is its mean gain minus, in each cell, the
// mean gain of the cell's positions not of the type, weighted by the type's
// count in the cell. Leaving the type out of its own comparison keeps a type
// that fills its cells from looking like zero. A cell the type fills wholly
// has nothing to compare and is left out of both sides; a type with no other
// cell has no estimate, NaN. A type's share of its cells is its count in each
// cell times its share of that cell, summed and divided by its count. Only
// specific types are measured: the context families make the cells.
//
// Positions are split into two halves by whole games, by HalfOf, a draw from
// a fixed salt and the game's number, so a game and its branches fall in one
// half. The finding half ranks and chooses; the confirming half reports once.
// The margin is 20% of the mean gain over all positions of both halves. It
// exists only when that mean gain is above zero by its own 95% interval,
// from the same resamples of whole games as below. Otherwise there is no
// margin: no type is chosen or judged, every type is marked as not judged
// for want of a mean gain, and the gains and their own 95% intervals are
// still reported. Step 3 then compares S with R alone, as for an empty set.
//
// On the finding half a specific type is not separable, and is neither
// tested nor chosen, if its share of its cells is above one half, and too
// rare if it holds less than 0.5% of the half's positions. The rest are
// eligible. They are ranked by gain beyond context, highest first, and taken
// in that order while their gain is above the margin, until the next would
// take the set's coverage, the share of positions holding at least one of
// its types, above 25%; the set stops there, so it may cover less. When the
// top-ranked type would alone cover more than 25%, the report says so, since
// that is why the set is empty. The step 3 match trains the chosen types
// only if they cover at least 5% of all positions.
//
// On the confirming half each eligible type is tested once. Intervals
// resample whole games: tagreport.BucketOf puts each game in one of its
// buckets, and the standard error of a type's gain beyond context is the
// spread over tagreport.Resamples draws of the buckets with
// tagreport.DrawWeights from tagreport.ResampleSeed, in which the margin is
// held fixed. Each type has three one-sided normal p-values: gains more, its
// gain is above the margin; gains less, below minus the margin; and like its
// context, inside both, as the larger of the two one-sided tests. The three
// cannot hold together, so a type's p-value is the smallest, for its
// outcome. Holm's step-down runs over the types at 2.5% a tail, the tail of
// a 95% interval: in order of p-value, the i-th of k types is settled if its
// p-value is at most 2.5%/(k-i), and the first that is not and every type
// after it are not settled. A type settled at a tail a has its outcome's
// interval, its gain plus or minus the normal quantile of 1-a times its
// standard error, wholly above the margin, below minus it, or inside both.
// The report gives each type's interval at Holm's level for its rank, and
// says that they are not a joint 95% set.
//
// Also reported, deciding nothing, over all positions: each type's mean gain
// without the context adjustment, its mean change, its gain for that much
// change, the ratio of the two means, and its mean gain in each fifth of the
// swing. The fifths are cut on a histogram of SwingBins equal bins, at the
// first bin edges where the cumulative share reaches each fifth, so their
// shares are reported and may differ from 20% where swings tie.
//
// Shares measures, for a set of types chosen before, how much of the gain
// three sets of positions hold, in each half and over all positions: the
// union of the types, each position counted once; the swing at the union's
// coverage, the positions of the largest swing down to as many as the union
// holds, cut in each column on its own positions; and the swing's top fifth,
// fifth 5 above, cut once on all positions. A set's share is its gain over
// the gain of all positions in its column. Positions tied at the swing's cut
// are taken in proportion, each at the same weight, so that set holds the
// union's count exactly, and positions are sorted on every field they keep,
// so neither depends on the order in which they come. Each share, and the
// swing's share minus the union's, has a 95% interval from the same resamples
// of whole games as the mean gain, with the cut and the fifth held fixed, as
// the margin is. Shares keeps every position, in 16 bytes: its labels' scores
// are the bullet format's 16-bit ones.
package depthgain
