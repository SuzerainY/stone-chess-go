// Package notation reads and writes chess notation for the testing tools:
// standard algebraic notation (SAN) and PGN game files. The engine never
// imports it; it is the boundary where game records from Lichess, fastchess
// and other programs are parsed and validated.
//
// SAN writes a legal move as PGN's export format does: the piece letter, the
// from-square's file, rank or both only when another legal move of the same
// piece type reaches the same square, "x" for captures (en passant included),
// "=Q" style promotions, O-O and O-O-O, and "+" or "#" when the move gives
// check or mate. Disambiguation counts only legal moves, so a pinned piece
// never forces a file or rank. ParseSAN is its inverse: it generates the legal
// moves, writes each one's SAN without the suffix, and returns the one equal
// to the text once its trailing "+", "#", "!" and "?" are removed. It is
// strict otherwise: castling is written with the letter O, promotions in
// upper case after "=", and a move that needs disambiguation must have it.
// Matching against the generator means the parser holds no rules of its own
// about which moves are legal. Both leave the position as they found it.
//
// ParseUCI reads a move as another engine writes it in UCI, such as the
// "bestmove" of an engine a tool runs: it returns the legal move whose text
// is equal, so promotions are in lower case, castling is the king's two-square
// move, and "0000" is never a move. A text no legal move has wraps
// ErrNoSuchMove, as for SAN.
//
// ParseGames reads any number of games from PGN text. Tag pairs come first,
// outside any variation, and a tag after a game's moves or result starts the
// next game. A closing brace or bracket without its opening one is an error,
// as is a tag inside a variation. Movetext tokens
// are move numbers (with or without a space before the move), SAN, brace and
// semicolon comments, numeric annotation glyphs ($n, dropped), recursive
// annotation variations and the result, which ends the game. Lines starting
// with "%" are skipped. Every mainline move is checked with ParseSAN from the
// position in the FEN tag, or the start position, and its comments are kept
// in order. StartFEN is that position as board writes it, set once the first
// move is read.
//
// A variation belongs to the mainline move before it, and holds an
// alternative to that move: lichess-bot, for example, writes the engine's
// principal variation there with its "[%eval]" comment at the end. Each
// first-level variation keeps its SAN tokens and comments as text, unchecked,
// because a variation's moves are only legal from the position before the
// move it replaces, which callers can replay when they need them. Deeper
// variations are skipped. Comments are kept as written; commands such as
// "[%clk]" are read by the tools that need them.
//
// Errors carry the game and ply where reading stopped and wrap one of the
// package's sentinel errors, ErrNoSuchMove, or a board FEN error.
package notation
