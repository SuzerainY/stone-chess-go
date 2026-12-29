// Package tagreport tallies position tags over a set of training positions
// and writes the report: each tag's count and share, the overlaps of pairs of
// tags, the untagged positions by phase and men, and, when a value file is
// given, each tag's mean value. It is a tool package: the engine never
// imports it, and nothing it reports chooses or weights training data.
//
// Intervals resample whole games. BucketOf puts each game, by its number, in
// one of Buckets buckets, so a game and its branches, which share its
// number, fall in one bucket. A Tally keeps its counts and value sums by
// bucket, and the 95% intervals come from 1,000 resamples of the buckets with
// replacement, from a fixed seed, so the same tally writes the same report.
// Weights, DrawWeights, UnitWeights, Resamples and ResampleSeed are exported
// so internal/training/depthgain resamples games the same way.
// A resample costs one pass over the buckets whatever the number of
// positions, and because buckets are clusters of whole games, the interval
// respects the correlation between positions of one game. A tag's difference
// from the overall mean is taken inside each resample, so it is paired. A
// resample in which a tag has no positions gives no estimate for it, and an
// interval with none is NaN.
//
// Sample.Takes draws a record into the counts by its index alone, from the
// seed, so a report's sample is a pure function of the set.
//
// Overlaps are listed for pairs of specific tags that can hold together, by
// lift: how many positions hold both, against the count expected if the two
// were independent. Tags of one exclusive or exhaustive family never hold
// together and are not listed. A position is untagged when it holds no
// specific tag.
//
// A value file's first line is "values <kind> <set>": its kind, a net's
// error or a depth gain, and the set its records belong to. Then each row is
// a record index and a finite value, separated by a tab, the indices rising
// strictly. A net's error on the train set is refused at the boundary,
// because a net's error on the positions it trained on measures memory. The
// values section covers the records that have a value, whether or not the
// sample takes them, and every value must join a record of the set.
package tagreport
