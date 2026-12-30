package positiontags

import (
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const (
	chess960Starts           = 960
	chess960KingInCenter     = 306
	chess960StandardStart    = 518
	chess960LightBishopFiles = 4
	chess960QueenSquares     = 6
)

var chess960KnightPairs = [...][2]int{{0, 1}, {0, 2}, {0, 3}, {0, 4}, {1, 2}, {1, 3}, {1, 4}, {2, 3}, {2, 4}, {3, 4}}

func TestEveryThinShieldPositionOfTheWalkIsAThinShieldStart(t *testing.T) {
	var tagger Tagger
	walk(walkPositions, func(p *board.Position) {
		if tagger.Of(p).Has(ThinShield) && !startkinds.ThinShield(p) {
			t.Errorf("%q: thin-shield, but not startkinds.ThinShield", p.FEN())
		}
	})
}

func TestEveryWalkPositionWithBothKingsAtHomeInAMiddlegameIsUncastled(t *testing.T) {
	var tagger Tagger
	walk(walkPositions, func(p *board.Position) {
		s := tagger.Of(p)
		home := p.Pieces(chess.WhiteKing) == chess.E1.Bitboard() && p.Pieces(chess.BlackKing) == chess.E8.Bitboard()
		if home && s.Has(PhaseMiddlegame) && !s.Has(KingsUncastled) {
			t.Errorf("%q: both kings at home in a middlegame, but not kings-uncastled", p.FEN())
		}
	})
}

func placeOnEmpty(rank *[chess.NumFiles]byte, nth int, piece byte) {
	for i := range rank {
		nth -= indicator(rank[i] == 0)
		if nth < 0 {
			rank[i] = piece
			return
		}
	}
}

func chess960BackRank(n int) string {
	var rank [chess.NumFiles]byte
	rank[2*(n%chess960LightBishopFiles)+1] = 'B'
	n /= chess960LightBishopFiles
	rank[2*(n%chess960LightBishopFiles)] = 'B'
	n /= chess960LightBishopFiles
	placeOnEmpty(&rank, n%chess960QueenSquares, 'Q')
	pair := chess960KnightPairs[n/chess960QueenSquares]
	placeOnEmpty(&rank, pair[1], 'N')
	placeOnEmpty(&rank, pair[0], 'N')
	for _, piece := range []byte("RKR") {
		placeOnEmpty(&rank, 0, piece)
	}
	return string(rank[:])
}

func chess960Start(n int) string {
	rank := chess960BackRank(n)
	return strings.ToLower(rank) + "/pppppppp/8/8/8/8/PPPPPPPP/" + rank + " w - - 0 1"
}

func TestTheChess960NumberingGivesTheStandardStartAt518AndNoStartTwice(t *testing.T) {
	if got := chess960BackRank(chess960StandardStart); got != "RNBQKBNR" {
		t.Errorf("start %d is %s, want RNBQKBNR", chess960StandardStart, got)
	}
	seen := map[string]bool{}
	for n := range chess960Starts {
		seen[chess960BackRank(n)] = true
	}
	if len(seen) != chess960Starts {
		t.Errorf("%d different starts, want %d", len(seen), chess960Starts)
	}
}

func TestEveryChess960StartIsUncastledAnd306HaveAKingInTheCenter(t *testing.T) {
	var tagger Tagger
	inCenter := 0
	for n := range chess960Starts {
		s := tagsOfFEN(t, &tagger, chess960Start(n))
		if !s.Has(KingsUncastled) {
			t.Errorf("Chess960 start %d, %s: not kings-uncastled", n, chess960BackRank(n))
		}
		inCenter += indicator(s.Has(KingInCenter))
	}
	if inCenter != chess960KingInCenter {
		t.Errorf("%d Chess960 starts have a king in the center, want %d", inCenter, chess960KingInCenter)
	}
}

func TestAChess960KingThatStartsOnD1IsInTheCenterFromTheFirstMove(t *testing.T) {
	var tagger Tagger
	if s := tagsOfFEN(t, &tagger, "rnbkqbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBKQBNR w - - 0 1"); !s.Has(KingInCenter) {
		t.Errorf("RNBKQBNR: %q, want king-in-center", s)
	}
}
