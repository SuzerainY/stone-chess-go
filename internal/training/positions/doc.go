// Package positions draws the Texel tuner's positions from self-play games and
// labels each with its game's result. It is a tool package: the engine never
// imports it.
//
// A Sampler reads the games of one run in order of their numbers. A game that
// ended at the ply cap has no result, so none of its positions is used. In
// the others, every position from ply OpeningPlies on, never one of the
// random plies, gets a Verdict from the rules in order, the first that
// refuses it naming it. In an attacking game of a run with starts, as
// selfplay describes them, the positions judged start AfterStartPlies plies
// after its start instead: the start is a quiet middlegame from a game, and
// OpeningPlies is for openings and random plies, while the start itself is a
// position of the game it came from, which another result would label. The
// rules: the side to move is in check; the move played from
// it captures or promotes; the halfmove clock is HalfmoveLimit or more; the
// search's score is a mate; eval.MopUpApplies, because the mop-up's values
// are rules outside the evaluation's weights. The last rule is eval's own
// predicate, so the two cannot drift apart, and a king with pawns, or with
// material that cannot force mate, against a bare king stays in, scored by
// the weights. A position that passes is a candidate unless its key was kept
// from an earlier game, in either set, or met earlier in this one, which
// Counts.Repeated counts. The games are read in order of their numbers, so
// no position, nor its colour-flip, is in both sets. Sampler.Following
// samples a further run with its own recipe and Counts and the same record
// of kept positions, so runs read one after another keep no position twice,
// and the first run's positions are exactly those it gives alone.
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
// Train, so no game has positions in both. HeldOutEvery equals
// selfplay.HalfBlock, so each half of a run with starts holds out one game in
// ten, and an attacking game is held out exactly when its start's index is a
// multiple of HeldOutEvery: the split by game is a split by start.
//
// A Labelled position is written as one line: its FEN, a space, and the
// game's result as 1-0, 0-1 or 1/2-1/2. ParseLabelled reads such a line back
// as the position and White's result, 1, 0 or 1/2, for the tools that read
// the positions.
//
// FirstAttack finds in a Train game, never a HeldOut one, the start of an
// attacking game: the first position from ply FirstStartPly to LastStartPly
// that passes the rules above, has both queens on the board, and meets a
// pool's rule. OppositeWings: each king on its own first two ranks, one on
// files a to c and the other on files f to h. ThinShield: a king on those
// files and ranks with at most one pawn of its own on its second or third
// rank and its zone's files, while the other side has a queen and at least
// two pieces attacking that zone, both as eval's king safety counts them. A
// game that meets both rules gives its OppositeWings start. A Start is the
// game's moves up to that position, and its score is the one the game's own
// search gave that position before its move was played, so a start is never
// scored by a mate. DrawStarts drops the starts scored beyond StartMaxScore
// either way and those whose key an earlier start has, shuffles each pool by
// chess.NumberedSplitMix of the seed and the pool, takes up to perPool from
// each, filling one pool's shortfall from the other, and shuffles the starts
// drawn. FormatStarts writes a head, naming the games run by its header's
// SHA-256, the search that scored the starts, the seed and perPool, then one
// start a line: its pool, game, plies and score, and its UCI moves.
package positions
