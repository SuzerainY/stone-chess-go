package depthgain

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const deepShift = 7

var alignFENs = []string{
	"r1bqkbnr/pppp1ppp/2n5/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R w KQkq - 2 3",
	"8/5k2/8/3K4/8/8/4P3/8 w - - 0 50",
	"6k1/5ppp/8/8/8/8/5PPP/3R2K1 b - - 0 30",
	"r3k2r/ppp2ppp/8/8/8/8/PPP2PPP/R3K2R w KQkq - 0 15",
}

func boardsOf(t *testing.T) []netdata.BulletBoard {
	t.Helper()
	boards := make([]netdata.BulletBoard, len(alignFENs))
	for i, fen := range alignFENs {
		p, err := board.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		rec := netdata.Record{Position: &p, Label: selfplay.Label{Score: 10 * i}, Result: selfplay.WhiteWins}
		boards[i] = netdata.BulletBoardOf(&rec)
	}
	return boards
}

func labelFiles(boards []netdata.BulletBoard, kept []int) (*bytes.Buffer, *bytes.Buffer) {
	shallow, deep := &bytes.Buffer{}, &bytes.Buffer{}
	for _, i := range kept {
		b := boards[i]
		shallow.Write(b.Append(nil))
		b.Score += deepShift
		deep.Write(b.Append(nil))
	}
	return shallow, deep
}

func alignAll(t *testing.T, boards []netdata.BulletBoard, shallow, deep io.Reader) ([]Labels, *Aligner, error) {
	t.Helper()
	a, err := NewAligner(shallow, deep)
	if err != nil {
		return nil, nil, err
	}
	var paired []Labels
	for i := range boards {
		labels, kept, err := a.Pair(&boards[i])
		if err != nil {
			return paired, a, err
		}
		if kept {
			paired = append(paired, labels)
		}
	}
	err = a.Done()
	return paired, a, err
}

func TestTheAlignerPairsTheRelabelsRecordsAndCountsThePositionsLeftOut(t *testing.T) {
	boards := boardsOf(t)
	shallow, deep := labelFiles(boards, []int{1, 3})
	paired, a, err := alignAll(t, boards, shallow, deep)
	if err != nil {
		t.Fatal(err)
	}
	want := []Labels{
		{Shallow: 10, Deep: 10 + deepShift, Outcome: boards[1].Outcome},
		{Shallow: 30, Deep: 30 + deepShift, Outcome: boards[3].Outcome},
	}
	if len(paired) != len(want) || paired[0] != want[0] || paired[1] != want[1] {
		t.Fatalf("paired %+v, want %+v", paired, want)
	}
	if a.Kept != 2 || a.LeftOut != 2 {
		t.Fatalf("kept %d and left out %d, want 2 and 2", a.Kept, a.LeftOut)
	}
}

func TestTheAlignerRefusesLabelFilesThatDoNotPair(t *testing.T) {
	boards := boardsOf(t)
	shallow, deep := labelFiles(boards, []int{0, 2})
	firstDeep := deep.Bytes()[:netdata.BulletSize]
	otherDeep := boards[3].Append(bytes.Clone(firstDeep))
	torn := shallow.Bytes()[:shallow.Len()-1]
	unselected, unselectedDeep := labelFiles(append(slices.Clip(boards), boards[0]), []int{0, 2, 4})
	cases := []struct {
		name          string
		shallow, deep io.Reader
		want          error
	}{
		{"a deep board differs", bytes.NewReader(shallow.Bytes()), bytes.NewReader(otherDeep), ErrDeepBoard},
		{"the deep file ends first", bytes.NewReader(shallow.Bytes()), bytes.NewReader(firstDeep), ErrLengths},
		{"a record is torn", bytes.NewReader(torn), bytes.NewReader(deep.Bytes()), io.ErrUnexpectedEOF},
		{"a record pairs with no selected position", unselected, unselectedDeep, ErrUnpaired},
	}
	for _, c := range cases {
		if _, _, err := alignAll(t, boards, c.shallow, c.deep); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}
