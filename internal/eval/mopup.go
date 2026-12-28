package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	mopUpEdge         = 20
	mopUpCloseness    = 8
	maxKingDistance   = 14
	mopUpCorner       = 40
	maxCornerDistance = 7
)

var bishopCorners = [2][2]chess.Square{{chess.A8, chess.H1}, {chess.A1, chess.H8}}

func mopUpAttacker(p *board.Position) (chess.Color, bool) {
	for c := range chess.Color(chess.NumColors) {
		if bareKing(p, c.Other()) && hasMatingMaterial(p, c) {
			return c, true
		}
	}
	return chess.White, false
}

func MopUpApplies(p *board.Position) bool {
	_, applies := mopUpAttacker(p)
	return applies
}

func bareKing(p *board.Position, c chess.Color) bool {
	own := p.Occupancy(c)
	return own&(own-1) == 0
}

func hasMatingMaterial(p *board.Position, c chess.Color) bool {
	heavy := p.Pieces(chess.NewPiece(c, chess.Rook)) | p.Pieces(chess.NewPiece(c, chess.Queen))
	bishops := p.Pieces(chess.NewPiece(c, chess.Bishop))
	knights := p.Pieces(chess.NewPiece(c, chess.Knight))
	return heavy != 0 || onBothColours(bishops) || bishops != 0 && knights != 0
}

func mopUp(p *board.Position, attacker chess.Color) int {
	loser := kingSquare(p, attacker.Other())
	closeness := maxKingDistance - manhattan(loser, kingSquare(p, attacker))
	v := mopUpEdge*squareCentreDistance(loser) + mopUpCloseness*closeness
	if bishop, ok := loneBishopWithKnight(p, attacker); ok {
		v += mopUpCorner * (maxCornerDistance - bishopCornerDistance(loser, bishop))
	}
	return v
}

func kingSquare(p *board.Position, c chess.Color) chess.Square {
	return p.Pieces(chess.NewPiece(c, chess.King)).LSB()
}

func loneBishopWithKnight(p *board.Position, c chess.Color) (chess.Square, bool) {
	bishops := p.Pieces(chess.NewPiece(c, chess.Bishop))
	knights := p.Pieces(chess.NewPiece(c, chess.Knight))
	heavy := p.Pieces(chess.NewPiece(c, chess.Rook)) | p.Pieces(chess.NewPiece(c, chess.Queen))
	return bishops.LSB(), heavy == 0 && bishops.Count() == 1 && knights.Count() == 1
}

func bishopCornerDistance(king, bishop chess.Square) int {
	corners := bishopCorners[indicator(chess.DarkSquares.Has(bishop))]
	return min(manhattan(king, corners[0]), manhattan(king, corners[1]))
}

func manhattan(a, b chess.Square) int {
	af, ar := fileRank(a)
	bf, br := fileRank(b)
	return max(af-bf, bf-af) + max(ar-br, br-ar)
}
