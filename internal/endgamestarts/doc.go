// Package endgamestarts generates seeded, legal starting positions for the
// conversion test in roadmap Phase 2: a king and one extra piece against a
// bare king, such as KRK and KQK.
//
// Generate places the stronger king, the weaker king and the extra piece on
// random squares drawn from chess.SplitMix, writes the placement as a FEN, and
// keeps it only if board.ParseFEN accepts it. ParseFEN is the one judge of
// legality: it rejects two men on a square (one is overwritten, which leaves a
// side without a king), kings next to each other and the weaker side in check,
// so no rule is repeated here. The stronger side alternates, White first, and
// is always to move. The halfmove clock is 0 and the fullmove number 1.
//
// Each start is the FEN that board writes for the parsed position, and a start
// already generated is drawn again. A start fixes the position completely, and
// equal positions write equal FENs, so this removes exactly the duplicates a
// Zobrist key would, without the chance of a collision.
//
// n must be at most MaxStarts, which callers check at the boundary. Even the
// smallest set of positions, one stronger side with a rook, holds over a
// hundred thousand legal starts, so the loop ends after few redraws.
package endgamestarts
