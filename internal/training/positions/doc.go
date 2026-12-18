// Package positions draws the Texel tuner's positions from self-play games and
// labels each with its game's result. It is a tool package: the engine never
// imports it.
//
// A Sampler reads the games of one run in order of their numbers. A game that
// ended at the ply cap has no result, so none of its positions is used. In
// the others, every position from ply OpeningPlies on, and never one of the
// random plies, gets a Verdict from the rules in order, the first that
// refuses it naming it: the side to move is in check; the move played from
// it captures or promotes; the halfmove clock is HalfmoveLimit or more; the
// search's score is a mate; eval.MopUpApplies, because the mop-up's values
// are rules outside the evaluation's weights. The last rule is eval's own
// predicate, so the two cannot drift apart, and a king with pawns, or with
// material that cannot force mate, against a bare king stays in, scored by
// the weights. A position that passes is a candidate unless its key was kept
// from an earlier game, in either set, or met earlier in this one, which
// Counts.Repeated counts. The games are read in order of their numbers, so
// no position, nor its colour-flip, is in both sets.
//
// A position's key is its EPD: its FEN without the two clocks, whose en
// passant square board writes only when a legal en passant capture exists.
// For Black to move it is the EPD of the colour-flipped position, so a
// position and its colour-flip have one key and count as one.
//
// From each game's candidates at most PerGame are drawn, in an order
// shuffled by chess.NumberedSplitMix of the run's seed, changed by a fixed
// salt, and the game's number, each taken unless one already taken is fewer
// than MinPlyGap plies away. The positions drawn are therefore a pure
// function of the games, and a game's draw does not share its random numbers
// with the plies that started it. A game whose number is a multiple of
// HeldOutEvery puts its positions in the HeldOut set, every other game in
// Train, so no game has positions in both.
//
// A Labelled position is written as one line: its FEN, a space, and the
// game's result as 1-0, 0-1 or 1/2-1/2.
package positions
