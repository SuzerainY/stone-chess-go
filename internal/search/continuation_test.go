package search

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	contRowBytes   = chess.NumPieces * chess.NumSquares * 2
	contTableBytes = chess.NumPieces * chess.NumSquares * contRowBytes
)

func TestTheContinuationTableHoldsOneRowForEveryPieceOnEverySquare(t *testing.T) {
	row, table := unsafe.Sizeof(contRow{}), unsafe.Sizeof(contTable{})
	if row != contRowBytes || table != contTableBytes {
		t.Fatalf("a row takes %d bytes and the table %d, want %d and %d (1.125 MiB)",
			row, table, contRowBytes, contTableBytes)
	}
	if historyLimit > math.MaxInt16 {
		t.Fatalf("the history limit %d does not fit a 16-bit entry", historyLimit)
	}
}

func TestPlayPointsItsPlyAtTheRowOfTheMovedPieceAndItsTarget(t *testing.T) {
	const ply = 3
	cases := []struct {
		name, fen, move string
		piece           chess.Piece
		to              chess.Square
	}{
		{"a pawn push", suiteFENs[0], "e2e4", chess.WhitePawn, chess.E4},
		{"a knight of the side to move", suiteFENs[0], "g1f3", chess.WhiteKnight, chess.F3},
		{"castling, the king taking its rook", "4k3/8/8/8/8/8/8/4K2R w K - 0 1", "e1g1", chess.WhiteKing, chess.H1},
		{"a promotion, by the pawn", "8/4P3/8/8/8/8/k7/4K3 w - - 0 1", "e7e8q", chess.WhitePawn, chess.E8},
		{"a black capture", "4k3/8/8/3p4/4P3/8/8/4K3 b - - 0 1", "d5e4", chess.BlackPawn, chess.E4},
	}
	for _, c := range cases {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		p := positionAfter(t, c.fen, "")
		m := legalMove(t, &p, c.move)
		u := s.play(&p, m, ply)
		p.Unmake(m, u)
		want := &s.cont.table[c.piece][c.to]
		if link := s.played[ply+contPlies]; link.read != want || link.write != want {
			t.Errorf("%s: %s left ply %d pointing elsewhere than the row of %v on %v",
				c.name, c.move, ply, c.piece, c.to)
		}
	}
}

func TestPassPointsItsPlyAtTheNullRowOfTheSideThatPassed(t *testing.T) {
	const ply = 4
	for _, fen := range []string{suiteFENs[0], "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1"} {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		p := positionAfter(t, fen, "")
		side := p.Side()
		p.UnmakeNull(s.pass(&p, ply))
		want := &s.cont.nullRows[side]
		if link := s.played[ply+contPlies]; link.read != want || link.write != want {
			t.Errorf("%q: a null move left ply %d pointing elsewhere than %v's null row", fen, ply, side)
		}
	}
}

func TestTheScorerReadsTheRowsOfTheTwoMovesBeforeItsPly(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[0], "")
	zero := &s.cont.zero
	if got := s.quietScorerAt(&p, 0).before; got != [contPlies]*contRow{zero, zero} {
		t.Fatal("the root reads a row other than the zero row")
	}
	s.play(&p, legalMove(t, &p, "e2e4"), 0)
	white := &s.cont.table[chess.WhitePawn][chess.E4]
	if got := s.quietScorerAt(&p, 1).before; got != [contPlies]*contRow{white, zero} {
		t.Fatal("ply 1 does not read the root move's row and then the zero row")
	}
	s.play(&p, legalMove(t, &p, "e7e5"), 1)
	black := &s.cont.table[chess.BlackPawn][chess.E5]
	if got := s.quietScorerAt(&p, 2).before; got != [contPlies]*contRow{black, white} {
		t.Fatal("ply 2 does not read the reply's row, of the other colour, and then its own side's row")
	}
}

