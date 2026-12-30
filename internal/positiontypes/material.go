package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	endgamePhase       = 8
	lateMiddlePhase    = 16
	piecesOnPhase      = 9
	fewMen             = 5
	someMen            = 7
	edge               = 2
	pieceEdge          = 3
	mostPawnsToWinWith = 1
)

type imbalance struct {
	queens, rooks, minors int
	split                 int
	knights, bishops      int
	pawnsLow, pawnsHigh   int
}

var (
	queenVsTwoRooks       = imbalance{queens: 1, rooks: -2, pawnsLow: -1, pawnsHigh: 1}
	rookVsBishopAndKnight = imbalance{
		rooks: 1, minors: -2, split: 1, knights: -1, bishops: -1, pawnsLow: -1, pawnsHigh: 1,
	}
	exchange           = imbalance{rooks: 1, minors: -1, pawnsLow: -2}
	queenVsThreeMinors = imbalance{queens: 1, minors: -3, pawnsLow: -1, pawnsHigh: 1}
	pieceForPawns      = imbalance{minors: 1, pawnsLow: -3, pawnsHigh: -2}
)

func phasePawnEnding(f *features) bool {
	return f.phase == 0
}

func phaseEndgame(f *features) bool {
	return f.phase >= 1 && f.phase <= endgamePhase
}

func phaseLateMiddlegame(f *features) bool {
	return f.phase > endgamePhase && f.phase <= lateMiddlePhase
}

func phaseMiddlegame(f *features) bool {
	return f.phase > lateMiddlePhase
}

func men2To5(f *features) bool {
	return f.men <= fewMen
}

func men6To7(f *features) bool {
	return f.men > fewMen && f.men <= someMen
}

func men8Plus(f *features) bool {
	return f.men > someMen
}

func materialLevel(f *features) bool {
	return f.materialEdge() < edge
}

func materialEdge2(f *features) bool {
	return f.materialEdge() == edge
}

func materialEdge3Plus(f *features) bool {
	return f.materialEdge() >= pieceEdge
}

func queensOff(f *features) bool {
	return f.queens() == 0 && f.phase >= 1
}

func piecesOn(f *features) bool {
	return f.phase >= piecesOnPhase
}

func endgameWithoutQueens(f *features) bool {
	return f.phase <= endgamePhase && f.queens() == 0
}

func edgeFewPawns(f *features) bool {
	return f.materialEdge() >= edge && f.counts[f.stronger()][chess.Pawn] <= mostPawnsToWinWith
}

func extraPieceEnding(f *features) bool {
	return endgameWithoutQueens(f) && abs(f.pieces[chess.White]-f.pieces[chess.Black]) >= pieceEdge
}

func bishopPair(f *features, c chess.Color) bool {
	bishops := f.boards[c][chess.Bishop]
	return bishops&lightSquares != 0 && bishops&^lightSquares != 0
}

func bishopPairEdge(f *features) bool {
	return bishopPair(f, chess.White) != bishopPair(f, chess.Black)
}

func oppositeBishops(f *features) bool {
	white, black := f.boards[chess.White][chess.Bishop], f.boards[chess.Black][chess.Bishop]
	return white.Count() == 1 && black.Count() == 1 && (white&lightSquares == 0) != (black&lightSquares == 0)
}

func (pt *imbalance) matchesFor(f *features, c chess.Color) bool {
	us, them := &f.counts[c], &f.counts[c.Other()]
	knights, bishops := us[chess.Knight]-them[chess.Knight], us[chess.Bishop]-them[chess.Bishop]
	pawns := us[chess.Pawn] - them[chess.Pawn]
	return us[chess.Queen]-them[chess.Queen] == pt.queens && us[chess.Rook]-them[chess.Rook] == pt.rooks &&
		knights+bishops == pt.minors && knights*pt.split == pt.knights && bishops*pt.split == pt.bishops &&
		pawns >= pt.pawnsLow && pawns <= pt.pawnsHigh
}

func imbalanceRule(pattern *imbalance) func(*features) bool {
	return func(f *features) bool {
		return pattern.matchesFor(f, chess.White) || pattern.matchesFor(f, chess.Black)
	}
}
