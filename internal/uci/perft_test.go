package uci

import (
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

const (
	perftRejectedPrefix = "info string go perft rejected: "
	kiwipeteFEN         = "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"
)

var divideCases = []struct {
	name, position, command string
	want                    []string
}{
	{
		"start position at depth 3", "position startpos", "go perft 3",
		[]string{
			"a2a3: 380", "a2a4: 420", "b1a3: 400", "b1c3: 440", "b2b3: 420", "b2b4: 421", "c2c3: 420",
			"c2c4: 441", "d2d3: 539", "d2d4: 560", "e2e3: 599", "e2e4: 600", "f2f3: 380", "f2f4: 401",
			"g1f3: 440", "g1h3: 400", "g2g3: 420", "g2g4: 421", "h2h3: 380", "h2h4: 420",
			"", "Nodes searched: 8902",
		},
	},
	{
		"promotions in move text order", "position fen 4k3/P7/8/8/8/8/8/4K3 w - - 0 1", "go perft 1",
		[]string{
			"a7a8b: 1", "a7a8n: 1", "a7a8q: 1", "a7a8r: 1",
			"e1d1: 1", "e1d2: 1", "e1e2: 1", "e1f1: 1", "e1f2: 1",
			"", "Nodes searched: 9",
		},
	},
	{
		"checkmated side has no root moves", "position startpos moves f2f3 e7e5 g2g4 d8h4", "go perft 2",
		[]string{"", "Nodes searched: 0"},
	},
	{
		"depth zero counts the position itself", "position startpos", "go perft 0",
		[]string{"", "Nodes searched: 1"},
	},
	{
		"tabs and repeated spaces", "position startpos", "go\tperft  1",
		[]string{
			"a2a3: 1", "a2a4: 1", "b1a3: 1", "b1c3: 1", "b2b3: 1", "b2b4: 1", "c2c3: 1",
			"c2c4: 1", "d2d3: 1", "d2d4: 1", "e2e3: 1", "e2e4: 1", "f2f3: 1", "f2f4: 1",
			"g1f3: 1", "g1h3: 1", "g2g3: 1", "g2g4: 1", "h2h3: 1", "h2h4: 1",
			"", "Nodes searched: 20",
		},
	},
}

func TestGoPerftDividesTheRootMoves(t *testing.T) {
	for _, c := range divideCases {
		t.Run(c.name, func(t *testing.T) {
			e := newEngine()
			e.handle(c.position)
			e.handle(c.command)
			if got := e.lines(); !slices.Equal(got, c.want) {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestGoPerftTotalEqualsPerftAndKeepsThePosition(t *testing.T) {
	for depth := range 4 {
		e := newEngine()
		e.handle("position fen " + kiwipeteFEN)
		before := e.pos
		lines, total := divide(&e.pos, uint(depth))
		if want := before.Perft(uint(depth)); total != want {
			t.Errorf("depth %d: total %d, want Perft %d", depth, total, want)
		}
		if !slices.IsSorted(lines) {
			t.Errorf("depth %d: lines %q are not sorted", depth, lines)
		}
		if e.pos != before {
			t.Errorf("depth %d: position changed to %q", depth, e.pos.FEN())
		}
	}
}

var rejectedDepths = []struct {
	name, command, reason string
}{
	{"missing depth", "go perft", "0 arguments"},
	{"two depths", "go perft 3 4", "2 arguments"},
	{"non-numeric depth", "go perft x", `depth "x"`},
	{"negative depth", "go perft -1", `depth "-1"`},
	{"fractional depth", "go perft 1.5", `depth "1.5"`},
	{"depth past 255", "go perft 256", `depth "256"`},
}

func TestGoPerftRejectsABadDepth(t *testing.T) {
	for _, c := range rejectedDepths {
		t.Run(c.name, func(t *testing.T) {
			e := newEngine()
			e.handle(c.command)
			got := e.lines()
			if len(got) != 1 || !strings.HasPrefix(got[0], perftRejectedPrefix) || !strings.Contains(got[0], c.reason) {
				t.Fatalf("output %q, want one %q line containing %q", got, perftRejectedPrefix, c.reason)
			}
			if e.pos != board.StartPosition() {
				t.Fatalf("position changed to %q", e.pos.FEN())
			}
		})
	}
}

func TestGoPerftAcceptsDepth255(t *testing.T) {
	if _, err := parsePerftDepth([]string{"255"}); err != nil {
		t.Fatalf("parsePerftDepth(255): %v", err)
	}
}