func TestAQuietMoveScoresItsHistoryPlusBothRows(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[0], "")
	m := legalMove(t, &p, "g1f3")
	s.played[1] = linkTo(&s.cont.table[chess.BlackPawn][chess.E5])
	s.played[0] = linkTo(&s.cont.table[chess.WhitePawn][chess.E4])
	s.history[chess.White][butterfly(m)] = 100
	s.played[1].read[chess.WhiteKnight][chess.F3] = 20
	s.played[0].read[chess.WhiteKnight][chess.F3] = -3
	quiet := s.quietScorerAt(&p, 0)
	if got := quiet.score(m); got != 100+20-3 {
		t.Fatalf("g1f3 scores %d, want the history 100 plus 20 and -3 from the two rows", got)
	}
}

func TestAQuietCutoffTeachesTheRowsOfBothMovesBefore(t *testing.T) {
	const depth, ply = 6, 3
	p := positionAfter(t, suiteFENs[1], "")
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	rows := [contPlies]*contRow{&s.cont.table[chess.BlackKnight][chess.F6], &s.cont.table[chess.WhiteBishop][chess.C4]}
	s.played[ply+1], s.played[ply] = linkTo(rows[0]), linkTo(rows[1])
	order, cut := cutoffOrder(t, &p)
	s.recordCutoff(&p, order, cut, depth, ply)
	entry := func(row *contRow, m chess.Move) int16 { return row[p.PieceOn(m.From())][m.To()] }
	for _, row := range rows {
		if got := entry(row, order.searched(cut)); got <= 0 {
			t.Fatalf("the cutoff move's entry is %d, want above 0", got)
		}
		for i := range cut {
			tried := order.searched(i)
			if got := entry(row, tried); isQuiet(&p, tried) && got >= 0 || !isQuiet(&p, tried) && got != 0 {
				t.Fatalf("%v, searched before the cutoff, has entry %d", tried, got)
			}
		}
	}
}

func TestACutoffOnAPlayedLineTeachesAndScoresTheRowsOfThePliesBefore(t *testing.T) {
	const depth, ply, firstReward = 3, 6, historyScale * 3 * 3
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[0], "")
	for i, uci := range []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1c4", "f8c5"} {
		s.play(&p, legalMove(t, &p, uci), i)
	}
	capture, tried := legalMove(t, &p, "f3e5"), []chess.Move{legalMove(t, &p, "d2d3"), legalMove(t, &p, "b1c3")}
	castling := legalMove(t, &p, "e1g1")
	order := &moveOrder{}
	for _, m := range append([]chess.Move{capture}, append(tried, castling)...) {
		order.push(m, quietKey)
	}
	s.recordCutoff(&p, order, order.count-1, depth, ply)
	reply, before := &s.cont.table[chess.BlackBishop][chess.C5], &s.cont.table[chess.WhiteBishop][chess.C4]
	want := map[*int16]int16{
		&reply[chess.WhiteKing][chess.H1]: firstReward, &before[chess.WhiteKing][chess.H1]: firstReward,
		&reply[chess.WhitePawn][chess.D3]: -firstReward, &before[chess.WhitePawn][chess.D3]: -firstReward,
		&reply[chess.WhiteKnight][chess.C3]: -firstReward, &before[chess.WhiteKnight][chess.C3]: -firstReward,
	}
	if got := countNonZero(&s.cont.table); got != len(want) {
		t.Fatalf("the cutoff wrote %d entries, want the %d of the castling move and two quiet moves in two rows",
			got, len(want))
	}
	for entry, value := range want {
		if *entry != value {
			t.Fatalf("an entry holds %d, want %d", *entry, value)
		}
	}
	s.frames[ply].killers = killerPair{}
	quiet := s.quietScorerAt(&p, ply)
	if got := quiet.score(castling); got != 3*firstReward {
		t.Fatalf("castling scores %d, want its history and both rows' %d each", got, firstReward)
	}
	if got := quiet.score(tried[0]); got != -3*firstReward {
		t.Fatalf("d2d3 scores %d, want its history and both rows' %d each", got, -firstReward)
	}
}

