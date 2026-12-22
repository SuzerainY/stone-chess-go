package texel

import (
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	thinSquare        = 2000
	thinDrift         = 30
	rookOverMinorLow  = 100
	rookOverMinorHigh = 250
	minorLow          = 300
	minorHigh         = 450
	knightRimGap      = 50
	knightTopQuarter  = chess.NumSquares / 4
	rookSeventhCap    = 90
	numHalves         = 2
	middlegame        = 0
	endgame           = 1
)

type Occupancy struct {
	Squares  [chess.NumPieceTypes][chess.NumSquares]int
	Mobility eval.MobilityTally
	Danger   eval.DangerTally
	Weak     eval.PawnDefects
	Rooks    eval.RookFiles
}

type checkInput struct {
	fitted, start *eval.Weights
	seen          *Occupancy
}

type check struct {
	name   string
	passes func(in *checkInput) (bool, error)
	term   Term
}

var (
	checks = [...]check{
		{"chess truth", passesTruthPairs, NoTerm},
		{"king-safety truth", passesKingSafetyPairs, Danger},
		{"thin squares", keepsThinSquares, NoTerm},
		{"material", hasMaterialInRange, NoTerm},
		{"knight centre", prefersTheCentreForKnights, NoTerm},
		{"rook seventh", capsTheRookOnTheSeventh, NoTerm},
		{"thin counts", keepsThinCounts, NoTerm},
		{"mobility rises", risesWithMobility, NoTerm},
		{"mobility spans", boundsMobilitySpans, NoTerm},
		{"thin danger", keepsThinBuckets, Danger},
		{"danger rises", risesWithDanger, Danger},
		{"danger ceiling", capsTheGreatestDanger, Danger},
		{"pawn-structure truth", passesPawnStructurePairs, PawnStructure},
		{"pawn defects", ordersThePawnDefects, PawnStructure},
		{"rook files", ordersTheRookFiles, RookFiles},
	}
	shapeOnly     = [chess.NumPieceTypes]bool{chess.King: true}
	knightCentre  = [...]chess.Square{chess.D4, chess.E4, chess.D5, chess.E5}
	minors        = [...]chess.PieceType{chess.Knight, chess.Bishop}
	edgeOfTheRing = chess.Rank1.Bitboard() | chess.Rank8.Bitboard() | chess.FileA.Bitboard() | chess.FileH.Bitboard()
)

func Failures(fitted, start *eval.Weights, seen *Occupancy, s Scope) ([]string, error) {
	in := checkInput{fitted: fitted, start: start, seen: seen}
	var failed []string
	for i := range checks {
		c := &checks[i]
		if !s.checks(c) {
			continue
		}
		ok, err := c.passes(&in)
		if err != nil {
			return nil, err
		}
		if !ok {
			failed = append(failed, c.name)
		}
	}
	return failed, nil
}

func value(w *eval.Weights, h int, pt chess.PieceType, sq chess.Square) int {
	mg, eg := w.PieceSquare(pt, sq)
	return [numHalves]int{mg, eg}[h]
}

func tableMean(w *eval.Weights, h int, pt chess.PieceType, squares chess.Bitboard) float64 {
	sum := 0
	for b := squares; b != 0; {
		sum += value(w, h, pt, b.PopLSB())
	}
	return float64(sum) / float64(squares.Count())
}

func shape(w *eval.Weights, h int, pt chess.PieceType, sq chess.Square) float64 {
	shift := 0.0
	if shapeOnly[pt] {
		shift = tableMean(w, h, pt, eval.Occupiable(pt))
	}
	return float64(value(w, h, pt, sq)) - shift
}

func keepsThinSquares(in *checkInput) (bool, error) {
	for pt := range chess.NoPieceType {
		for b := eval.Occupiable(pt); b != 0; {
			sq := b.PopLSB()
			if in.seen.Squares[pt][sq] < thinSquare && !staysNear(in, pt, sq) {
				return false, nil
			}
		}
	}
	return true, nil
}

func staysNear(in *checkInput, pt chess.PieceType, sq chess.Square) bool {
	for h := range numHalves {
		if d := shape(in.fitted, h, pt, sq) - shape(in.start, h, pt, sq); max(d, -d) > thinDrift {
			return false
		}
	}
	return true
}

func material(w *eval.Weights, h int, pt chess.PieceType) float64 {
	return tableMean(w, h, pt, eval.Occupiable(pt))
}

func hasMaterialInRange(in *checkInput) (bool, error) {
	w := in.fitted
	rookMG, rookEG := material(w, middlegame, chess.Rook), material(w, endgame, chess.Rook)
	ok := 2*rookEG >= material(w, endgame, chess.Queen)
	for _, m := range minors {
		over, minorEG := rookMG-material(w, middlegame, m), material(w, endgame, m)
		ok = ok && within(over, rookOverMinorLow, rookOverMinorHigh) && within(minorEG, minorLow, minorHigh)
	}
	return ok, nil
}

func within(x float64, low, high int) bool {
	return x >= float64(low) && x <= float64(high)
}

func prefersTheCentreForKnights(in *checkInput) (bool, error) {
	ok := true
	for h := range numHalves {
		centre := 0.0
		for _, sq := range knightCentre {
			centre += float64(value(in.fitted, h, chess.Knight, sq)) / float64(len(knightCentre))
			ok = ok && squaresAbove(in.fitted, h, sq) < knightTopQuarter
		}
		ok = ok && tableMean(in.fitted, h, chess.Knight, edgeOfTheRing)+knightRimGap <= centre
	}
	return ok, nil
}

func squaresAbove(w *eval.Weights, h int, sq chess.Square) int {
	v, above := value(w, h, chess.Knight, sq), 0
	for other := range chess.NoSquare {
		if value(w, h, chess.Knight, other) > v {
			above++
		}
	}
	return above
}

func capsTheRookOnTheSeventh(in *checkInput) (bool, error) {
	for h := range numHalves {
		for f := range chess.File(chess.NumFiles) {
			seventh := value(in.fitted, h, chess.Rook, chess.NewSquare(f, chess.Rank7))
			if seventh-value(in.fitted, h, chess.Rook, chess.NewSquare(f, chess.Rank1)) > rookSeventhCap {
				return false, nil
			}
		}
	}
	return true, nil
}
