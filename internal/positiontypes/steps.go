package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/board"

const (
	NumSteps = 79

	minorPoints = 3
	movesStep   = 4
)

type Step struct {
	Tag      Tag
	Clause   string
	Now      string
	To       string
	SameType bool
	Reason   string
	relax    relaxation
}

var steps = [NumSteps]Step{
	{
		Tag: PhaseEndgame, Clause: "Phase 1-8.",
		Now: "8 | 9", To: "edge at 7 | 8", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  raiseBy(phaseInFull, -1),
	},
	{
		Tag: PhaseLateMiddlegame, Clause: "Phase 9-16.",
		Now: "8 | 9", To: "edge at 7 | 8", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  lowerBy(phaseInFull, 1),
	},
	{
		Tag: PhaseEndgame, Clause: "Phase 1-8.",
		Now: "8 | 9", To: "edge at 9 | 10", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  raiseBy(phaseInFull, 1),
	},
	{
		Tag: PhaseLateMiddlegame, Clause: "Phase 9-16.",
		Now: "8 | 9", To: "edge at 9 | 10", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  lowerBy(phaseInFull, -1),
	},
	{
		Tag: PhaseLateMiddlegame, Clause: "Phase 9-16.",
		Now: "16 | 17", To: "edge at 15 | 16", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  raiseBy(phaseInFull, -1),
	},
	{
		Tag: PhaseMiddlegame, Clause: "Phase 17-24.",
		Now: "16 | 17", To: "edge at 15 | 16", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  lowerBy(phaseInFull, 1),
	},
	{
		Tag: PhaseLateMiddlegame, Clause: "Phase 9-16.",
		Now: "16 | 17", To: "edge at 17 | 18", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  raiseBy(phaseInFull, 1),
	},
	{
		Tag: PhaseMiddlegame, Clause: "Phase 17-24.",
		Now: "16 | 17", To: "edge at 17 | 18", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  lowerBy(phaseInFull, -1),
	},
	{
		Tag: Men2To5, Clause: "At most 5 men, kings included.",
		Now: "5 | 6", To: "edge at 4 | 5", SameType: true,
		Reason: "Still inside the 5-man tablebases, but it leaves out every 5-man ending.",
		relax:  raiseBy(menMeasure, -1),
	},
	{
		Tag: Men6To7, Clause: "6 or 7 men",
		Now: "5 | 6", To: "edge at 4 | 5", SameType: true,
		Reason: "One fewer piece or pawn.",
		relax:  lowerBy(menMeasure, 1),
	},
	{
		Tag: Men2To5, Clause: "At most 5 men, kings included.",
		Now: "5 | 6", To: "edge at 6 | 7", SameType: true,
		Reason: "Takes in 6-man endings, which need larger tablebases.",
		relax:  raiseBy(menMeasure, 1),
	},
	{
		Tag: Men6To7, Clause: "6 or 7 men",
		Now: "5 | 6", To: "edge at 6 | 7", SameType: true,
		Reason: "One more piece or pawn.",
		relax:  lowerBy(menMeasure, -1),
	},
	{
		Tag: Men6To7, Clause: "6 or 7 men",
		Now: "7 | 8", To: "edge at 6 | 7", SameType: true,
		Reason: "One fewer piece or pawn.",
		relax:  raiseBy(menMeasure, -1),
	},
	{
		Tag: Men8Plus, Clause: "8 or more men",
		Now: "7 | 8", To: "edge at 6 | 7", SameType: true,
		Reason: "One fewer piece or pawn.",
		relax:  lowerBy(menMeasure, 1),
	},
	{
		Tag: Men6To7, Clause: "6 or 7 men",
		Now: "7 | 8", To: "edge at 8 | 9", SameType: true,
		Reason: "One more piece or pawn.",
		relax:  raiseBy(menMeasure, 1),
	},
	{
		Tag: Men8Plus, Clause: "8 or more men",
		Now: "7 | 8", To: "edge at 8 | 9", SameType: true,
		Reason: "One more piece or pawn.",
		relax:  lowerBy(menMeasure, -1),
	},
	{
		Tag: MaterialLevel, Clause: "The material difference is under 2.",
		Now: "at most 1", To: "exactly equal (at most 0)", SameType: false,
		Reason: "Exactly equal material is narrower than level, which allows a difference of a pawn's worth.",
		relax:  raiseBy(pointsInFull, -1),
	},
	{
		Tag: EdgeFewPawns, Clause: "The difference is 2 or more",
		Now: "2", To: "3", SameType: true,
		Reason: "A pawn's worth more.",
		relax:  lowerBy(pointsMeasure, -1),
	},
	{
		Tag: EdgeFewPawns, Clause: "the stronger side has at most one pawn",
		Now: "1", To: "2", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsOfTheSideAhead, 1),
	},
	{
		Tag: EdgeFewPawns, Clause: "the stronger side has at most one pawn",
		Now: "1", To: "0", SameType: true,
		Reason: "The \"no pawns to win with\" case only.",
		relax:  raiseBy(pawnsOfTheSideAhead, -1),
	},
	{
		Tag: ExtraPieceEnding, Clause: "Phase 8 or less",
		Now: "8", To: "9", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  raiseBy(phaseMeasure, 1),
	},
	{
		Tag: ExtraPieceEnding, Clause: "Phase 8 or less",
		Now: "8", To: "7", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  raiseBy(phaseMeasure, -1),
	},
	{
		Tag: ExtraPieceEnding, Clause: "outweigh the other's by 3 or more",
		Now: "3", To: "4", SameType: true,
		Reason: "A pawn's worth more.",
		relax:  lowerBy(piecePoints, -1),
	},
	{
		Tag: QueenVsTwoRooks, Clause: "pawns -1..+1, low end",
		Now: "-1", To: "-2", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, 1),
	},
	{
		Tag: QueenVsTwoRooks, Clause: "pawns -1..+1, low end",
		Now: "-1", To: "0", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, -1),
	},
	{
		Tag: QueenVsTwoRooks, Clause: "pawns -1..+1, high end",
		Now: "+1", To: "+2", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsMeasure, 1),
	},
	{
		Tag: QueenVsTwoRooks, Clause: "pawns -1..+1, high end",
		Now: "+1", To: "0", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsMeasure, -1),
	},
	{
		Tag: RookVsBishopAndKnight, Clause: "pawns -1..+1, low end",
		Now: "-1", To: "-2", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, 1),
	},
	{
		Tag: RookVsBishopAndKnight, Clause: "pawns -1..+1, low end",
		Now: "-1", To: "0", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, -1),
	},
	{
		Tag: RookVsBishopAndKnight, Clause: "pawns -1..+1, high end",
		Now: "+1", To: "+2", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsMeasure, 1),
	},
	{
		Tag: RookVsBishopAndKnight, Clause: "pawns -1..+1, high end",
		Now: "+1", To: "0", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsMeasure, -1),
	},
	{
		Tag: Exchange, Clause: "pawns -2..0, low end",
		Now: "-2", To: "-3", SameType: true,
		Reason: "The side with the minor piece is then a pawn's worth ahead.",
		relax:  lowerBy(pawnsMeasure, 1),
	},
	{
		Tag: Exchange, Clause: "pawns -2..0, low end",
		Now: "-2", To: "-1", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, -1),
	},
	{
		Tag: Exchange, Clause: "pawns -2..0, high end",
		Now: "0", To: "-1", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsMeasure, -1),
	},
	{
		Tag: QueenVsThreeMinors, Clause: "pawns -1..+1, low end",
		Now: "-1", To: "-2", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, 1),
	},
	{
		Tag: QueenVsThreeMinors, Clause: "pawns -1..+1, low end",
		Now: "-1", To: "0", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, -1),
	},
	{
		Tag: QueenVsThreeMinors, Clause: "pawns -1..+1, high end",
		Now: "+1", To: "+2", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsMeasure, 1),
	},
	{
		Tag: QueenVsThreeMinors, Clause: "pawns -1..+1, high end",
		Now: "+1", To: "0", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsMeasure, -1),
	},
	{
		Tag: PieceForPawns, Clause: "pawns -2 or -3, low end",
		Now: "-3", To: "-4", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, 1),
	},
	{
		Tag: PieceForPawns, Clause: "pawns -2 or -3, low end",
		Now: "-3", To: "-2 (-2 only)", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, -1),
	},
	{
		Tag: PieceForPawns, Clause: "pawns -2 or -3, high end",
		Now: "-2", To: "-3 (-3 only)", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(pawnsMeasure, -1),
	},
	{
		Tag: LockedCenter, Clause: "Rams stand on at least two of the files c-f",
		Now: "2", To: "3", SameType: true,
		Reason: "One file.",
		relax:  lowerBy(filesWithABlockedPair, -1),
	},
	{
		Tag: LockedCenter, Clause: "at least one of them on d or e",
		Now: "1", To: "2", SameType: true,
		Reason: "Both center files rammed.",
		relax:  lowerBy(centralFilesWithABlockedPair, -1),
	},
	{
		Tag: LockedCenter, Clause: "at most one file has no pawns",
		Now: "1", To: "2", SameType: true,
		Reason: "One file.",
		relax:  raiseBy(emptyFiles, 1),
	},
	{
		Tag: LockedCenter, Clause: "at most one file has no pawns",
		Now: "1", To: "0", SameType: true,
		Reason: "One file.",
		relax:  raiseBy(emptyFiles, -1),
	},
	{
		Tag: OpenCenter, Clause: "phase 9 or more",
		Now: "9", To: "8", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  lowerBy(phaseMeasure, 1),
	},
	{
		Tag: OpenCenter, Clause: "phase 9 or more",
		Now: "9", To: "10", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  lowerBy(phaseMeasure, -1),
	},
	{
		Tag: IsolatedQueenPawn, Clause: "phase 9 or more",
		Now: "9", To: "8", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  lowerBy(phaseMeasure, 1),
	},
	{
		Tag: IsolatedQueenPawn, Clause: "phase 9 or more",
		Now: "9", To: "10", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  lowerBy(phaseMeasure, -1),
	},
	{
		Tag: BackwardPawn, Clause: "an enemy pawn attacks its stop square",
		Now: "1", To: "2", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(stopAttackers, -1),
	},
	{
		Tag: BackwardPawn, Clause: "no enemy pawn stands on its file",
		Now: "0", To: "1", SameType: true,
		Reason: "Still backward by the textbook. The clause asks for no enemy pawn on the file, " +
			"so that the pawn can be attacked along it.",
		relax: raiseBy(enemyPawnsOnTheFile, 1),
	},
	{
		Tag: DoubledIsolated, Clause: "two or more pawns on one file",
		Now: "2", To: "3", SameType: true,
		Reason: "Tripled, the worse case of the same weakness.",
		relax:  lowerBy(pawnsOnTheFile, -1),
	},
	{
		Tag: SpaceEdge, Clause: "Phase 9 or more",
		Now: "9", To: "8", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  lowerBy(phaseMeasure, 1),
	},
	{
		Tag: SpaceEdge, Clause: "Phase 9 or more",
		Now: "9", To: "10", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  lowerBy(phaseMeasure, -1),
	},
	{
		Tag: SpaceEdge, Clause: "at least two pawns on files c-f",
		Now: "2", To: "3", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(advancedCenterPawns, -1),
	},
	{
		Tag: SymmetricPawnFiles, Clause: "each side has at least 4 pawns",
		Now: "4", To: "3", SameType: true,
		Reason: "Nearer the drawn endings.",
		relax:  lowerBy(pawnsMeasure, 1),
	},
	{
		Tag: SymmetricPawnFiles, Clause: "each side has at least 4 pawns",
		Now: "4", To: "5", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(pawnsMeasure, -1),
	},
	{
		Tag: OppositeMajorities, Clause: "exactly one pawn more, both wings together",
		Now: "1", To: "1 or 2", SameType: true,
		Reason: "One pawn. Below 1 there is no majority. " +
			"Both wings move together because the rule states one number.",
		relax: relaxation{clauses: 1<<queensidePawns | 1<<kingsidePawns, raise: 1},
	},
	{
		Tag: AdvancedPasser, Clause: "on its relative 6th or 7th rank",
		Now: "6th", To: "5th", SameType: true,
		Reason: "One rank.",
		relax:  lowerBy(ownRank, 1),
	},
	{
		Tag: AdvancedPasser, Clause: "phase 9 or more",
		Now: "9", To: "8", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  lowerBy(phaseMeasure, 1),
	},
	{
		Tag: AdvancedPasser, Clause: "phase 9 or more",
		Now: "9", To: "10", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  lowerBy(phaseMeasure, -1),
	},
	{
		Tag: KingsUncastled, Clause: "Phase 17 or more",
		Now: "17", To: "16", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  lowerBy(phaseMeasure, 1),
	},
	{
		Tag: KingsUncastled, Clause: "Phase 17 or more",
		Now: "17", To: "18", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  lowerBy(phaseMeasure, -1),
	},
	{
		Tag: ThinShield, Clause: "at most one own pawn stands on its relative 2nd or 3rd rank",
		Now: "1", To: "2", SameType: false,
		Reason: "Takes in kings that have lost one shield pawn, or pushed it past the 3rd rank. " +
			"That is common, and often safe.",
		relax: raiseBy(shieldPawns, 1),
	},
	{
		Tag: ThinShield, Clause: "at most one own pawn stands on its relative 2nd or 3rd rank",
		Now: "1", To: "0", SameType: true,
		Reason: "One pawn.",
		relax:  raiseBy(shieldPawns, -1),
	},
	{
		Tag: ThinShield,
		Clause: "at least two of the other side's knights, bishops, rooks and queens each attack a square " +
			"next to the king",
		Now: "2", To: "3", SameType: true,
		Reason: "A rarer, stronger attack.",
		relax:  lowerBy(zoneAttackers, -1),
	},
	{
		Tag: KingInCenter, Clause: "worth more than 31, at 3, 3, 5 and 9",
		Now: "more than 31", To: "more than 28", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  lowerBy(pieceValue, minorPoints),
	},
	{
		Tag: KingInCenter, Clause: "worth more than 31, at 3, 3, 5 and 9",
		Now: "more than 31", To: "more than 34", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  lowerBy(pieceValue, -minorPoints),
	},
	{
		Tag: KingInCenter, Clause: "The other side has a queen",
		Now: "1", To: "0", SameType: false,
		Reason: "Without an enemy queen, a central king is often safe or even well placed.",
		relax:  lowerBy(opponentQueens, 1),
	},
	{
		Tag: Outpost, Clause: "its relative rank 4-6, low edge",
		Now: "4th", To: "5th", SameType: true,
		Reason: "One rank.",
		relax:  lowerBy(ownRank, -1),
	},
	{
		Tag: Outpost, Clause: "its relative rank 4-6, high edge",
		Now: "6th", To: "7th", SameType: true,
		Reason: "One rank.",
		relax:  raiseBy(ownRank, 1),
	},
	{
		Tag: Outpost, Clause: "its relative rank 4-6, high edge",
		Now: "6th", To: "5th", SameType: true,
		Reason: "One rank.",
		relax:  raiseBy(ownRank, -1),
	},
	{
		Tag: Outpost, Clause: "defended by an own pawn",
		Now: "1", To: "2", SameType: true,
		Reason: "One pawn.",
		relax:  lowerBy(defendingPawns, -1),
	},
	{
		Tag: RookAndMinorEnding, Clause: "Phase 8 or less",
		Now: "8", To: "9", SameType: true,
		Reason: "One more knight or bishop.",
		relax:  raiseBy(phaseMeasure, 1),
	},
	{
		Tag: RookAndMinorEnding, Clause: "Phase 8 or less",
		Now: "8", To: "7", SameType: true,
		Reason: "One fewer knight or bishop.",
		relax:  raiseBy(phaseMeasure, -1),
	},
	{
		Tag: FewMoves, Clause: "12 legal moves or fewer",
		Now: "12", To: "16", SameType: true,
		Reason: "Four moves.",
		relax:  raiseBy(legalMoves, movesStep),
	},
	{
		Tag: FewMoves, Clause: "12 legal moves or fewer",
		Now: "12", To: "8", SameType: true,
		Reason: "Four moves.",
		relax:  raiseBy(legalMoves, -movesStep),
	},
	{
		Tag:    SafeChecks,
		Clause: "at least 3 legal moves that give check and land on a square the opponent does not attack",
		Now:    "3", To: "2", SameType: true,
		Reason: "One check. At 1 it would be another type.",
		relax:  lowerBy(safeChecksMeasure, 1),
	},
	{
		Tag:    SafeChecks,
		Clause: "at least 3 legal moves that give check and land on a square the opponent does not attack",
		Now:    "3", To: "4", SameType: true,
		Reason: "One check.",
		relax:  lowerBy(safeChecksMeasure, -1),
	},
}

func lowerBy(m measure, n int) relaxation {
	return relaxation{clauses: 1 << m, lower: n}
}

func raiseBy(m measure, n int) relaxation {
	return relaxation{clauses: 1 << m, raise: n}
}

func Steps() [NumSteps]Step {
	return steps
}

func (s *Step) Looser() bool {
	return s.relax.lower+s.relax.raise > 0
}

func (tg *Tagger) Stepped(p *board.Position, held *[NumSteps]bool) Set {
	s := tg.Of(p)
	for i := range steps {
		tg.e.relaxed = steps[i].relax
		held[i] = definitions[steps[i].Tag].holds(&tg.f, &tg.e)
	}
	tg.e.relaxed = relaxation{}
	return s
}
