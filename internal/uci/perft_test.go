package uci

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const (
	perftRejectedPrefix = "info string go perft rejected: "
	kiwipeteFEN         = "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"
)

var (
	startDivide3 = []string{
		"a2a3: 380", "a2a4: 420", "b1a3: 400", "b1c3: 440", "b2b3: 420", "b2b4: 421", "c2c3: 420",
		"c2c4: 441", "d2d3: 539", "d2d4: 560", "e2e3: 599", "e2e4: 600", "f2f3: 380", "f2f4: 401",
		"g1f3: 440", "g1h3: 400", "g2g3: 420", "g2g4: 421", "h2h3: 380", "h2h4: 420",
		"", "Nodes searched: 8902",
	}
	timingLines = []*regexp.Regexp{regexp.MustCompile(`^Time: \d+ ms$`), regexp.MustCompile(`^NPS: \d+$`)}
)

var divideCases = []struct {
	name, position, command string
	want                    []string
}{
	{"start position at depth 3", "position startpos", "go perft 3", startDivide3},
	{"every leaf made at depth 3", "position startpos", "go perft 3 leaves", startDivide3},
	{
		"promotions in move text order", "position fen 4k3/P7/8/8/8/8/8/4K3 w - - 0 1", "go perft 1",
		[]string{
			"a7a8b: 1", "a7a8n: 1", "a7a8q: 1", "a7a8r: 1",
			"e1d1: 1", "e1d2: 1", "e1e2: 1", "e1f1: 1", "e1f2: 1",
			"", "Nodes searched: 9",
		},
	},
	{
		"castles as the king's move", "position fen 4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1", "go perft 1",
		[]string{
			"a1a2: 1", "a1a3: 1", "a1a4: 1", "a1a5: 1", "a1a6: 1", "a1a7: 1", "a1a8: 1",
			"a1b1: 1", "a1c1: 1", "a1d1: 1",
			"e1c1: 1", "e1d1: 1", "e1d2: 1", "e1e2: 1", "e1f1: 1", "e1f2: 1", "e1g1: 1",
			"h1f1: 1", "h1g1: 1", "h1h2: 1", "h1h3: 1", "h1h4: 1", "h1h5: 1", "h1h6: 1", "h1h7: 1", "h1h8: 1",
			"", "Nodes searched: 26",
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
		"depth zero with every leaf made", "position startpos", "go perft 0 leaves",
		[]string{"", "Nodes searched: 1"},
	},
	{
		"tabs and repeated spaces", "position startpos", "go\tperft  1\t leaves",
		[]string{
			"a2a3: 1", "a2a4: 1", "b1a3: 1", "b1c3: 1", "b2b3: 1", "b2b4: 1", "c2c3: 1",
			"c2c4: 1", "d2d3: 1", "d2d4: 1", "e2e3: 1", "e2e4: 1", "f2f3: 1", "f2f4: 1",
			"g1f3: 1", "g1h3: 1", "g2g3: 1", "g2g4: 1", "h2h3: 1", "h2h4: 1",
			"", "Nodes searched: 20",
		},
	},
}

func checkDivideOutput(t *testing.T, got, want []string) {
	t.Helper()
	counts := len(got) - len(timingLines)
	if counts < 0 || !slices.Equal(got[:counts], want) {
		t.Fatalf("got %q, want %q then the timing lines", got, want)
	}
	for i, re := range timingLines {
		if !re.MatchString(got[counts+i]) {
			t.Errorf("line %q, want a match for %s", got[counts+i], re)
		}
	}
}

func TestGoPerftDividesTheRootMoves(t *testing.T) {
	for _, c := range divideCases {
		t.Run(c.name, func(t *testing.T) {
			e := newEngine()
			e.handle(c.position)
			e.handle(c.command)
			checkDivideOutput(t, e.lines(), c.want)
		})
	}
}

func TestGoPerftTotalEqualsPerftAndKeepsThePosition(t *testing.T) {
	for _, count := range []perftCounter{(*board.Position).Perft, perftMakeLeaves} {
		for depth := range uint(4) {
			e := newEngine()
			e.handle("position fen " + kiwipeteFEN)
			before := e.pos
			roots, total := divide(&e.pos, depth, count)
			if want := before.Perft(depth); total != want {
				t.Errorf("depth %d: total %d, want Perft %d", depth, total, want)
			}
			if lines := divideLines(roots); !slices.IsSorted(lines) {
				t.Errorf("depth %d: lines %q are not sorted", depth, lines)
			}
			if e.pos != before {
				t.Errorf("depth %d: position changed to %q", depth, e.pos.FEN())
			}
		}
	}
}

var rejectedPerftArgs = []struct {
	name, command, reason string
}{
	{"missing depth", "go perft", "no depth"},
	{"two depths", "go perft 3 4", `mode "4"`},
	{"unknown mode", "go perft 3 bulk", `mode "bulk"`},
	{"argument after the mode", "go perft 3 leaves 4", `mode "leaves 4"`},
	{"mode before the depth", "go perft leaves 3", `depth "leaves"`},
	{"non-numeric depth", "go perft x", `depth "x"`},
	{"negative depth", "go perft -1", `depth "-1"`},
	{"fractional depth", "go perft 1.5", `depth "1.5"`},
	{"depth past 255", "go perft 256", `depth "256"`},
}

func TestGoPerftRejectsBadArguments(t *testing.T) {
	for _, c := range rejectedPerftArgs {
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
	if _, _, err := parsePerftArgs([]string{"255", leavesToken}); err != nil {
		t.Fatalf("parsePerftArgs(255 leaves): %v", err)
	}
}

func TestGoPerftModesSelectTheirCounters(t *testing.T) {
	cases := []struct {
		args []string
		want perftCounter
	}{
		{nil, (*board.Position).Perft},
		{[]string{leavesToken}, perftMakeLeaves},
	}
	for _, c := range cases {
		got, err := perftMode(c.args)
		if err != nil || reflect.ValueOf(got).Pointer() != reflect.ValueOf(c.want).Pointer() {
			t.Errorf("perftMode(%q) picks a different counter (err %v)", c.args, err)
		}
	}
}
