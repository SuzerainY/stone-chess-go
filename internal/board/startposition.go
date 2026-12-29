package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const allCastling = WhiteKingside | WhiteQueenside | BlackKingside | BlackQueenside

type homeRanks struct {
	back, pawns chess.Rank
}

var (
	backRankTypes = [chess.NumFiles]chess.PieceType{
		chess.Rook, chess.Knight, chess.Bishop, chess.Queen, chess.King, chess.Bishop, chess.Knight, chess.Rook,
	}
	homeRanksByColor = [chess.NumColors]homeRanks{{chess.Rank1, chess.Rank2}, {chess.Rank8, chess.Rank7}}
)

func StartPosition() Position {
	p := emptyPosition()
	for c := range chess.Color(chess.NumColors) {
		home := homeRanksByColor[c]
		for f := range chess.File(chess.NumFiles) {
			p.put(chess.NewPiece(c, backRankTypes[f]), chess.NewSquare(f, home.back))
			p.put(chess.NewPiece(c, chess.Pawn), chess.NewSquare(f, home.pawns))
		}
	}
	p.castling = allCastling
	p.hash = p.computeHash()
	return p
}
