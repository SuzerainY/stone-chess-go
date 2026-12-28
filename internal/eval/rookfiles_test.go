package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func referenceRookFiles(p *board.Position, c chess.Color) RookFiles {
	var r RookFiles
	own, enemy := p.Pieces(chess.NewPiece(c, chess.Pawn)), p.Pieces(chess.NewPiece(c.Other(), chess.Pawn))
	for rooks := p.Pieces(chess.NewPiece(c, chess.Rook)); rooks != 0; {
		file := rooks.PopLSB().File().Bitboard()
		noOwnPawn, enemyPawn := own&file == 0, enemy&file != 0
		r.Open += indicator(noOwnPawn && !enemyPawn)
		r.HalfOpen += indicator(noOwnPawn && enemyPawn)
	}
	return r
}

func TestRookFilesOfNamedPositions(t *testing.T) {
	cases := []struct {
		name string
		fen  string
		want [chess.NumColors]RookFiles
	}{
		{
			"both rooks on the open d-file", "3r2k1/pp3ppp/8/8/8/8/PP3PPP/3R2K1 w - - 0 25",
			[chess.NumColors]RookFiles{{Open: 1}, {Open: 1}},
		},
		{
			"White's rook on the c-file half-open against c6", "r5k1/pp3ppp/2p5/8/8/4P3/PP3PPP/2R3K1 w - - 0 25",
			[chess.NumColors]RookFiles{{HalfOpen: 1}, {}},
		},
		{
			"Black's rook on the e-file half-open against e3", "4r1k1/pp3ppp/2p5/8/8/4P3/PP3PPP/2R3K1 w - - 0 25",
			[chess.NumColors]RookFiles{{HalfOpen: 1}, {HalfOpen: 1}},
		},
		{
			"doubled rooks on an open file count once each", "6k1/pp3ppp/8/8/8/8/PP3PPP/3RR1K1 w - - 0 25",
			[chess.NumColors]RookFiles{{Open: 2}, {}},
		},
		{
			"a rook behind its own pawn", "6k1/pp3ppp/8/8/8/8/PP3PPP/5RK1 w - - 0 25",
			[chess.NumColors]RookFiles{},
		},
		{
			"no pawns leave every file open", "r5k1/8/8/8/8/8/8/R5K1 w - - 0 50",
			[chess.NumColors]RookFiles{{Open: 1}, {Open: 1}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustParse(t, c.fen)
			for side := range chess.Color(chess.NumColors) {
				if got := CountRookFiles(&p, side); got != c.want[side] {
					t.Errorf("%v: %+v, want %+v", side, got, c.want[side])
				}
			}
		})
	}
}

func TestRookFilesMatchACountRookByRook(t *testing.T) {
	for _, p := range tracedPositions(t) {
		for c := range chess.Color(chess.NumColors) {
			if got, want := CountRookFiles(&p, c), referenceRookFiles(&p, c); got != want {
				t.Fatalf("%s, %v: %+v, want %+v", p.FEN(), c, got, want)
			}
		}
	}
}

func TestOpenAndHalfOpenFilesAreWholeFilesByTheirPawns(t *testing.T) {
	source := chess.SplitMix(1)
	for range randomPawnPositions {
		own, enemy := randomPawns(&source, ^chess.Bitboard(0)), randomPawns(&source, ^chess.Bitboard(0))
		files := rookFileSetsOf(own, enemy)
		for f := range chess.File(chess.NumFiles) {
			file := f.Bitboard()
			noOwnPawn, enemyPawn := own&file == 0, enemy&file != 0
			want := rookFileSets{
				open:     [2]chess.Bitboard{0, file}[indicator(noOwnPawn && !enemyPawn)],
				halfOpen: [2]chess.Bitboard{0, file}[indicator(noOwnPawn && enemyPawn)],
			}
			if got := (rookFileSets{open: files.open & file, halfOpen: files.halfOpen & file}); got != want {
				t.Fatalf("own %#x, enemy %#x, file %d: %+v, want %+v", own, enemy, f, got, want)
			}
		}
	}
}

func TestRookFilesOfTheMirroredPositionSwapColours(t *testing.T) {
	for _, fen := range append(testFENs, "r5k1/pp3ppp/2p5/8/8/4P3/PP3PPP/2R3K1 w - - 0 25") {
		p, m := mustParse(t, fen), mustParse(t, mirroredFEN(fen))
		for c := range chess.Color(chess.NumColors) {
			if a, b := CountRookFiles(&p, c), CountRookFiles(&m, c.Other()); a != b {
				t.Errorf("%s, %v: %+v, mirrored %+v", fen, c, a, b)
			}
		}
	}
}
