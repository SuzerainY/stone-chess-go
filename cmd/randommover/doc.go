// Randommover is a UCI engine that plays a uniformly random legal move. It is
// the opponent for the first search's evidence in roadmap Phase 2.
//
// It answers "uci", "isready", "ucinewgame", "position", "go" and "quit",
// and ignores every other command. "position" goes through uci.ParsePosition,
// so it accepts and rejects exactly what Stone does: a rejected command keeps
// the previous position and sends one "info string position rejected:
// <reason>" line. "go" ignores its limits and answers at once with a legal
// move, or "bestmove 0000" when there is none.
//
// The move is chosen with chess.SplitMix, scaled to the number of legal moves
// by the high half of a 128-bit product, so each move is equally likely to
// within 2^-56. The seed comes from -seed, or from the clock when the flag is
// not given, and the reply to "uci" always reports it in "info string seed
// <n>". One seed gives one sequence of choices for the life of the process:
// fastchess keeps the process across games, so the sequence carries on from
// game to game and the games differ, and a match replays from its seed.
package main
