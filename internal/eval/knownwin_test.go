package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

var (
	knownWinFENs = []string{
		"8/8/8/3k4/8/8/7Q/4K3 w - - 0 1",
		"4k3/8/8/8/8/8/8/r3K3 w - - 0 1",
		"8/8/8/3k4/8/8/8/2B1KB2 w - - 0 1",
		"7k/8/8/8/8/8/8/2B1KN2 w - - 0 1",
		"4k3/8/8/8/8/8/PP6/R3K3 w - - 0 1",
		"7k/8/6K1/8/8/8/PPPPPPPP/2B3N1 b - - 0 1",
	}
	untouchedFENs = []string{
		"4k3/8/8/8/8/8/8/2B1K3 w - - 0 1",
		"4k3/8/8/8/8/8/8/1N2K3 w - - 0 1",
		"8/8/8/3k4/8/8/8/1N2K1N1 w - - 0 1",
		"8/8/8/3k4/8/4B3/8/2B1K3 w - - 0 1",
		"k7/8/8/8/8/8/P7/2B1K3 w - - 0 1",
		"4k3/8/8/8/8/8/P7/1N2K3 w - - 0 1",
		"4k3/8/8/8/8/8/PP6/4K3 w - - 0 1",
		"4k3/7p/8/8/8/8/8/R3K3 w - - 0 1",
		"4k3/8/8/8/8/8/8/4K3 w - - 0 1",
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
	}
)

func TestKnownWinHoldsExactlyWhereTheMopUpApplies(t *testing.T) {
	for _, fen := range append(append([]string{}, knownWinFENs...), untouchedFENs...) {
		p := mustParse(t, fen)
		white, black := p.Occupancy(chess.White), p.Occupancy(chess.Black)
		bare := white&(white-1) == 0 || black&(black-1) == 0
		_, applies := mopUpAttacker(&p)
		_, known := KnownWin(&p)
		if known != applies || HasBareKing(&p) != bare {
			t.Errorf("%s: known win %v and bare king %v, want %v and %v", fen, known, HasBareKing(&p), applies, bare)
		}
	}
}

func TestKnownWinIsScoredForTheSideToMove(t *testing.T) {
	white := mustParse(t, "8/8/8/3k4/8/8/7Q/4K3 w - - 0 1")
	black := mustParse(t, "8/8/8/3k4/8/8/7Q/4K3 b - - 0 1")
	forWhite, _ := KnownWin(&white)
	forBlack, _ := KnownWin(&black)
	if forWhite <= 0 || forBlack != -forWhite {
		t.Fatalf("the stronger side to move scores %d and the bare side %d, want opposite signs", forWhite, forBlack)
	}
}

func TestKnownWinIsTheLevelPlusMaterialPlusMopUp(t *testing.T) {
	tests := []struct {
		fen   string
		level int
	}{
		{"8/8/8/3k4/8/8/7Q/R3K3 w - - 0 1", heavyWin},
		{"8/8/8/3k4/8/8/PP6/R3K3 w - - 0 1", heavyWin},
		{"7k/8/8/8/8/8/8/2B1KN2 w - - 0 1", minorPairWin},
		{"8/8/8/3k4/8/8/8/2B1KB2 w - - 0 1", minorPairWin},
	}
	for _, tt := range tests {
		p := mustParse(t, tt.fen)
		got, _ := KnownWin(&p)
		if want := tt.level + winPoint*points(&p, chess.White) + mopUp(&p, chess.White); got != want {
			t.Errorf("%s: scores %d, want %d", tt.fen, got, want)
		}
	}
	rook := mustParse(t, "8/8/8/3k4/8/8/8/R3K3 w - - 0 1")
	rookAndQueen := mustParse(t, "8/8/8/3k4/8/8/7Q/R3K3 w - - 0 1")
	withRook, _ := KnownWin(&rook)
	withBoth, _ := KnownWin(&rookAndQueen)
	if withBoth-withRook != winPoint*winPoints[chess.Queen] {
		t.Fatalf("an extra queen adds %d, want %d", withBoth-withRook, winPoint*winPoints[chess.Queen])
	}
}

func TestEveryMinorPairWinScoresBelowEveryHeavyPieceWin(t *testing.T) {
	if most, least := minorPairWin+winPoint*mostMinorsPoints+maxMopUp, heavyWin+winPoint*heavyPoints; most >= least {
		t.Fatalf("a minor pair can score %d, a lone rook as little as %d", most, least)
	}
	minors := mustParse(t, "7k/8/6K1/8/8/8/PPPPPPPP/1NB2BN1 w - - 0 1")
	rook := mustParse(t, "8/8/8/3k4/8/8/8/R6K w - - 0 1")
	minorScore, _ := KnownWin(&minors)
	rookScore, _ := KnownWin(&rook)
	if minorScore >= rookScore {
		t.Fatalf("two bishops, two knights and eight pawns score %d, a rook %d", minorScore, rookScore)
	}
}

func TestKnownWinsLieWithinTheirBounds(t *testing.T) {
	cornered := mustParse(t, "8/8/8/8/8/8/8/k1K1B1N1 w - - 0 1")
	if got := mopUp(&cornered, chess.White); got > maxMopUp {
		t.Fatalf("a cornered king's mop-up is %d, above maxMopUp %d", got, maxMopUp)
	}
	for _, fen := range append(knownWinFENs, "7k/8/8/8/8/8/PPPP4/QQQQK3 w - - 0 1") {
		p := mustParse(t, fen)
		score, _ := KnownWin(&p)
		if score = max(score, -score); score < MinKnownWin || score > MaxKnownWin {
			t.Errorf("%s: |score| %d outside [%d, %d]", fen, score, MinKnownWin, MaxKnownWin)
		}
	}
}

func TestTheMopUpStillCountsBesideManyQueens(t *testing.T) {
	corner := mustParse(t, "7k/8/8/8/8/8/PPPP4/QQQQK3 w - - 0 1")
	centre := mustParse(t, "8/8/8/4k3/8/8/PPPP4/QQQQK3 w - - 0 1")
	inCorner, _ := KnownWin(&corner)
	inCentre, _ := KnownWin(&centre)
	want := mopUp(&corner, chess.White) - mopUp(&centre, chess.White)
	if got := inCorner - inCentre; got != want || got <= 0 {
		t.Fatalf("four queens: the cornered king scores %d more, want the mop-up's %d", got, want)
	}
}
