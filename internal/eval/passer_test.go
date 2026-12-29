package eval

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestPasserValuesFollowTheTriangularFormulaByRank(t *testing.T) {
	want := [][6]int{
		{0, -1, 0, 0, 0, 0},
		{4, 7, -2, 7, 0, 0},
		{12, 23, -6, 21, 9, 9},
		{24, 47, -12, 42, 18, 18},
		{40, 79, -20, 70, 27, 27},
		{60, 119, -30, 105, 36, 36},
	}
	for i, w := range want {
		e := passers[chess.NewSquare(chess.FileE, chess.Rank2+chess.Rank(i))]
		if got := [...]int{e.mg, e.eg, e.freeMG, e.freeEG, e.enemyKing, e.ownKing}; got != w {
			t.Fatalf("relative rank %d: values %v, want %v", i+2, got, w)
		}
	}
}

func TestPassedPawnsHaveNoEnemyPawnAheadOnTheirOrAdjacentFilesAndLeadTheirFile(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		sq   chess.Square
		c    chess.Color
		want bool
	}{
		{"a lone pawn", "4k3/8/8/8/4P3/8/8/4K3 w - - 0 1", chess.E4, chess.White, true},
		{"an enemy pawn ahead on its file", "4k3/4p3/8/8/4P3/8/8/4K3 w - - 0 1", chess.E4, chess.White, false},
		{"the enemy pawn it faces", "4k3/4p3/8/8/4P3/8/8/4K3 w - - 0 1", chess.E7, chess.Black, false},
		{"an enemy pawn ahead on an adjacent file", "4k3/3p4/8/8/4P3/8/8/4K3 w - - 0 1", chess.E4, chess.White, false},
		{"an enemy pawn behind on an adjacent file", "4k3/8/8/8/4P3/3p4/8/4K3 w - - 0 1", chess.E4, chess.White, true},
		{"a Black pawn past a White one", "4k3/8/8/8/4P3/3p4/8/4K3 w - - 0 1", chess.D3, chess.Black, true},
		{"an enemy pawn beside it", "4k3/8/8/8/3pP3/8/8/4K3 w - - 0 1", chess.E4, chess.White, true},
		{"an enemy pawn two files away", "4k3/2p5/8/8/4P3/8/8/4K3 w - - 0 1", chess.E4, chess.White, true},
		{"the a-file does not wrap to the h-file", "4k3/7p/8/8/P7/8/8/4K3 w - - 0 1", chess.A4, chess.White, true},
		{"the h-file does not wrap to the a-file", "4k3/7p/8/8/P7/8/8/4K3 w - - 0 1", chess.H7, chess.Black, true},
		{"the front pawn of a doubled pair", "4k3/8/8/4P3/4P3/8/8/4K3 w - - 0 1", chess.E5, chess.White, true},
		{"the rear pawn of a doubled pair", "4k3/8/8/4P3/4P3/8/8/4K3 w - - 0 1", chess.E4, chess.White, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			own := whiteViewOf(p.Pieces(chess.NewPiece(tt.c, chess.Pawn)), tt.c)
			enemy := whiteViewOf(p.Pieces(chess.NewPiece(tt.c.Other(), chess.Pawn)), tt.c)
			if got := passedPawnSet(own, enemy).Has(tt.sq ^ whiteView[tt.c]); got != tt.want {
				t.Fatalf("pawn on %v passes = %v, want %v", tt.sq, got, tt.want)
			}
		})
	}
}

func passerTerm(p *board.Position) (int, int) {
	var pawns pawnEntry
	pawns.fill(p.Pieces(chess.WhitePawn), p.Pieces(chess.BlackPawn))
	return passedPawns(p, &pawns.passed)
}

