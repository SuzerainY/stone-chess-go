package conventions

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var hotFunctions = []string{
	"chess.Square.Bitboard",
	"chess.Bitboard.LSB",
	"chess.(*Bitboard).PopLSB",
	"chess.Bitboard.Shift",
	"chess.Bitboard.Has",
	"chess.Color.Other",
	"chess.NewPiece",
	"chess.Piece.Type",
	"chess.NewMove",
	"chess.Move.From",
	"chess.Move.To",
	"chess.Move.Kind",
	"chess.Move.Promotion",
	"chess.PawnAttacks",
	"chess.Line",
	"chess.RookAttacks",
	"chess.BishopAttacks",
	"chess.(*magic).index",
	"chess.(*magic).slot",
	"board.(*Position).put",
	"board.(*Position).remove",
	"board.(*Position).move",
	"board.(*Position).loseCastlingRights",
	"board.(*castlingLayout).ruleFor",
	"board.(*keyRing).push",
	"board.(*keyRing).pop",
	"board.saturatingAdd",
	"board.(*Position).Pieces",
	"board.(*Position).PieceOn",
	"board.(*Position).IsCapture",
	"board.(*Position).occupied",
	"board.(*Position).both",
	"board.(*Position).pawnAttackersTo",
	"board.(*Position).diagonalSliders",
	"board.(*Position).straightSliders",
	"board.(*Position).InCheck",
	"board.(*Position).GenerateLegal",
	"board.(*Position).targets",
	"board.(*MoveList).add",
	"board.addMoves",
	"board.(*kingSafety).pinRay",
	"board.soleBlockers",
	"board.(*Position).epCapturers",
	"board.(*Position).repetition",
	"eval/nnue.row",
	"eval/nnue.store",
	"eval/nnue.addSub",
	"eval/nnue.inputsOf",
	"eval/nnue.(*Stack).MakeNull",
	"eval/nnue.(*Stack).Unmake",
	"eval/nnue.(*Stack).Evaluate",
	"search.(*moveOrder).begin",
	"search.(*moveOrder).push",
	"search.(*moveOrder).next",
	"search.(*moveOrder).key",
	"search.(*moveOrder).searched",
	"search.(*moveOrder).has",
	"search.(*moveOrder).drop",
	"search.(*moveOrder).restoreLosing",
	"search.orderKey",
	"search.butterfly",
	"search.(*historyTable).reward",
	"search.(*quietScorer).score",
	"search.(*Searcher).quietScorerAt",
	"search.(*Searcher).skipRulesAt",
	"search.(*Searcher).frameAt",
	"search.quietCount",
	"search.isQuiet",
	"search.leastValuableAttacker",
	"search.captureBand.holds",
	"search.(*Cutoffs).count",
	"search.clampNetScore",
	"search.(*pvTable).update",
	"search.(*pvTable).clear",
	"search.(*table).probe",
	"search.(*table).find",
	"search.(*table).bucket",
	"search.(*table).live",
	"search.(*table).worth",
}

type inlineVerdict struct {
	inlinable bool
	reason    string
}

func TestHotFunctionsAreInlinable(t *testing.T) {
	verdicts := parseInlineReport(inlineReport(t, hotPackages(hotFunctions)))
	for _, f := range hotFunctions {
		v, reported := verdicts[f]
		switch {
		case !reported:
			t.Errorf("%s: not in the compiler's inlining report; if it was renamed, rename it in hotFunctions", f)
		case !v.inlinable:
			t.Errorf("%s: cannot inline: %s; keep it within the inline budget (AGENTS.md, Performance)", f, v.reason)
		}
	}
}

func hotPackages(functions []string) []string {
	dirs := make([]string, 0, len(functions))
	for _, f := range functions {
		pkg, _, _ := strings.Cut(f, ".")
		dirs = append(dirs, "./internal/"+pkg)
	}
	slices.Sort(dirs)
	return slices.Compact(dirs)
}

func inlineReport(t *testing.T, dirs []string) string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"build", "-pgo=off", "-gcflags=-m=2"}, dirs...)...)
	cmd.Dir = filepath.Join("..", "..")
	cmd.Env = append(os.Environ(), "GOARCH=amd64", "GOAMD64=v3", "GOEXPERIMENT=simd")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build -gcflags=-m=2: %v\n%s", err, out)
	}
	return string(out)
}

func parseInlineReport(report string) map[string]inlineVerdict {
	verdicts := map[string]inlineVerdict{}
	pkg := ""
	for line := range strings.Lines(report) {
		line = strings.TrimRight(line, "\r\n")
		if importPath, isHeader := strings.CutPrefix(line, "# "); isHeader {
			pkg = strings.TrimPrefix(importPath, module+"/internal/")
		} else if name, v, isVerdict := inlineDecision(line); isVerdict {
			verdicts[pkg+"."+name] = v
		}
	}
	return verdicts
}

func inlineDecision(line string) (string, inlineVerdict, bool) {
	if _, rest, found := strings.Cut(line, ": cannot inline "); found {
		name, reason, _ := strings.Cut(rest, ": ")
		return name, inlineVerdict{inlinable: false, reason: reason}, true
	}
	if _, rest, found := strings.Cut(line, ": can inline "); found {
		name, _, _ := strings.Cut(rest, " ")
		return name, inlineVerdict{inlinable: true}, true
	}
	return "", inlineVerdict{}, false
}

func TestInlineReportGivesEachFunctionsVerdict(t *testing.T) {
	report := "# " + module + "/internal/chess\n" +
		"internal\\chess/bitboard.go:36:6: can inline (*Bitboard).PopLSB with cost 21 as: method(*Bitboard)\r\n" +
		"internal\\chess/magic.go:33:9: inlining call to (*magic).index\r\n" +
		"# " + module + "/internal/board\n" +
		"internal/board/makemove.go:64:6: cannot inline (*Position).makeNormal: function too complex: cost 118 " +
		"exceeds budget 80\n" +
		"internal/board/position.go:64:6: can inline (*Position).Pieces with cost 9 as: method(*Position) func()\n" +
		"# " + module + "/internal/eval/nnue\n" +
		"internal/eval/nnue/kernels_simd.go:12:6: can inline row with cost 10 as: func(*[256]int16, int) Int16x16\n"
	want := map[string]inlineVerdict{
		"chess.(*Bitboard).PopLSB": {inlinable: true},
		"board.(*Position).makeNormal": {
			inlinable: false, reason: "function too complex: cost 118 exceeds budget 80",
		},
		"board.(*Position).Pieces": {inlinable: true},
		"eval/nnue.row":            {inlinable: true},
	}
	if got := parseInlineReport(report); !maps.Equal(got, want) {
		t.Errorf("parseInlineReport gives %v, want %v", got, want)
	}
}

func TestHotPackagesAreBuiltOnceEach(t *testing.T) {
	got := hotPackages([]string{"search.orderKey", "eval/nnue.row", "board.addMoves", "search.(*moveOrder).next"})
	if want := []string{"./internal/board", "./internal/eval/nnue", "./internal/search"}; !slices.Equal(got, want) {
		t.Errorf("hotPackages gives %v, want %v", got, want)
	}
}
