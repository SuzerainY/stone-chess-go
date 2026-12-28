package eval

import (
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	randomPawnPositions = 20000
	maxPawns            = 8
)

var kingCheckSquares = chess.D2.Bitboard() | chess.F2.Bitboard() | chess.D7.Bitboard() | chess.F7.Bitboard()

type pawnOnBoard struct {
	file, relativeRank int
}

func pawnsOf(b chess.Bitboard, c chess.Color) []pawnOnBoard {
	var pawns []pawnOnBoard
	for b != 0 {
		sq := b.PopLSB()
		r := int(sq.Rank())
		if c == chess.Black {
			r = int(chess.Rank8) - r
		}
		pawns = append(pawns, pawnOnBoard{file: int(sq.File()), relativeRank: r})
	}
	return pawns
}

func adjacent(a, b int) bool {
	return a-b == 1 || b-a == 1
}

func referencePawnDefects(own, enemy []pawnOnBoard) PawnDefects {
	var d PawnDefects
	var perFile [chess.NumFiles]int
	for _, p := range own {
		perFile[p.file]++
		isolated := !slices.ContainsFunc(own, func(q pawnOnBoard) bool { return adjacent(q.file, p.file) })
		supported := slices.ContainsFunc(own, func(q pawnOnBoard) bool {
			return adjacent(q.file, p.file) && q.relativeRank <= p.relativeRank
		})
		stopAttacked := slices.ContainsFunc(enemy, func(q pawnOnBoard) bool {
			return adjacent(q.file, p.file) && 7-q.relativeRank == p.relativeRank+2
		})
		opposed := slices.ContainsFunc(enemy, func(q pawnOnBoard) bool {
			return q.file == p.file && 7-q.relativeRank > p.relativeRank
		})
		backward := !isolated && !supported && stopAttacked
		d[[2]PawnDefect{IsolatedUnopposed, IsolatedOpposed}[indicator(opposed)]] += indicator(isolated)
		d[[2]PawnDefect{BackwardUnopposed, BackwardOpposed}[indicator(opposed)]] += indicator(backward)
	}
	for _, n := range perFile {
		d[Doubled] += max(n-1, 0)
	}
	return d
}

func pawnFEN(white, black chess.Bitboard) string {
	var b strings.Builder
	for r := chess.Rank8; ; r-- {
		empty := 0
		for f := range chess.File(chess.NumFiles) {
			sq := chess.NewSquare(f, r)
			c := map[bool]string{true: "P"}[white.Has(sq)] + map[bool]string{true: "p"}[black.Has(sq)] +
				map[bool]string{true: "K"}[sq == chess.E1] + map[bool]string{true: "k"}[sq == chess.E8]
			if c == "" {
				empty++
				continue
			}
			if empty > 0 {
				b.WriteByte(byte('0' + empty))
				empty = 0
			}
			b.WriteString(c)
		}
		if empty > 0 {
			b.WriteByte(byte('0' + empty))
		}
		if r == chess.Rank1 {
			break
		}
		b.WriteByte('/')
	}
	b.WriteString(" w - - 0 1")
	return b.String()
}

func randomPawns(source *chess.SplitMix, allowed chess.Bitboard) chess.Bitboard {
	var b chess.Bitboard
	for range source.Below(maxPawns + 1) {
		b |= chess.Square(source.Below(chess.NumSquares)).Bitboard() & allowed
	}
	return b
}

func TestPawnDefectsMatchAPawnByPawnCount(t *testing.T) {
	inner := ^(chess.Rank1.Bitboard() | chess.Rank8.Bitboard() | kingCheckSquares)
	source := chess.SplitMix(1)
	for range randomPawnPositions {
		white := randomPawns(&source, inner)
		black := randomPawns(&source, inner&^white)
		p := mustParse(t, pawnFEN(white, black))
		for c := range chess.Color(chess.NumColors) {
			own, enemy := [2]chess.Bitboard{white, black}[c], [2]chess.Bitboard{black, white}[c]
			want := referencePawnDefects(pawnsOf(own, c), pawnsOf(enemy, c.Other()))
			if got := CountPawnDefects(&p, c); got != want {
				t.Fatalf("%s, %v: defects %v, want %v", pawnFEN(white, black), c, got, want)
			}
		}
	}
}

