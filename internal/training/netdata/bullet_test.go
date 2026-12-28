package netdata

import (
	"encoding/hex"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	startHex = "ffff00000000ffff" + "1342253100000000888888889bcaadb9" + "2300" + "02" + "04" + "04" + "02" + "0000"
	pawnFEN  = "4k3/8/8/8/8/8/4P3/4K3 b - - 0 1"
	pawnHex  = "1000000000001010" + "850d0000000000000000000000000000" + "88ff" + "00" + "04" + "04" + "03" + "0000"
)

var emptyRuns = regexp.MustCompile(`\.+`)

var roundTripFENs = []string{
	startFEN,
	pawnFEN,
	"r3k2r/1pp2ppp/8/3pP3/8/2N5/PPP2PPP/R3K2R w KQkq d6 0 12",
	"r3k2r/ppp2ppp/2n5/8/3Pp3/8/1PP2PPP/R3K2R b KQkq d3 0 12",
	"1Q2k3/8/8/8/8/8/q7/QQ2K3 b - - 0 70",
	"7k/8/8/7P/8/8/p7/5BK1 b - - 0 60",
	"rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1",
}

func recordOf(t *testing.T, fen string, score int, result selfplay.Result, ending selfplay.Ending) Record {
	t.Helper()
	p := positionOf(t, fen)
	return Record{Position: &p, Label: selfplay.Label{Score: score}, Result: result, Ending: ending}
}

func bulletBytes(r *Record) []byte {
	b := BulletBoardOf(r)
	return b.Append(nil)
}

func TestTheBulletLayoutIsPinned(t *testing.T) {
	tests := []struct {
		name   string
		record Record
		want   string
	}{
		{
			"the start, White to move and winning", recordOf(t, startFEN, 35, selfplay.WhiteWins, selfplay.Repetition),
			startHex,
		},
		{"Black to move and losing", recordOf(t, pawnFEN, -120, selfplay.WhiteWins, selfplay.FiftyMoves), pawnHex},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hex.EncodeToString(bulletBytes(&tt.record)); got != tt.want {
				t.Errorf("wrote %s, want %s", got, tt.want)
			}
		})
	}
}

func TestEachEndingHasItsPinnedCodeAtByte29(t *testing.T) {
	codes := map[selfplay.Ending]byte{
		selfplay.Checkmate: 0, selfplay.Stalemate: 1, selfplay.Repetition: 2, selfplay.FiftyMoves: 3,
		selfplay.Material: 4,
	}
	for ending, code := range codes {
		r := recordOf(t, startFEN, 0, selfplay.Drawn, ending)
		data := bulletBytes(&r)
		b, err := ParseBullet(data)
		if data[29] != code || err != nil || b.Ending != ending {
			t.Errorf("%v: byte 29 is %d, want %d, and reads back as %v, %v", ending, data[29], code, b.Ending, err)
		}
	}
	if len(codes) != int(selfplay.PlyCap) {
		t.Errorf("%d endings pinned, want every ending a game with a result can have", len(codes))
	}
}

func TestEachOutcomeIsTheSideToMovesResult(t *testing.T) {
	tests := []struct {
		fen    string
		result selfplay.Result
		want   Outcome
	}{
		{startFEN, selfplay.WhiteWins, Win},
		{startFEN, selfplay.BlackWins, Loss},
		{startFEN, selfplay.Drawn, Draw},
		{pawnFEN, selfplay.WhiteWins, Loss},
		{pawnFEN, selfplay.BlackWins, Win},
		{pawnFEN, selfplay.Drawn, Draw},
	}
	for _, tt := range tests {
		r := recordOf(t, tt.fen, 0, tt.result, selfplay.Checkmate)
		if got := bulletBytes(&r)[26]; got != byte(tt.want) {
			t.Errorf("%s, %v: outcome %d, want %d", tt.fen, tt.result, got, tt.want)
		}
	}
}

func placementOf(b *BulletBoard) string {
	occ, board := b.mailbox()
	ranks := make([]string, 0, chess.NumFiles)
	for rank := range chess.Rank8 + 1 {
		var row strings.Builder
		for file := range chess.FileH + 1 {
			sq := chess.NewSquare(file, rank)
			row.WriteString(squareText(occ.Has(sq), board[sq]))
		}
		ranks = append(ranks, row.String())
	}
	slices.Reverse(ranks)
	return emptyRuns.ReplaceAllStringFunc(strings.Join(ranks, "/"), func(run string) string {
		return strconv.Itoa(len(run))
	})
}

