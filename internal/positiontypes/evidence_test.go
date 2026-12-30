package positiontypes

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const sampleFEN = "r2q1rk1/pp2bppp/2n1bn2/3p4/8/2N2NP1/PP2PPBP/R1BQ1RK1 w - - 0 10"

func provedPositions(t *testing.T) []board.Position {
	t.Helper()
	var positions []board.Position
	walk(checkedWalk, func(p *board.Position) { positions = append(positions, *p) })
	corpus, err := EmbeddedCorpus()
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range corpus {
		p, err := corpusPosition(line)
		if err != nil {
			t.Fatal(err)
		}
		positions = append(positions, p)
	}
	for _, e := range allExamples(t) {
		positions = append(positions, mustParse(t, e.fen))
	}
	return positions
}

func TestProveFindsTheTypesOfFindsAndAProofForEach(t *testing.T) {
	var tagger Tagger
	for _, p := range provedPositions(t) {
		proved, proofs := tagger.Prove(&p)
		if want := tagger.Of(&p); proved != want {
			t.Fatalf("%q: Prove %q, Of %q", p.FEN(), proved, want)
		}
		var tags Set
		for _, pr := range proofs {
			tags |= 1 << pr.Tag
			if len(pr.Parts) == 0 {
				t.Fatalf("%q: %s has an empty proof", p.FEN(), pr.Tag)
			}
		}
		if tags != proved {
			t.Fatalf("%q: proofs for %q, types %q", p.FEN(), tags, proved)
		}
	}
}

func numberOutOfLimits(pr *Proof) (Number, bool) {
	for _, part := range pr.Parts {
		for _, n := range part.Numbers {
			if n.Value < n.Min || n.Value > n.Max {
				return n, true
			}
		}
	}
	return Number{}, false
}

func TestEveryNumberInAProofMeetsItsLimits(t *testing.T) {
	var tagger Tagger
	for _, p := range provedPositions(t) {
		_, proofs := tagger.Prove(&p)
		for i := range proofs {
			if n, out := numberOutOfLimits(&proofs[i]); out {
				t.Fatalf("%q: %s: %s", p.FEN(), proofs[i].Tag, n.Text())
			}
		}
	}
}

func TestEveryTypeIsProvedOnSomeCorpusPosition(t *testing.T) {
	var tagger Tagger
	var proved Set
	for _, p := range provedPositions(t) {
		s, _ := tagger.Prove(&p)
		proved |= s
	}
	if proved != 1<<NumTags-1 {
		t.Errorf("types never proved: %q", ^proved&(1<<NumTags-1))
	}
}

func proofOf(t *testing.T, fen string, tag Tag) Proof {
	t.Helper()
	var tagger Tagger
	p := mustParse(t, fen)
	_, proofs := tagger.Prove(&p)
	for _, pr := range proofs {
		if pr.Tag == tag {
			return pr
		}
	}
	t.Fatalf("%s: no proof of %s", fen, tag)
	return Proof{}
}

func squaresIn(pr *Proof, side, role string) []chess.Square {
	var squares []chess.Square
	for _, part := range pr.Parts {
		for _, s := range part.Squares {
			if part.Side == side && s.Role == role {
				squares = append(squares, s.Squares...)
			}
		}
	}
	return squares
}

func TestProofsNameThePiecesThatMakeTheTypeHold(t *testing.T) {
	cases := []struct {
		fen        string
		tag        Tag
		side, role string
		want       []chess.Square
	}{
		{sampleFEN, IsolatedQueenPawn, "black", "pawn", []chess.Square{chess.D5}},
		{
			"r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQ1K1R b kq - 5 4", KingsUncastled, "white", "rook",
			[]chess.Square{chess.H1},
		},
		{
			"r2qkb1r/pp4pp/2n1pn2/3pN3/3P4/2P5/PP3PPP/R1BQKB1R w KQkq - 0 1", Outpost, "white", "knight",
			[]chess.Square{chess.E5},
		},
		{
			"r2qkb1r/pp4pp/2n1pn2/3pN3/3P4/2P5/PP3PPP/R1BQKB1R w KQkq - 0 1", Outpost, "white", "pawn",
			[]chess.Square{chess.D4},
		},
	}
	for _, c := range cases {
		pr := proofOf(t, c.fen, c.tag)
		if got := squaresIn(&pr, c.side, c.role); !slices.Equal(got, c.want) {
			t.Errorf("%s on %s: %s %s %v, want %v", c.tag, c.fen, c.side, c.role, got, c.want)
		}
	}
}

func TestTheSamplesProofCountsTwentyEightMen(t *testing.T) {
	pr := proofOf(t, sampleFEN, Men8Plus)
	if n := pr.Parts[0].Numbers[0]; n.What != "men, kings included" || n.Value != 28 || n.Min != 8 || n.Max != NoMax {
		t.Errorf("men-8-plus: %s", n.Text())
	}
}

func TestSafeChecksListsEachCheckItCounts(t *testing.T) {
	var tagger Tagger
	proved := 0
	for _, e := range allExamples(t) {
		p := mustParse(t, e.fen)
		_, proofs := tagger.Prove(&p)
		for _, pr := range proofs {
			if pr.Tag != SafeChecks {
				continue
			}
			proved++
			part := pr.Parts[0]
			if len(part.Moves) != part.Numbers[0].Value || part.Side != sideNames[p.Side()] {
				t.Errorf("%s: %s", e.fen, pr.Text())
			}
		}
	}
	if proved == 0 {
		t.Error("no example has safe checks")
	}
}

func TestARuleThatHoldsForOnlyOneSideKeepsOnlyThatSidesPart(t *testing.T) {
	pr := proofOf(t, sampleFEN, IsolatedQueenPawn)
	for _, part := range pr.Parts {
		if part.Side == "white" {
			t.Errorf("white's failed part was kept: %s", part.text())
		}
	}
}
