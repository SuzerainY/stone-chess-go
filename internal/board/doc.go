// Package board owns the chess position and its Zobrist hash.
//
// A Position keeps the same pieces twice: a bitboard per piece and per
// colour, and a mailbox giving the piece on each square, with chess.NoPiece
// on empty squares. Both always agree. It also holds the side to move, the
// castling rights as a 4-bit mask, the castling layout, the en passant
// square (chess.NoSquare when there is none) and the two clocks. It holds no
// slices, so two positions compare with ==. The clocks are not part of the
// hash. Pieces, Side and Occupancy give the evaluation the piece bitboards,
// the side to move and the squares each colour occupies. Key gives the search
// the hash, to index its transposition table, and Halfmove the clock that the
// hash leaves out.
//
// The castling layout is the geometry of each right, set when the position
// is set up and never changed by a move: the king's and rook's squares and
// targets, the squares that must be empty, the squares the king crosses, and
// the rights lost when a move touches each square. Make, Unmake and the move
// generator read castling only from it, so no code branches on where the
// king and rooks start. ParseFEN and StartPosition set the standard layout,
// and the rule for right i is the one whose bit is 1<<i.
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
// PieceOn reads the mailbox, so the search can see what a move captures and
// what moves it. A castling move is the king taking its own rook, so the
// mailbox shows a rook on its target. IsCapture is therefore the one rule for
// a capture: an enemy piece on the target, or en passant. Never test the
// target square for emptiness instead.
//
// FEN writes a position in the form ParseFEN produces: castling letters in
// KQkq order, "-" for an empty field, and both clocks. Parsing what FEN
// writes gives an equal position, and a normalised FEN is written back
// unchanged.
//
// StartPosition builds the initial position from tables instead of parsing
// a FEN, so a caller gets it with no error to handle. A test pins it equal
// to the parsed start FEN.
//
// GenerateLegal fills a caller-owned MoveList with exactly the legal moves. It
// never generates an illegal move to filter out afterwards. A kingSafety value
// holds the side's checkers, pinned pieces and check mask, so later callers
// can reuse it:
//   - the check mask is every square when not in check, the checker and the
//     squares between it and the king in single check, and empty in double
//     check, which leaves only king moves. Every non-king move must land in
//     it;
//   - a piece is pinned when an enemy slider, found by x-raying from the king
//     through our own pieces only, has exactly one piece between it and the
//     king. That piece is then ours. A pinned piece moves only along the line
//     through its king;
//   - a king move is legal if the target is not attacked with the king lifted
//     off the board, so it cannot step back along a checking line;
//   - a double push is built from the single push before the check mask is
//     applied, so a double push can block a check that a single push cannot;
//   - en passant skips both masks. Each capturer is tested by
//     epCaptureKeepsKingSafe with both pawns moved, the same test that decides
//     whether the en passant square exists;
//   - castling, out of check only, needs the right, every square of its
//     layout's empty mask empty, and no square the king crosses, its target
//     included, attacked with the castling rook lifted off the board. Lifting
//     the rook finds a slider on the back rank that it was shielding the king
//     from, which Chess960 layouts allow. A standard rook stands in the
//     corner, with nothing beyond it, so there it changes nothing.
//
// GenerateNoisy fills the list with the moves quiescence searches: the legal
// captures, en passant included, and the promotions to a queen, capturing or
// not. It uses the same kingSafety masks, and a test checks it against
// GenerateLegal filtered to those moves on random playouts. Its pawn moves
// have their own function: passing the promotion types to one shared
// function as a slice slowed GenerateLegal from 102.1 to 104.6 ns per
// position.
//
// GenerateQuiet fills the list with every other legal move: quiet moves,
// castling and every underpromotion, capturing or not. GenerateNoisy and
// GenerateQuiet together make exactly the legal moves, each once, which tests
// check on random playouts, so the search can generate the quiet moves only
// at nodes that need them. Within each list the moves come in GenerateLegal's
// relative order, so a stable ordering is the same either way.
//
// IsLegal reports whether a move, which may be any 16-bit value, such as a
// move from the transposition table that belongs to another position, is
// legal here. It checks the one move with the masks generation uses instead
// of generating, and tests check it against the generator on every 16-bit
// value in the test positions.
//
// The MoveList holds MaxMoves (512) moves. A test derives 323 as the most
// legal moves any position ParseFEN accepts can have, from the attack tables
// and the material rule, so a count masked to the capacity never wraps.
//
// Perft counts the leaf nodes of the legal move tree to a depth. At depth 1
// it counts the generated moves without making them, and Perft(0) is 1. The
// perft tests specify move generation. The fast set runs in every go test, and
// a second walk of it makes every move, leaves included, with the hash and the
// unmake checked. That walk runs one ply shallower on its three largest
// positions to stay within the test time budget. The deep set runs only when
// STONE_PERFT_DEEP=1, because it takes seconds rather than milliseconds.
//
// PerftMakeLeaves counts the same tree but makes and unmakes every move,
// leaves included, so every node pays for generation, make and hash. It also
// returns the wrapping sum of the leaves' incremental keys, one add per leaf:
// a test compares it with keys computed from scratch, so a shortcut that
// skips making the leaves fails. A sum, unlike XOR, does not cancel a leaf
// reached twice by transposition. Perft and PerftMakeLeaves are the bulk and
// every-leaf-made speed measures in docs/performance.md, and both use the
// GenerateLegal and Make that search uses: the only perft-only step is
// counting the list at depth 1.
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
// Castling rights are cleared by the layout's mask per square, applied to
// both the from and to squares, so moving a king or rook, or capturing a rook
// on its start square, drops the right. A castling move goes from the king's
// square to its rook's, and the rook's square finds its rule: its lost mask is
// that one right, and the right's bit index is the rule. Make lifts both
// pieces before putting them on their targets, so it is right however the
// squares overlap, even when the king does not move; it records no capture.
// The halfmove clock is masked to zero
// by a pawn move or a capture, and the fullmove number advances after Black's
// move. Both clocks saturate at 65535 instead of wrapping, without a branch,
// so every position written as FEN reads back equal and a halfmove clock past
// the fifty-move limit stays past it. Unmake restores both from the Undo.
// After a double push, the en passant square is set only if epCaptureLegal
// finds a legal capture, the same rule as ParseFEN.
//
// Changes says, before a legal move is made, which pieces it takes off which
// squares and puts on which, from the same rules and layout as Make, for the
// NNUE accumulator. The first removal is the moving piece from its square
// and the first addition what lands: the piece, the promoted piece, or the
// king on its castling target. The second removal is what the move captures,
// from the en passant victim's square for en passant, or the castling rook;
// the second addition is the castling rook on its target, and otherwise
// chess.NoPiece on chess.NoSquare. A chess.NoPiece entry changes nothing.
// Removing both and then adding both gives Make's placement however the
// squares overlap, and tests check it for every move of the perft walk and
// the random playouts. A table by move kind selects each entry with masks,
// so the method has no branch. It does not fit the inline budget, and is
// called once for each move the accumulator follows, beside an update that
// costs far more.
//
// The history is a ring of HistoryKeys (256) keys inside the position. Make
// pushes the hash from before the move, and Unmake pops it back as the hash,
// so Undo does not store the hash. Make returns the key it overwrote and
// Unmake writes it back, so == holds even after the ring has wrapped. The
// ring counts its pushes less its pops, which is the plies played since the
// position was set up, and the count's low 8 bits are the head, so indexing
// needs no bounds check and counting costs nothing extra. The count is 64
// bits, so it never wraps. A repetition reaches back at most FiftyMovePlies
// (100) plies before the fifty-move rule ends the game, and only as far as
// the plies played, because keys from before the position was set up were
// never pushed. The ring and the castling layout make a Position 2416 bytes,
// and copying one costs about 30 ns, so the search must make and unmake one
// position in place rather than copy it.
//
// MakeNull passes the move to the other side, for the search's null-move
// pruning, and returns an Undo for UnmakeNull, which restores the position
// exactly. The side to move must not be in check: the search never passes
// in check, and passing then would leave the side not to move in check. It
// pushes the hash onto the history like Make, clears the en passant square,
// so the position hashes as if parsed with the other side to move, advances
// the fullmove number like Make, and sets the halfmove clock to zero. The
// repetition scan reaches back only as far as the clock, so it stops at the
// null move without a field of its own: a position before the null move
// cannot be repeated through it. Inside the null move's subtree the
// fifty-move count starts again, so the search passes only while the clock
// is well short of the limit.
//
// InCheck reports whether the side to move is attacked. ParseFEN rejects a
// position whose side not to move is in check, so that side never is.
//
// Checks gives what decides whether a move of the side to move gives check,
// computed once per position: the squares from which each piece type attacks
// the enemy king, and the shields, our pieces that stand alone between that
// king and one of our sliders. GivesCheck then answers for one legal move
// without making it, for any move but a promotion or an en passant capture:
// the piece lands on a square its type checks from, or a shield leaves its
// line through the king. The squares are read with the moving piece still on
// its old square. That is exact, because a slider that could check through its
// own old square would be attacking the king already. Castling moves two
// pieces, so it alone is made and unmade. A test compares every such move of
// random playouts with making it.
//
// IsDraw reports whether a position below the search root is drawn by rule,
// given its ply, its distance from the root. The search never asks at the
// root, so the root is never scored as a draw. The rules run in the order of
// docs/roadmap.md, Phase 2:
//   - a halfmove clock of FiftyMovePlies or more is a draw unless the side to
//     move is checkmated. Only that case generates moves. IsDraw returns
//     there, so the repetition scan runs only with a clock below 100 and
//     never reaches past the ring;
//   - insufficient material: besides the kings, a single knight, or only
//     bishops, any number or none, all on squares of one colour. KNNvK and
//     KNvKN are not draws, because mate is still possible;
//   - repetition: the hash is compared with the keys of the same side to
//     move, from four plies back to the smaller of the halfmove clock and the
//     plies played. An earlier occurrence after the root is a draw at once,
//     twofold inside the tree. One at the root or before it is game history
//     and counts toward threefold, so two are needed. Castling rights and the
//     en passant square are in the hash, so positions that differ in them do
//     not repeat.
//
// Repeated reports whether the position occurred earlier, in the search or
// the game, within the same reach, whether or not that is a draw yet; at the
// fifty-move limit it reports false. The search uses it to refuse
// transposition-table cutoffs whose score may depend on the path.
//
// AttackersTo gives the pieces of both colours that attack a square. It takes
// the occupancy as a parameter rather than reading it from the position. A
// caller can then lift a piece off the board, for example the king when
// finding the squares it may not move to, a pawn captured en passant, or each
// capturer in the search's static exchange evaluation, and see the attacks
// through it. The occupancy only blocks sliders: a lifted piece that attacks
// the square is still in the result, so a caller masks it out.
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
//
// FlippedKey is the key of the colour-flipped position: the board mirrored
// rank for rank with the colours swapped, the castling rights and en passant
// square mirrored with it, and the other side to move. It is computed from
// the same tables, never by building the flipped position, so a position and
// its flip can share one key in the training tools. The engine never reads
// it.
package board
