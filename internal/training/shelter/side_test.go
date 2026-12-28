package shelter

import (
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const middlePieces = "Nd3 Qd4 Re4 qd5 re5 nd6 "

func fenOf(t *testing.T, pieces, castling string) string {
	t.Helper()
	var squares [chess.NumSquares]byte
	for token := range strings.FieldsSeq(pieces) {
		file, rank := token[1]-'a', token[2]-'1'
		squares[chess.NewSquare(chess.File(file), chess.Rank(rank))] = token[0]
	}
	rows := make([]string, 0, chess.NumRanks)
	for r := chess.Rank8; r <= chess.Rank8; r-- {
		rows = append(rows, rowOf(squares[chess.NewSquare(chess.FileA, r):][:chess.NumFiles]))
	}
	return strings.Join(rows, "/") + " w " + castling + " - 0 1"
}

func rowOf(row []byte) string {
	var b strings.Builder
	empty := 0
	for _, letter := range row {
		if letter == 0 {
			empty++
			continue
		}
		if empty > 0 {
			b.WriteByte(byte('0' + empty))
			empty = 0
		}
		b.WriteByte(letter)
	}
	if empty > 0 {
		b.WriteByte(byte('0' + empty))
	}
	return b.String()
}

func judged(t *testing.T, pieces, castling string, d chess.Color) Side {
	t.Helper()
	p, err := board.ParseFEN(fenOf(t, pieces, castling))
	if err != nil {
		t.Fatalf("%s: %v", pieces, err)
	}
	return Judge(&p, d, eval.Phase(&p))
}

func patternsOf(ps ...Pattern) Patterns {
	var s Patterns
	for _, p := range ps {
		s |= p.set()
	}
	return s
}

func TestJudgeFindsThePreRegisteredPatterns(t *testing.T) {
	cases := []struct {
		name   string
		pieces string
		d      chess.Color
		want   Side
	}{
		{"intact", "Kg1 Pf2 Pg2 Ph2 kg8 pf7 pg7 ph7", chess.White, Side{InPopulation: true}},
		{"h3 hook", "Kg1 Pf2 Pg2 Ph3 kg8 pf7 pg7 ph7", chess.White, Side{true, patternsOf(AdvancedOne)}},
		{"f4", "Kg1 Pf4 Pg2 Ph2 kg8 pf7 pg7 ph7", chess.White, Side{true, patternsOf(AdvancedTwo)}},
		{"no g-pawn", "Kg1 Pf2 Ph2 kg8 pf7 pg7 ph7", chess.White, Side{true, patternsOf(MissingShield, OpenFile)}},
		{
			"king on rank 2, g-pawn on 3", "Kg2 Pf2 Ph2 Pg3 kg8 pf7 pg7 ph7", chess.White,
			Side{true, patternsOf(AdvancedOne)},
		},
		{"storm on 4", "Kg1 Pf2 Pg2 Ph2 kg8 pf7 pg4 ph7", chess.White, Side{true, patternsOf(Storm)}},
		{"storm on 5 is too far", "Kg1 Pf2 Pg2 Ph2 kg8 pf7 pg5 ph7", chess.White, Side{InPopulation: true}},
		{
			"storm reaches past an advanced pawn", "Kg1 Pf2 Pg4 Ph2 kg8 pf7 pg6 ph7", chess.White,
			Side{true, patternsOf(AdvancedTwo, Storm)},
		},
		{
			"storm with no shield pawn", "Kg1 Pf2 Ph2 kg8 pf7 pg4 ph7", chess.White,
			Side{true, patternsOf(MissingShield, OpenFile, Storm)},
		},
		{
			"enemy pawn on the king's rank", "Kg2 Pf2 Pg3 Ph3 kg8 pf7 pg7 ph2", chess.White,
			Side{true, patternsOf(AdvancedOne)},
		},
		{
			"open e-file beside an f1 king", "Kf1 Pf2 Pg2 Ph2 kg8 pf7 pg7 ph7", chess.White,
			Side{true, patternsOf(OpenFile, UncastledCentre)},
		},
	}
	for _, c := range cases {
		if got := judged(t, middlePieces+c.pieces, "-", c.d); got != c.want {
			t.Errorf("%s: Judge = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestJudgeSeesEachSideFromItsOwnWingAndFirstRank(t *testing.T) {
	cases := []struct {
		name   string
		pieces string
		d      chess.Color
		want   Side
	}{
		{"queenside mirrored", "Kb1 Pa2 Pb3 Pc2 kg8 pf7 pg7 ph7", chess.White, Side{true, patternsOf(AdvancedOne)}},
		{"black on its own side", "Kg1 Pf2 Pg2 Ph2 kg8 pf7 pg7 ph6", chess.Black, Side{true, patternsOf(AdvancedOne)}},
		{"king on rank 3", "Kg3 Pf2 Pg2 Ph2 kg8 pf7 pg7 ph7", chess.White, Side{}},
		{"d-file king", "Kd1 Pf2 Pg2 Ph2 kg8 pf7 pg7 ph7", chess.White, Side{Shows: patternsOf(UncastledCentre)}},
	}
	for _, c := range cases {
		if got := judged(t, middlePieces+c.pieces, "-", c.d); got != c.want {
			t.Errorf("%s: Judge = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestJudgeNeedsPhaseTwelve(t *testing.T) {
	pieces := "Nd3 Re4 re5 nd6 Rc3 rc6 Nb3 Kg1 Pf2 Pg2 Ph3 kg8 pf7 pg7 ph7"
	if got := judged(t, pieces, "-", chess.White); got != (Side{}) {
		t.Fatalf("phase 11: Judge = %+v, want no side", got)
	}
	if got := judged(t, "nb6 "+pieces, "-", chess.White); got != (Side{true, patternsOf(AdvancedOne)}) {
		t.Fatalf("phase 12: Judge = %+v, want a side of the population showing a1", got)
	}
}

func TestUncastledCentreNeedsTheKingInTheCentreWithNoRightLeft(t *testing.T) {
	cases := []struct {
		name     string
		pieces   string
		castling string
		want     Side
	}{
		{"e1 without rights", "Ke1 Rh1 Pf2 Pg2 Ph2 kg8 pf7 pg7 ph7", "-", Side{Shows: patternsOf(UncastledCentre)}},
		{"e1 with a right", "Ke1 Rh1 Pf2 Pg2 Ph2 kg8 pf7 pg7 ph7", "K", Side{}},
		{"black's right only", "Ke1 Pf2 Pg2 Ph2 ke8 rh8 pf7 pg7 ph7", "k", Side{Shows: patternsOf(UncastledCentre)}},
		{
			"f2 is also the population", "Kf2 Pe3 Pg2 Ph2 kg8 pf7 pg7 ph7", "-",
			Side{true, patternsOf(UncastledCentre, MissingShield, OpenFile)},
		},
		{
			"c1 is mirrored to f1", "Kc1 Pa2 Pb2 Pc2 Pd2 kg8 pf7 pg7 ph7", "-",
			Side{true, patternsOf(UncastledCentre)},
		},
		{"b1 is not the centre", "Kb1 Pa2 Pb2 Pc2 kg8 pf7 pg7 ph7", "-", Side{InPopulation: true}},
	}
	for _, c := range cases {
		if got := judged(t, middlePieces+c.pieces, c.castling, chess.White); got != c.want {
			t.Errorf("%s: Judge = %+v, want %+v", c.name, got, c.want)
		}
	}
}
