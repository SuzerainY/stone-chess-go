package gamereview

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	multiPVOption = "MultiPV"
	passLines     = "1"
	lossLines     = "2"
	mateLines     = "1"
	playedCap     = 2
)

type oracleLine struct {
	move  string
	score score
	depth int
}

type lossRecheck struct {
	lines   []oracleLine
	played  oracleLine
	winLoss tenths
	decided bool
	capped  bool
}

func lossTargets(r *review) []*move {
	var targets []*move
	for m := range r.stoneMoves() {
		s := r.swingOf(m)
		if !s.decided() && s.winLoss() >= recheckFromLoss {
			targets = append(targets, m)
		}
	}
	return targets
}

func mateTargets(r *review) []*move {
	var targets []*move
	for m := range r.stoneMoves() {
		if contradicts(m.eval, r.swingOf(m).before) {
			targets = append(targets, m)
		}
	}
	return targets
}

func recheckGame(ctx context.Context, e *uciclient.Engine, o *Oracle, r *review) error {
	r.lossRechecks, r.mateRechecks = map[int]lossRecheck{}, map[int]oracleLine{}
	for _, m := range lossTargets(r) {
		rc, err := recheckLoss(ctx, e, o, r, m)
		if err != nil {
			return fmt.Errorf("recheck ply %d: %w", m.number, err)
		}
		r.lossRechecks[m.number] = rc
	}
	for _, m := range mateTargets(r) {
		lines, err := freshSearch(ctx, e, mateLines, r.positionAt(m.number-1), m.fen, o.RecheckNodes)
		if err != nil {
			return fmt.Errorf("recheck mate ply %d: %w", m.number, err)
		}
		r.mateRechecks[m.number] = lines[0]
	}
	return nil
}

func recheckLoss(ctx context.Context, e *uciclient.Engine, o *Oracle, r *review, m *move) (lossRecheck, error) {
	pos := r.positionAt(m.number - 1)
	lines, err := freshSearch(ctx, e, lossLines, pos, m.fen, o.RecheckNodes)
	if err != nil {
		return lossRecheck{}, err
	}
	played, capped, err := playedLine(ctx, e, pos, m, lines, o.RecheckNodes*playedCap)
	if err != nil {
		return lossRecheck{}, err
	}
	s := swing{before: lines[0].score, after: played.score}
	return lossRecheck{lines: lines, played: played, winLoss: s.winLoss(), decided: s.decided(), capped: capped}, nil
}

func freshSearch(
	ctx context.Context, e *uciclient.Engine, multiPV string, pos uciclient.Position, fen string, nodes uint64,
) ([]oracleLine, error) {
	if err := startSearch(ctx, e, multiPV); err != nil {
		return nil, err
	}
	result, err := e.Search(ctx, pos, uciclient.Nodes(nodes))
	if err != nil {
		return nil, err
	}
	return readLines(fen, &result)
}

func playedLine(
	ctx context.Context, e *uciclient.Engine, pos uciclient.Position, m *move, lines []oracleLine, nodeCap uint64,
) (oracleLine, bool, error) {
	if i := slices.IndexFunc(lines, func(l oracleLine) bool { return l.move == m.uci }); i >= 0 {
		return lines[i], false, nil
	}
	depth := lines[0].depth
	result, err := e.Search(ctx, pos, uciclient.DepthAndNodes(uint(depth), nodeCap).SearchMoves(m.uci))
	if err != nil {
		return oracleLine{}, false, err
	}
	played, err := readLines(m.fen, &result)
	if err != nil {
		return oracleLine{}, false, err
	}
	if played[0].move != m.uci {
		return oracleLine{}, false, fmt.Errorf("%w: searchmoves %s answered %s", errOracleMove, m.uci, played[0].move)
	}
	return played[0], stoppedByCap(&result.Lines[0], depth, nodeCap), nil
}

func stoppedByCap(l *uciclient.Line, depth int, nodeCap uint64) bool {
	return l.Depth < depth || l.Nodes >= nodeCap
}

func readLines(fen string, result *uciclient.Result) ([]oracleLine, error) {
	if len(result.Lines) == 0 {
		return nil, errNoScore
	}
	p, err := board.ParseFEN(fen)
	if err != nil {
		return nil, fmt.Errorf("position: %w", err)
	}
	lines := make([]oracleLine, len(result.Lines))
	for i := range result.Lines {
		l := &result.Lines[i]
		lines[i] = oracleLine{move: firstMove(l.PV), score: engineScore(l.Score), depth: l.Depth}
	}
	lines[0].move = cmp.Or(lines[0].move, result.BestMove)
	for i, l := range lines {
		if _, ok := legalMove(&p, l.move); !ok && (i == 0 || l.move != "") {
			return nil, fmt.Errorf("%w: multipv %d move %q", errOracleMove, i+1, l.move)
		}
	}
	return lines, nil
}

func firstMove(pv []string) string {
	if len(pv) == 0 {
		return ""
	}
	return pv[0]
}