func countNonZero(table *contTable) int {
	n := 0
	for i := range table {
		for j := range table[i] {
			for k := range table[i][j] {
				for _, e := range table[i][j][k] {
					if e != 0 {
						n++
					}
				}
			}
		}
	}
	return n
}

func TestContinuationEntriesStayWithinTheHistoryLimit(t *testing.T) {
	var row contRow
	for _, delta := range []int{maxHistoryDelta, -maxHistoryDelta} {
		for range 1000 {
			row.reward(chess.WhiteQueen, chess.D4, delta)
			if e := int(row[chess.WhiteQueen][chess.D4]); e > historyLimit || e < -historyLimit {
				t.Fatalf("a run of deltas %d took the entry to %d, outside ±%d", delta, e, historyLimit)
			}
		}
	}
	random := rand.New(rand.NewPCG(3, 4))
	for range 100_000 {
		delta := historyDelta(1 + random.IntN(30))
		if random.IntN(3) == 0 {
			delta = -delta
		}
		row.reward(chess.BlackRook, chess.A8, delta)
		if e := int(row[chess.BlackRook][chess.A8]); e > historyLimit || e < -historyLimit {
			t.Fatalf("the entry reached %d, outside ±%d", e, historyLimit)
		}
	}
}

func TestTheZeroRowStaysZeroThroughASearch(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[1], "")
	s.Search(&p, &Limits{Depth: 6, Nodes: NoNodeLimit})
	if s.cont.table == (contTable{}) {
		t.Fatal("a depth-6 search learnt no continuation, so this test cannot show the zero row is kept")
	}
	if s.cont.zero != (contRow{}) {
		t.Fatal("a search wrote to the zero row the plies before the root read")
	}
}

func TestNewGameForgetsTheContinuationRows(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[0], "")
	s.Search(&p, &Limits{Depth: 9, Nodes: NoNodeLimit})
	if s.cont.table == (contTable{}) || s.cont.nullRows == ([chess.NumColors]contRow{}) {
		t.Fatal("a depth-9 search left the table or the null rows empty, so this test cannot show NewGame clears them")
	}
	s.NewGame()
	if s.cont.table != (contTable{}) || s.cont.nullRows != ([chess.NumColors]contRow{}) {
		t.Fatal("NewGame kept continuation entries")
	}
}

var moveMakers = map[string]bool{"play": true, "pass": true}

func TestEveryMoveTheSearchMakesGoesThroughPlayOrPass(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	files := token.NewFileSet()
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && !moveMakers[f.Name.Name] {
				reportMakes(t, files, f)
			}
		}
	}
}

func reportMakes(t *testing.T, files *token.FileSet, f *ast.FuncDecl) {
	t.Helper()
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Make" || sel.Sel.Name == "MakeNull") {
			t.Errorf("%s: %s calls %s; make moves through play or pass, so the ply's continuation row is set",
				files.Position(call.Pos()), f.Name.Name, sel.Sel.Name)
		}
		return true
	})
}

func TestTheSourceScanFindsTheMakesInsidePlayAndPass(t *testing.T) {
	source, err := os.ReadFile("continuation.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "p.Make(m)") || !strings.Contains(string(source), "p.MakeNull()") {
		t.Fatal("play and pass no longer call Make and MakeNull, so the scan above would pass on any source")
	}
}

func BenchmarkForgetContinuation(b *testing.B) {
	s := NewSearcher(ignoreInfo, time.Now, DefaultHashMB)
	for b.Loop() {
		s.cont.forget()
	}
}

func BenchmarkNewGame(b *testing.B) {
	for _, mb := range []int{1, DefaultHashMB} {
		b.Run(fmt.Sprintf("%dMB", mb), func(b *testing.B) {
			s := NewSearcher(ignoreInfo, time.Now, mb)
			for b.Loop() {
				s.NewGame()
			}
		})
	}
}
