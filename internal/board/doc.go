// Package board owns the chess position and its Zobrist hash.
//
// A Position keeps the same pieces twice: a bitboard per piece and per
// colour, and a mailbox giving the piece on each square, with chess.NoPiece
// on empty squares. Both always agree. It also holds the side to move, the
// castling rights as a 4-bit mask, the en passant square (chess.NoSquare
// when there is none) and the two clocks. It holds no slices, so two
// positions compare with ==. The clocks are not part of the hash.
//
// ParseFEN is the boundary where a position enters the engine. It rejects
// anything malformed and any position that cannot arise in a game, wrapping
// one of the Err sentinels so callers can test with errors.Is. It normalises
// what it can repair: castling rights the placement does not allow are
// dropped, and the en passant square is kept only when epCaptureLegal says a
// legal en passant capture exists. epCaptureLegal is the one rule for the en
// passant square, so a position hashes the same however it was reached. The
// piece letters are mapped through a table built from the twelve pieces
// only, so the "." that NoPiece prints is not a piece.
//
// FEN writes a position in the form ParseFEN produces: castling letters in
// KQkq order, "-" for an empty field, and both clocks. Parsing what FEN
// writes gives an equal position, and a normalised FEN is written back
// unchanged.
//
// Make plays a legal move and returns an Undo, a 16-byte record the caller
// keeps on its own stack. Unmake with the same move and Undo restores the
// position exactly, so the two positions compare equal with ==. Make updates
// the hash incrementally: pieces, castling rights (old XOR new), en passant
// square and side. Captures need no branch:
//   - remove reads the piece from the mailbox, so removing from an empty
//     square clears only bits that are already clear;
//   - put masks with occupancyMask, so putting chess.NoPiece on an empty
//     square changes nothing. put always needs an empty square;
//   - pieces has a chess.NoPiece row that stays empty.
//
// Castling rights are cleared by a mask per square, applied to both the from
// and to squares, so moving a king or rook, or capturing a rook on its corner,
// drops the right. A castling move is the king's move, and the rook's move is
// looked up by the king's target square. The halfmove clock is masked to zero
// by a pawn move or a capture, and the fullmove number advances after Black's
// move. After a double push, the en passant square is set only if
// epCaptureLegal finds a legal capture, the same rule as ParseFEN.
//
// The history is a ring of 256 keys inside the position, indexed by a uint8
// head so it needs no bounds check. Make pushes the hash from before the
// move, and Unmake pops it back as the hash, so Undo does not store the hash.
// Make returns the key it overwrote and Unmake writes it back, so == holds
// even after the ring has wrapped. The ring makes a Position 2256 bytes, and
// copying one costs about 30 ns, so the search must make and unmake one
// position in place rather than copy it.
//
// attackersTo takes the occupancy as a parameter rather than reading it from
// the position. A caller can then lift a piece off the board, for example
// the king when finding the squares it may not move to, or a pawn captured en
// passant, and see the attacks through it.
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
