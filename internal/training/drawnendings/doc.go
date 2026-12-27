// Package drawnendings builds and scores the drawn-endings set, a check that a
// net is reported on before release but that does not block it: endings from
// our own held-out self-play games that the tablebase calls drawn, on which a
// sound evaluation scores near zero. It compares the net's mean absolute score
// on them with the baseline's, `v1.0.0`'s hand-written evaluation. It is a tool
// package: the engine never imports it.
//
// Its rules are fixed before any result is computed. An ending is a position of
// at most MaxMen men, kings included, with no castling right, the positions the
// tablebase holds. Its type is its Signature, the material of each side,
// written as Syzygy names its files: the stronger side first, by the values 9,
// 5, 3, 3 and 1 of queen, rook, bishop, knight and pawn and then by its count
// of queens, rooks, bishops, knights and pawns in that order, each side a K and
// its pieces in that order, such as KRPvKR. The set has two sections, each
// judged on its own: endings of up to five men, and of six or seven.
//
// A Collector reads the held-out games of a labelled self-play run, those a
// netdata.Selector puts in its Validation set, so no game it trains on gives a
// position. A ply qualifies for its type when it is at least
// netdata.OpeningPlies, the game has held that type for netdata.ImbalancePlies
// plies, its position is an ending, and it passes netdata.PositionVerdict, the
// selection rules that read only the position and the move. No rule reads a
// label or an evaluator, so the baseline's own misjudgements are not filtered
// out. A game gives one position per type, at a ply drawn evenly from all the
// type's qualifying plies by chess.NumberedSplitMix of a fixed salt and the
// game's number, the types drawn in the order the game reaches them: the first
// qualifying ply is nearly always the moment of the capture that made the type,
// and the draw lets the set hold settled defences and late endings too.
// Material only falls or promotes, so a game never returns to a type it has
// left, and its qualifying plies are one span of the game. Only the drawn ply
// is a candidate: if the tablebase does not call it a draw, the game gives
// nothing for that type, which keeps the queries bounded. A position whose key,
// or whose colour flip's key, was taken before is not taken again, and a type
// takes at most CandidatesPerType candidates. Candidates are kept in the order
// they were met, game by game, so no type comes first by its name.
//
// The tablebase is Lichess's, asked for one position at a time, at least
// QueryGap apart, with UserAgent and the FEN alone. A refusal for too many
// requests or a server error waits RetryWait and is asked again, up to Attempts
// in all. A Labeller refuses to label unless the fingerprint it is given, the
// build's hand-written evaluation's from selfplay.HCEFingerprint, is
// imbalance.BaselineEvaluation. It walks the candidates in order and asks
// the tablebase only about one its selection could still take, stores the
// category and the baseline's score of each position it asks about, and stops
// when every section is full. It fails, after labelling, when a section has
// fewer draws than its entry in SectionMinimums.
//
// The selection keeps only the category draw: a cursed win or a blessed loss is
// a draw only by the fifty-move rule, and is left out. It takes the draws in
// file order until a section has its entry in SectionCaps, and at most
// TypeCapOf a type: TypeCap, or TrivialTypeCap for a trivial type, one whose
// sides have the same pieces and no pawns, such as KRvKR, or whose stronger
// side has a lone minor piece and nothing else, such as KBvKP, which cannot
// win, so the commonest dead draws cannot fill the set. Score repeats the same
// selection on the labelled file, so the positions scored are those the
// Labeller chose.
//
// The file holds one position a line, in tab-separated cells: the type, the
// game's number and the FEN as board.Position writes it. A labelled file begins
// with the line "evaluation <fingerprint>" and adds two cells: the tablebase's
// category, from the side to move's view, and the baseline's score in
// centipawns from the same view. Parse refuses any other line, a FEN written
// any other way, a position that is not an ending or not of its type, and an
// evaluation other than the baseline's.
//
// The report gives each section's positions asked about by category and the
// draws kept, and each type's positions asked about and those the tablebase did
// not call a draw, since a type whose drawn plies are mostly not draws says
// something by itself. For the baseline and the net it gives each one's mean
// absolute and mean signed score, over the section and for each type with at
// least ReportedAt draws kept. The signed score is from the stronger side's
// view, the side the type names first, so a type the evaluation overrates for
// the side with more material shows a positive mean whichever side is to move.
// A position whose sides have the same material has no stronger side: it counts
// in the mean absolute score but not in the signed one, which a type of equal
// material reports as n/a. It flags a section with fewer draws than its
// minimum, a section where the net's mean absolute score is above the
// baseline's, and a type where the net's is above FlagAbove centipawns; the
// signed mean beside it gives the direction.
package drawnendings
