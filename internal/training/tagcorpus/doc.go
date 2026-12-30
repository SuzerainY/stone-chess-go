// Package tagcorpus draws the positions that positiontypes' fingerprint
// corpus appends after its walk, from a training set's positions in record
// order, reading the boards only. It is a tool package: the engine never
// imports it.
//
// A Chooser keeps two kinds of draw. The real sample is the realCount
// records with the smallest keys under one seed, so it is a uniform sample
// of the set of an exact size. For each tag asked for, it keeps the PerSide
// members and the PerSide non-members with the smallest keys, each under a
// seed of its own made from a text that names the tag, so adding a tag
// never moves another's draw. A key is chess.NumberedSplitMix of the seed
// and the record's index. Each draw holds at most its size in a max-heap of
// keys, so memory doesn't grow with the set, and a position's corpus line is
// made only when it enters a draw.
//
// Lines gives the real sample, then for each tag in bit order its members
// and its non-members, each in record order. A position may appear in more
// than one draw; the corpus only detects changes, so a repeat does no harm.
// No draw takes a line the earlier corpus already holds: a tag drawn again
// after its rule changed would otherwise take back mostly the lines its
// first draw took, under the same seed, and add nothing to check. A first
// release, appended to no corpus, draws as before.
// AllMembers marks the tags the set holds fewer than PerSide members of: the
// draw then took all of them, or the corpus already held them, and the
// versions file says so. Release appends
// the lines to an earlier corpus and makes the versions-file entry for the
// whole; a tag not drawn this time keeps its mark from the entry before.
// Every released bit is a tag of the table, as positiontypes' tests require,
// so the earlier entry's bits index the marks.
package tagcorpus