var namedPawnStructures = []struct {
	name string
	fen  string
	c    chess.Color
	want PawnDefects
}{
	{
		"an isolated pawn facing an enemy pawn", "4k3/4p3/8/8/4P3/8/8/4K3 w - - 0 1", chess.White,
		PawnDefects{IsolatedOpposed: 1},
	},
	{
		"an isolated pawn on a half-open file", "4k3/8/8/8/4P3/8/8/4K3 w - - 0 1", chess.White,
		PawnDefects{IsolatedUnopposed: 1},
	},
	{
		"an enemy pawn behind does not oppose", "4k3/8/8/8/4P3/4p3/8/4K3 w - - 0 1", chess.White,
		PawnDefects{IsolatedUnopposed: 1},
	},
	{
		"doubled isolated pawns", "4k3/8/8/4P3/4P3/8/8/4K3 w - - 0 1", chess.White,
		PawnDefects{IsolatedUnopposed: 2, Doubled: 1},
	},
	{
		"tripled pawns", "4k3/8/4P3/4P3/4P3/8/3P4/4K3 w - - 0 1", chess.White,
		PawnDefects{Doubled: 2},
	},
	{
		"backward d6 with its stop attacked", "3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25",
		chess.Black,
		PawnDefects{BackwardUnopposed: 1},
	},
	{
		"d6 beside e6 is not backward", "3r2k1/pp3ppp/2npp3/8/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25",
		chess.Black,
		PawnDefects{},
	},
	{
		"backward e6 behind d5", "1k2r3/ppp3pp/4pn2/3p4/3P1P2/5N2/PPP3PP/1K2R3 w - - 0 25", chess.Black,
		PawnDefects{BackwardUnopposed: 1},
	},
	{
		"e6 beside d6 is not backward", "1k2r3/ppp3pp/3ppn2/8/3P1P2/5N2/PPP3PP/1K2R3 w - - 0 25", chess.Black,
		PawnDefects{},
	},
	{
		"backward pawns with and without an enemy pawn ahead", "4k3/8/3p4/2p5/2P5/1P1P4/8/4K3 w - - 0 1",
		chess.White,
		PawnDefects{BackwardOpposed: 1, BackwardUnopposed: 1},
	},
	{
		"a supporter on the same rank", "4k3/8/8/4p3/8/2PP4/8/4K3 w - - 0 1", chess.White,
		PawnDefects{},
	},
	{
		"two isolated pawns after b2-c2", "3rk3/pp3ppp/8/8/8/8/P1P2PPP/3RK3 w - - 0 30", chess.White,
		PawnDefects{IsolatedOpposed: 1, IsolatedUnopposed: 1},
	},
	{
		"the a-file does not wrap to the h-file", "4k3/8/8/8/8/8/P6P/4K3 w - - 0 1", chess.White,
		PawnDefects{IsolatedUnopposed: 2},
	},
}

func TestPawnDefectsOfNamedStructures(t *testing.T) {
	for _, tt := range namedPawnStructures {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if got := CountPawnDefects(&p, tt.c); got != tt.want {
				t.Fatalf("defects %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPawnDefectsOfTheMirroredPositionSwapColours(t *testing.T) {
	for _, fen := range []string{
		"3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25",
		"4k3/8/3p4/2p5/2P5/1P1P4/8/4K3 w - - 0 1",
		"8/pp3kpp/2p5/8/8/1P6/PP3KPP/8 w - - 0 30",
	} {
		p, m := mustParse(t, fen), mustParse(t, mirroredFEN(fen))
		for c := range chess.Color(chess.NumColors) {
			if a, b := CountPawnDefects(&p, c), CountPawnDefects(&m, c.Other()); a != b {
				t.Errorf("%s, %v: defects %v, mirrored %v", fen, c, a, b)
			}
		}
	}
}

func TestPawnDefectsHaveNames(t *testing.T) {
	for d := range NumPawnDefects {
		if d.String() == "" {
			t.Errorf("pawn defect %d has no name", d)
		}
	}
}

func TestABlackBackwardPawnScoresItsWeightsForWhite(t *testing.T) {
	p := mustParse(t, "3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25")
	mg, eg := pawnStructure(p.Pieces(chess.WhitePawn), p.Pieces(chess.BlackPawn)).unpack()
	if wantMG, wantEG := -weights[backwardUnopposedMG], -weights[backwardUnopposedEG]; mg != wantMG || eg != wantEG {
		t.Errorf("pawn structure %d/%d, want %d/%d", mg, eg, wantMG, wantEG)
	}
}

func TestTheTraceTalliesTheSidesShowingEachPawnDefect(t *testing.T) {
	for _, p := range tracedPositions(t) {
		tr, ok := TraceOf(&p)
		if !ok {
			continue
		}
		var want PawnDefects
		for c := range chess.Color(chess.NumColors) {
			for d, n := range CountPawnDefects(&p, c) {
				want[d] += indicator(n > 0)
			}
		}
		if tr.Weak != want {
			t.Fatalf("%s: the trace tallies %v, want %v", p.FEN(), tr.Weak, want)
		}
	}
}
