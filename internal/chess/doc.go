// Package chess defines the values every other package builds on: squares,
// files, ranks, colours, pieces, bitboards and the directions a bitboard can
// be shifted in.
//
// Squares are numbered rank by rank from a1 = 0 to h8 = 63, so bit n of a
// Bitboard is square n, the file is the low three bits and the rank the next
// three. White is 0 and Black is 1, so tables indexed by colour have two
// entries and the other colour is c^1. A Piece packs its type above its colour
// bit, which makes the twelve pieces the dense range 0 to 11 for tables indexed
// by piece.
//
// Values are made only from the declared constants and the constructors. A
// value outside its declared range is never produced, so methods do not check
// for one.
//
// Shift drops every bit that would leave the board. Nothing wraps from one
// edge of the board to the other, so a shifted bitboard needs no edge mask.
package chess
