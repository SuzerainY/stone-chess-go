package typeexamples

import (
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

type Role uint8

const (
	Member Role = iota
	Second
	NearMiss
	numRoles
)

type Branch uint8

const (
	BranchA Branch = iota
	BranchB
	numBranches
)

type branches uint8

type brancher func(part *positiontypes.Part, p *board.Position) Branch

type branchRule struct {
	tag   positiontypes.Tag
	of    brancher
	names [numBranches]string
}

type nearMissRule struct {
	tag   positiontypes.Tag
	fails string
}

const (
	seedStart         = "stone-position-types-"
	typeMarker        = "<type>"
	whiteName         = "white"
	sidelessInstances = 1
)

var (
	roleNames      = [numRoles]string{Member: "member", Second: "second", NearMiss: "near-miss"}
	seedMiddles    = [numRoles]string{Member: "-examples-", Second: "-second-", NearMiss: "-near-misses-"}
	homeSquares    = [chess.NumColors]chess.Square{chess.White: chess.E1, chess.Black: chess.E8}
	shieldBranches = [chess.NumFiles]Branch{chess.FileC: BranchB, chess.FileF: BranchB}
	pawnBranches   = [chess.NumColors][chess.NumRanks]Branch{
		chess.White: {BranchB, BranchA, BranchB, BranchB, BranchB, BranchB, BranchB, BranchB},
		chess.Black: {BranchB, BranchB, BranchB, BranchB, BranchB, BranchB, BranchA, BranchB},
	}
	branchRules = [...]branchRule{
		{positiontypes.KingInCenter, kingInCenterBranch, [numBranches]string{
			"the king has left its start square",
			"the king is on its start square and neither corner holds an own rook",
		}},
		{positiontypes.ThinShield, thinShieldBranch, [numBranches]string{
			"the king is on the a-, b-, g- or h-file",
			"the king is on the c- or f-file",
		}},
		{positiontypes.BackwardPawn, backwardPawnBranch, [numBranches]string{
			"the backward pawn is on its relative 2nd rank",
			"the backward pawn is on its relative 3rd rank or beyond",
		}},
	}
	nearMissRules = [...]nearMissRule{
		{positiontypes.LockedCenter, "Rams stand on at least two of the files c-f"},
		{positiontypes.OpenCenter, "No pawn of either side on the d- or e-file"},
		{positiontypes.IsolatedQueenPawn, "no c- or e-pawn of its own"},
		{positiontypes.BackwardPawn, "an enemy pawn attacks its stop square"},
		{positiontypes.SpaceEdge, "the other has none there"},
		{positiontypes.ThinShield, "at least two of the other side's knights, bishops, rooks and queens " +
			"each attack a square next to the king"},
		{positiontypes.KingInCenter, "it is not on its start square with an own rook still in a corner"},
		{positiontypes.Outpost, "with no enemy pawn on an adjacent file ahead of it"},
		{positiontypes.AdvancedPasser, "phase 9 or more"},
		{positiontypes.SafeChecks, "at least 3 legal moves that give check and land on a square the opponent " +
			"does not attack after the move"},
	}
	branchers = newBranchers()
)

func (r Role) String() string {
	return roleNames[r]
}

func SeedText(r Role, t positiontypes.Tag) string {
	return strings.Replace(SeedPattern(r), typeMarker, t.String(), 1)
}

func SeedPattern(r Role) string {
	return seedStart + positiontypes.Version + seedMiddles[r] + typeMarker
}

func newBranchers() [positiontypes.NumTags]brancher {
	var all [positiontypes.NumTags]brancher
	for t := range all {
		all[t] = noBranch
	}
	for _, r := range branchRules {
		all[r.tag] = r.of
	}
	return all
}

func noBranch(*positiontypes.Part, *board.Position) Branch {
	return BranchA
}

func sideOf(part *positiontypes.Part) chess.Color {
	return chess.Color(indicator(part.Side != whiteName))
}

func kingOf(part *positiontypes.Part, p *board.Position) chess.Square {
	return p.Pieces(chess.NewPiece(sideOf(part), chess.King)).LSB()
}

func kingInCenterBranch(part *positiontypes.Part, p *board.Position) Branch {
	return Branch(indicator(kingOf(part, p) == homeSquares[sideOf(part)]))
}

func thinShieldBranch(part *positiontypes.Part, p *board.Position) Branch {
	return shieldBranches[kingOf(part, p).File()]
}

func backwardPawnBranch(part *positiontypes.Part, _ *board.Position) Branch {
	return pawnBranches[sideOf(part)][part.Squares[0].Squares[0].Rank()]
}

func branchesOf(t positiontypes.Tag, pr *positiontypes.Proof, p *board.Position) branches {
	var b branches
	for i := range pr.Parts {
		if pr.Parts[i].Side != "" {
			b |= 1 << branchers[t](&pr.Parts[i], p)
		}
	}
	return b
}

func instancesOf(pr *positiontypes.Proof) int {
	n := 0
	for i := range pr.Parts {
		n += indicator(pr.Parts[i].Side != "")
	}
	return max(n, sidelessInstances)
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
