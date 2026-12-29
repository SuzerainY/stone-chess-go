package netdata

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	BulletSize     = 32
	occupancyAt    = 0
	piecesAt       = 8
	scoreAt        = 24
	outcomeAt      = 26
	kingAt         = 27
	theirKingAt    = 28
	endingAt       = 29
	paddingAt      = 30
	piecesPerByte  = 2
	nibbleBits     = 4
	nibbleMask     = 0xf
	colourBitShift = 3
	pieceTypeMask  = 0x7
	maxPieces      = (scoreAt - piecesAt) * piecesPerByte
	minPieces      = 3
	rankMirror     = 56
	writtenEndings = 5
)

type Outcome uint8

const (
	Loss Outcome = iota
	Draw
	Win
	numOutcomes
)

var (
	ErrBullet = errors.New("not a bullet board as netdata writes it")

	frameMirrors = [chess.NumColors]chess.Square{chess.White: 0, chess.Black: rankMirror}
	outcomes     = [selfplay.NoResult][chess.NumColors]Outcome{
		selfplay.WhiteWins: {chess.White: Win, chess.Black: Loss},
		selfplay.BlackWins: {chess.White: Loss, chess.Black: Win},
		selfplay.Drawn:     {Draw, Draw},
	}
	endingCodes = [selfplay.NumEndings]byte{
		selfplay.Checkmate:  0,
		selfplay.Stalemate:  1,
		selfplay.Repetition: 2,
		selfplay.FiftyMoves: 3,
		selfplay.Material:   4,
		selfplay.PlyCap:     writtenEndings,
	}
	endingsByCode = newEndingsByCode()
	backRanks     = chess.Rank1.Bitboard() | chess.Rank8.Bitboard()
)

func newEndingsByCode() [writtenEndings]selfplay.Ending {
	var endings [writtenEndings]selfplay.Ending
	for e := range selfplay.PlyCap {
		endings[endingCodes[e]] = e
	}
	return endings
}

type BulletBoard struct {
	Pieces  [chess.NoPiece]chess.Bitboard
	Score   int16
	Outcome Outcome
	Ending  selfplay.Ending
}

func BulletBoardOf(r *Record) BulletBoard {
	side := r.Position.Side()
	b := BulletBoard{
		Score:   int16(r.Label.Score),
		Outcome: outcomes[r.Result][side],
		Ending:  r.Ending,
	}
	for pc := range chess.NoPiece {
		for squares := r.Position.Pieces(pc); squares != 0; {
			b.Pieces[pc^chess.Piece(side)] |= (squares.PopLSB() ^ frameMirrors[side]).Bitboard()
		}
	}
	return b
}

func (b *BulletBoard) mailbox() (chess.Bitboard, [chess.NumSquares]chess.Piece) {
	var occ chess.Bitboard
	var board [chess.NumSquares]chess.Piece
	for pc, squares := range b.Pieces {
		occ |= squares
		for squares != 0 {
			board[squares.PopLSB()] = chess.Piece(pc)
		}
	}
	return occ, board
}

func (b *BulletBoard) Append(dst []byte) []byte {
	var out [BulletSize]byte
	occ, board := b.mailbox()
	binary.LittleEndian.PutUint64(out[occupancyAt:], uint64(occ))
	for i := 0; occ != 0; i++ {
		out[piecesAt+i/piecesPerByte] |= nibbleOf(board[occ.PopLSB()]) << (nibbleBits * (i % piecesPerByte))
	}
	binary.LittleEndian.PutUint16(out[scoreAt:], uint16(b.Score))
	out[outcomeAt] = byte(b.Outcome)
	out[kingAt] = byte(b.Pieces[chess.WhiteKing].LSB())
	out[theirKingAt] = byte(b.Pieces[chess.BlackKing].LSB() ^ rankMirror)
	out[endingAt] = endingCodes[b.Ending]
	return append(dst, out[:]...)
}

func nibbleOf(pc chess.Piece) byte {
	return byte(pc.Color())<<colourBitShift | byte(pc.Type())
}

func ParseBullet(data []byte) (BulletBoard, error) {
	if len(data) != BulletSize {
		return BulletBoard{}, fmt.Errorf("%w: %d bytes, want %d", ErrBullet, len(data), BulletSize)
	}
	b, err := parsePieces(data)
	if err == nil {
		err = b.checkPieces(data)
	}
	if err == nil {
		err = b.parseTail(data)
	}
	if err != nil {
		return BulletBoard{}, err
	}
	return b, nil
}

func parsePieces(data []byte) (BulletBoard, error) {
	var b BulletBoard
	occ := chess.Bitboard(binary.LittleEndian.Uint64(data[occupancyAt:]))
	if n := occ.Count(); n < minPieces || n > maxPieces {
		return BulletBoard{}, fmt.Errorf("%w: %d pieces", ErrBullet, n)
	}
	var nibbles [maxPieces]byte
	for i := range maxPieces {
		nibbles[i] = nibbleAt(data, i)
	}
	for i := 0; occ != 0; i++ {
		t := chess.PieceType(nibbles[i] & pieceTypeMask)
		if t >= chess.NoPieceType {
			return BulletBoard{}, fmt.Errorf("%w: piece %d is %#x", ErrBullet, i, nibbles[i])
		}
		b.Pieces[chess.NewPiece(chess.Color(nibbles[i]>>colourBitShift), t)] |= occ.PopLSB().Bitboard()
		nibbles[i] = 0
	}
	if nibbles != [maxPieces]byte{} {
		return BulletBoard{}, fmt.Errorf("%w: a piece beyond the occupied squares", ErrBullet)
	}
	return b, nil
}

func nibbleAt(data []byte, i int) byte {
	return data[piecesAt+i/piecesPerByte] >> (nibbleBits * (i % piecesPerByte)) & nibbleMask
}

func (b *BulletBoard) checkPieces(data []byte) error {
	ours, theirs := b.Pieces[chess.WhiteKing], b.Pieces[chess.BlackKing]
	pawns := b.Pieces[chess.WhitePawn] | b.Pieces[chess.BlackPawn]
	if ours.Count() != 1 || theirs.Count() != 1 || pawns&backRanks != 0 ||
		data[kingAt] != byte(ours.LSB()) || data[theirKingAt] != byte(theirs.LSB()^rankMirror) {
		return fmt.Errorf("%w: kings %#x and %#x at %d and %d, pawns %#x", ErrBullet, uint64(ours),
			uint64(theirs), data[kingAt], data[theirKingAt], uint64(pawns))
	}
	return nil
}

func (b *BulletBoard) parseTail(data []byte) error {
	outcome, code := data[outcomeAt], data[endingAt]
	if outcome >= byte(numOutcomes) || code >= writtenEndings || data[paddingAt] != 0 || data[paddingAt+1] != 0 {
		return fmt.Errorf("%w: outcome %d, ending %d, padding %d %d", ErrBullet, outcome, code,
			data[paddingAt], data[paddingAt+1])
	}
	b.Score = int16(binary.LittleEndian.Uint16(data[scoreAt:]))
	b.Outcome, b.Ending = Outcome(outcome), endingsByCode[code]
	return nil
}
