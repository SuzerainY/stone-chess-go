package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/board"

type extra uint8

const (
	anyPosition extra = iota
	oneUnsafeCheck
	numExtras
)

type relaxation struct {
	clauses uint64
	lower   int
	raise   int
	facts   uint32
	extra   extra
}

var (
	relaxations = [NumTags]relaxation{
		LockedCenter:      {clauses: 1 << filesWithABlockedPair, lower: 1},
		OpenCenter:        {clauses: 1 << centralPawns, raise: 1},
		IsolatedQueenPawn: {clauses: 1 << pawnsOnCAndE, raise: 1},
		BackwardPawn:      {clauses: 1 << stopAttackers, lower: 1},
		SpaceEdge:         {clauses: 1 << opponentAdvancedCenterPawns, raise: 1},
		ThinShield:        {clauses: 1 << zoneAttackers, lower: 1},
		KingInCenter:      {facts: 1<<onE1WithoutCornerRook | 1<<onE8WithoutCornerRook},
		Outpost:           {clauses: 1 << enemyPawnsAhead, raise: 1},
		AdvancedPasser:    {clauses: 1 << phaseMeasure, lower: 1},
		SafeChecks:        {clauses: 1 << safeChecksMeasure, lower: 1, extra: oneUnsafeCheck},
	}
	extras = [numExtras]func(*features) bool{
		anyPosition:    func(*features) bool { return true },
		oneUnsafeCheck: func(f *features) bool { return f.moves.checks == safeChecksWanted },
	}
)

func (tg *Tagger) NearMiss(p *board.Position, t Tag) (Proof, bool) {
	tg.f.read(p)
	holds, r := definitions[t].holds, relaxations[t]
	if holds(&tg.f, &tg.e) || !extras[r.extra](&tg.f) {
		return Proof{}, false
	}
	tg.e.on, tg.e.position, tg.e.relaxed = true, p, r
	defer tg.recordNothing()
	tg.e.reset()
	if !holds(&tg.f, &tg.e) {
		return Proof{}, false
	}
	return tg.e.proof(t), true
}

func (tg *Tagger) recordNothing() {
	tg.e.on, tg.e.position, tg.e.relaxed = false, nil, relaxation{}
}
