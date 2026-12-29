package search

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const noMove chess.Move = 0

const (
	quietKey          = 0
	queenPromotionKey = 2 * quietScoreLimit
	captureKey        = 2 * queenPromotionKey
	underpromotionKey = -2 * captureKey
	losingCaptureDrop = captureKey + queenPromotionKey
	pvKey             = 4 * captureKey
	tableKey          = pvKey + 1
	victimWeight      = 8
	keyBias           = pvKey
	keyShift          = 32
	indexShift        = 16
	losingEntryDrop   = uint64(losingCaptureDrop) << keyShift
)

var (
	captureKeys = newCaptureKeys()
	kindKeys    = newKindKeys()
)

func mvvLva(victim, attacker chess.PieceType) int {
	return captureKey + victimWeight*int(victim) - int(attacker)
}

func newCaptureKeys() [chess.NoPieceType + 1][chess.NoPieceType + 1]int {
	var keys [chess.NoPieceType + 1][chess.NoPieceType + 1]int
	for victim := range chess.NoPieceType {
		for attacker := range chess.NoPieceType {
			keys[victim][attacker] = mvvLva(victim, attacker)
		}
	}
	return keys
}

func newKindKeys() [chess.NumMoveKinds][chess.NoPieceType + 1]int {
	var keys [chess.NumMoveKinds][chess.NoPieceType + 1]int
	for promoted := chess.Knight; promoted < chess.Queen; promoted++ {
		keys[chess.Promotion][promoted] = underpromotionKey
	}
	keys[chess.Promotion][chess.Queen] = queenPromotionKey
	for promoted := range chess.NoPieceType + 1 {
		keys[chess.EnPassant][promoted] = mvvLva(chess.Pawn, chess.Pawn)
		keys[chess.Castling][promoted] = -mvvLva(chess.Rook, chess.King)
	}
	return keys
}

func orderKey(p *board.Position, m chess.Move) int {
	victim := p.PieceOn(m.To()).Type()
	attacker := p.PieceOn(m.From()).Type()
	return captureKeys[victim][attacker] + kindKeys[m.Kind()][m.Promotion()]
}

type moveOrder struct {
	entries  [board.MaxMoves]uint64
	count    int
	aside    int
	stage    stage
	hints    hints
	deferred captureBand
}

func (o *moveOrder) fill(p *board.Position, moves []chess.Move, pv, tableMove chess.Move, quiet *quietScorer) {
	o.count, o.stage, o.deferred = len(moves), doneStage, captureBand{}
	entries := o.entries[:len(moves)]
	for i, m := range moves {
		key := orderKey(p, m)
		if key == quietKey {
			key = quiet.score(m)
		}
		if m == pv {
			key = pvKey
		}
		if m == tableMove {
			key = tableKey
		}
		entries[i] = uint64(key+keyBias)<<keyShift | uint64(board.MaxMoves-1-i)<<indexShift | uint64(m)
	}
}

func (o *moveOrder) has(i int) bool {
	return i < o.count
}

func (o *moveOrder) drop(from int, skipped func(i int) bool) uint64 {
	kept := from
	for i := from; i < o.count; i++ {
		if !skipped(i) {
			o.entries[kept] = o.entries[i]
			kept++
		}
	}
	dropped := o.count - kept
	o.count = kept
	return uint64(dropped)
}

func (o *moveOrder) key(i int) int {
	return int(o.entries[i]>>keyShift) - keyBias
}

func (o *moveOrder) searched(i int) chess.Move {
	return chess.Move(o.entries[i])
}

func (o *moveOrder) next(i int) chess.Move {
	entries := o.entries[i:o.count]
	best := 0
	for j, e := range entries {
		if e > entries[best] {
			best = j
		}
	}
	entries[0], entries[best] = entries[best], entries[0]
	return chess.Move(entries[0])
}