func TestPassedPawnEndgameTermRewardsAFreeStopSquareAndTheKingRace(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		want int
	}{
		{"free, enemy king three away", "7k/8/4P3/8/8/8/8/K7 w - - 0 1", 95},
		{"enemy king beside the stop square", "5k2/8/4P3/8/8/8/8/K7 w - - 0 1", -29},
		{"own king two away", "7k/8/4P3/3K4/8/8/8/8 w - - 0 1", 176},
		{"a doubled pawn adds nothing", "7k/8/4P3/4P3/8/8/8/K7 w - - 0 1", 95},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if _, eg := passerTerm(&p); eg != tt.want {
				t.Fatalf("passed-pawn endgame term = %d, want %d", eg, tt.want)
			}
		})
	}
}

func TestAPasserGainsAsTheEnemyKingGoesFartherAndLosesAsItsOwnKingGoesFarther(t *testing.T) {
	tests := []struct {
		name         string
		nearestFirst []string
		ordered      func([]int) bool
	}{
		{"the enemy king", []string{
			"8/8/6k1/4P3/8/8/8/7K w - - 0 1",
			"8/8/7k/4P3/8/8/8/7K w - - 0 1",
			"8/8/8/4P3/8/8/k7/7K w - - 0 1",
			"8/8/8/4P3/8/8/8/k6K w - - 0 1",
		}, strictlyAscending},
		{"its own king", []string{
			"k7/8/8/3KP3/8/8/8/8 w - - 0 1",
			"k7/8/8/4P3/2K5/8/8/8 w - - 0 1",
			"k7/8/8/4P3/8/1K6/8/8 w - - 0 1",
			"k7/8/8/4P3/8/8/K7/8 w - - 0 1",
			"k7/8/8/4P3/8/8/8/K7 w - - 0 1",
		}, strictlyDescending},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, c := range []chess.Color{chess.White, chess.Black} {
				if values := passerEndgameValues(t, tt.nearestFirst, c); !tt.ordered(values) {
					t.Fatalf("colour %v: the passer's endgame values, king nearest first, are %v", c, values)
				}
			}
		})
	}
}

func strictlyDescending(values []int) bool {
	for i := 1; i < len(values); i++ {
		if values[i] >= values[i-1] {
			return false
		}
	}
	return true
}

func strictlyAscending(values []int) bool {
	reversed := slices.Clone(values)
	slices.Reverse(reversed)
	return strictlyDescending(reversed)
}

func passerEndgameValues(t *testing.T, whiteFENs []string, c chess.Color) []int {
	t.Helper()
	values := make([]int, len(whiteFENs))
	for i, fen := range whiteFENs {
		if c == chess.Black {
			fen = mirroredFEN(fen)
		}
		p := mustParse(t, fen)
		_, eg := passerTerm(&p)
		values[i] = eg * whiteSign[c]
	}
	return values
}

func TestPassedPawnTermIsNegatedForTheMirroredPosition(t *testing.T) {
	passerFENs := []string{"7k/8/4P3/3K4/8/8/8/8 w - - 0 1", "4k3/2p5/8/4P3/8/8/8/4K3 w - - 0 1"}
	for _, fen := range append(passerFENs, testFENs...) {
		p, mirrored := mustParse(t, fen), mustParse(t, mirroredFEN(fen))
		mg, eg := passerTerm(&p)
		mirroredMG, mirroredEG := passerTerm(&mirrored)
		if mirroredMG != -mg || mirroredEG != -eg {
			t.Errorf("%q scores (%d, %d), its mirror (%d, %d)", fen, mg, eg, mirroredMG, mirroredEG)
		}
	}
}

func TestPassedPawnsDecideTheseEndgames(t *testing.T) {
	tests := []struct{ name, better, worse string }{
		{"the rook pawn the king cannot catch", "8/8/P7/8/3k4/8/8/K7 w - - 0 1", "1k6/8/P7/8/8/8/8/K7 w - - 0 1"},
		{"a passer against a blocked pawn", "4k3/2p5/8/4P3/8/8/8/4K3 w - - 0 1", "4k3/3p4/8/4P3/8/8/8/4K3 w - - 0 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			better, worse := mustParse(t, tt.better), mustParse(t, tt.worse)
			if b, w := Evaluate(&better), Evaluate(&worse); b <= w {
				t.Fatalf("Evaluate(%q) = %d, want more than %q's %d", tt.better, b, tt.worse, w)
			}
		})
	}
}