func squareText(occupied bool, pc chess.Piece) string {
	if occupied {
		return pc.String()
	}
	return "."
}

func sideToMovePlacement(fen string) string {
	fields := strings.Fields(fen)
	if fields[1] == "w" {
		return fields[0]
	}
	ranks := strings.Split(fields[0], "/")
	slices.Reverse(ranks)
	return swapCase(strings.Join(ranks, "/"))
}

func swapCase(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsUpper(r) {
			return unicode.ToLower(r)
		}
		return unicode.ToUpper(r)
	}, s)
}

func TestABulletBoardReadsBackAsTheSideToMovesView(t *testing.T) {
	for _, fen := range roundTripFENs {
		r := recordOf(t, fen, -ScoreLimit, selfplay.BlackWins, selfplay.Material)
		want := BulletBoardOf(&r)
		got, err := ParseBullet(bulletBytes(&r))
		if err != nil || got != want {
			t.Fatalf("%s: read %+v, %v, want %+v", fen, got, err, want)
		}
		if placement := placementOf(&got); placement != sideToMovePlacement(fen) {
			t.Errorf("%s: read %s, want %s", fen, placement, sideToMovePlacement(fen))
		}
	}
}

func TestEverySelectedPositionReadsBack(t *testing.T) {
	games := walkGames()
	s := newTestSelector(t, &testRecipe)
	read := 0
	for i := range games {
		s.Select(&games[i], func(r *Record) {
			want := BulletBoardOf(r)
			got, err := ParseBullet(want.Append(nil))
			if err != nil || got != want || placementOf(&got) != sideToMovePlacement(r.Position.FEN()) {
				t.Fatalf("%s: read %+v, %v, want %+v", r.Position.FEN(), got, err, want)
			}
			read++
		})
	}
	if read == 0 {
		t.Fatal("no position selected")
	}
}

func bulletOf(t *testing.T, h string) []byte {
	t.Helper()
	data, err := hex.DecodeString(h)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestParseBulletRefusesWhatNetdataNeverWrites(t *testing.T) {
	tests := []struct {
		name   string
		base   string
		change func([]byte) []byte
	}{
		{"a short record", startHex, func(d []byte) []byte { return d[:BulletSize-1] }},
		{"a long record", startHex, func(d []byte) []byte { return append(d, 0) }},
		{"bare kings", startHex, func(d []byte) []byte {
			copy(d, []byte{0x10, 0, 0, 0, 0, 0, 0, 0x10, 0xd5})
			clear(d[9:24])
			return d
		}},
		{"a seventh piece type", startHex, func(d []byte) []byte { d[8] = 0x16; return d }},
		{"a piece beyond the occupied squares", pawnHex, func(d []byte) []byte { d[9] = 0x1d; return d }},
		{"two kings for the side to move", startHex, func(d []byte) []byte { d[8] = 0x15; return d }},
		{"the wrong king square", startHex, func(d []byte) []byte { d[27] = 3; return d }},
		{"the wrong king square for the other side", startHex, func(d []byte) []byte { d[28] = 60; return d }},
		{"a pawn on the first rank", startHex, func(d []byte) []byte { d[8] = 0x10; return d }},
		{"a fourth outcome", startHex, func(d []byte) []byte { d[26] = 3; return d }},
		{"the ply cap's ending", startHex, func(d []byte) []byte { d[29] = 5; return d }},
		{"a padding byte", startHex, func(d []byte) []byte { d[31] = 1; return d }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseBullet(tt.change(bulletOf(t, tt.base))); !errors.Is(err, ErrBullet) {
				t.Errorf("err = %v, want %v", err, ErrBullet)
			}
		})
	}
}

func FuzzParseBullet(f *testing.F) {
	for _, h := range []string{startHex, pawnHex} {
		data, err := hex.DecodeString(h)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		b, err := ParseBullet(data)
		if err != nil {
			return
		}
		if written := b.Append(nil); !slices.Equal(written, data) {
			t.Fatalf("read %x, wrote %x", data, written)
		}
	})
}
