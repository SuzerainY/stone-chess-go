// Package board owns the chess position and its Zobrist hash.
//
// The Zobrist keys come from chess.SplitMix with a fixed seed, so every build
// hashes a position to the same key. Each table has an entry for its "none"
// case, and that entry is zero:
//   - piece keys have a row for chess.NoPiece, so removing a captured piece
//     XORs unconditionally, even when nothing was captured;
//   - castling keys are indexed by the 4-bit rights mask, and the empty mask
//     has key 0, so a change of rights is one XOR of the old and new keys;
//   - en passant keys are indexed by square, and chess.NoSquare has key 0, so
//     no square needs no branch. Indexing by square rather than by file means
//     the sentinel needs no mapping, because NoSquare's file would alias the a
//     file.
//
// Every other key is non-zero and distinct from all the others.
package board
