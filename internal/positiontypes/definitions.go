package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/board"

type definition struct {
	name   string
	family family
	holds  func(*features, *evidence) bool
}

var definitions = [NumTags]definition{
	PhasePawnEnding:       {"phase-pawn-ending", phaseFamily, phasePawnEnding},
	PhaseEndgame:          {"phase-endgame", phaseFamily, phaseEndgame},
	PhaseLateMiddlegame:   {"phase-late-middlegame", phaseFamily, phaseLateMiddlegame},
	PhaseMiddlegame:       {"phase-middlegame", phaseFamily, phaseMiddlegame},
	Men2To5:               {"men-2-5", menFamily, men2To5},
	Men6To7:               {"men-6-7", menFamily, men6To7},
	Men8Plus:              {"men-8-plus", menFamily, men8Plus},
	MaterialLevel:         {"material-level", materialFamily, materialLevel},
	MaterialEdge2:         {"material-edge-2", materialFamily, materialEdge2},
	MaterialEdge3Plus:     {"material-edge-3plus", materialFamily, materialEdge3Plus},
	QueensOff:             {"queens-off", queensFamily, queensOff},
	EdgeFewPawns:          {"edge-few-pawns", ownFamily, edgeFewPawns},
	ExtraPieceEnding:      {"extra-piece-ending", ownFamily, extraPieceEnding},
	BishopPairEdge:        {"bishop-pair-edge", ownFamily, bishopPairEdge},
	OppositeBishops:       {"opposite-bishops", ownFamily, oppositeBishops},
	QueenVsTwoRooks:       {"imb-queen-v-two-rooks", imbalanceFamily, imbalanceRule(&queenVsTwoRooks)},
	RookVsBishopAndKnight: {"imb-rook-v-bishop-and-knight", imbalanceFamily, imbalanceRule(&rookVsBishopAndKnight)},
	Exchange:              {"imb-exchange", imbalanceFamily, imbalanceRule(&exchange)},
	QueenVsThreeMinors:    {"imb-queen-v-three-minors", imbalanceFamily, imbalanceRule(&queenVsThreeMinors)},
	PieceForPawns:         {"imb-piece-for-pawns", imbalanceFamily, imbalanceRule(&pieceForPawns)},
	LockedCenter:          {"locked-center", ownFamily, lockedCenter},
	OpenCenter:            {"open-center", ownFamily, openCenter},
	IsolatedQueenPawn:     {"isolated-queen-pawn", ownFamily, isolatedQueenPawn},
	BackwardPawn:          {"backward-pawn", ownFamily, backwardPawn},
	DoubledIsolated:       {"doubled-isolated", ownFamily, doubledIsolated},
	SpaceEdge:             {"space-edge", ownFamily, spaceEdge},
	SymmetricPawnFiles:    {"symmetric-pawn-files", ownFamily, symmetricPawnFiles},
	OppositeMajorities:    {"opposite-majorities", ownFamily, oppositeMajorities},
	AdvancedPasser:        {"advanced-passer", ownFamily, advancedPasser},
	PawnOnSeventh:         {"pawn-on-seventh", ownFamily, pawnOnSeventh},
	KingsUncastled:        {"kings-uncastled", ownFamily, kingsUncastled},
	KingsOppositeWings:    {"kings-opposite-wings", ownFamily, kingsOppositeWings},
	ThinShield:            {"thin-shield", ownFamily, thinShield},
	KingInCenter:          {"king-in-center", ownFamily, kingInCenter},
	Outpost:               {"outpost", ownFamily, outpost},
	RookEnding:            {"rook-ending", endingFamily, rookEnding},
	MinorEnding:           {"minor-ending", endingFamily, minorEnding},
	QueenEnding:           {"queen-ending", endingFamily, queenEnding},
	RookAndMinorEnding:    {"rook-and-minor-ending", endingFamily, rookAndMinorEnding},
	FewMoves:              {"few-moves", ownFamily, fewMoves},
	SafeChecks:            {"safe-checks", ownFamily, safeChecks},
}

type Tagger struct {
	f features
	e evidence
}

func (tg *Tagger) Of(p *board.Position) Set {
	tg.f.read(p)
	var s Set
	for t := range definitions {
		s |= Set(indicator(definitions[t].holds(&tg.f, &tg.e))) << t
	}
	return s
}
