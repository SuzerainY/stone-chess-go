package drawnendings

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type Section uint8

const (
	UpToFiveMen Section = iota
	SixOrSevenMen
	NumSections
)

const (
	MaxMen          = 7
	mainSectionMen  = 5
	numMaterialKind = 5
	bishopIndex     = 2
	knightIndex     = 3
	pawnIndex       = 4
	kingLetter      = 'K'
	sidesSeparator  = 'v'
)

var (
	sectionTexts   = [NumSections]string{"up-to-5-men", "6-or-7-men"}
	sectionsByMen  = sectionsOfMen()
	materialKinds  = [numMaterialKind]chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight, chess.Pawn}
	materialValues = [numMaterialKind]int{9, 5, 3, 3, 1}
	materialLetter = [numMaterialKind]byte{'Q', 'R', 'B', 'N', 'P'}
)

func (s Section) String() string {
	return sectionTexts[s]
}

func sectionsOfMen() [MaxMen + 1]Section {
	var sections [MaxMen + 1]Section
	for men := range sections {
		sections[men] = [2]Section{UpToFiveMen, SixOrSevenMen}[indicator(men > mainSectionMen)]
	}
	return sections
}

type material [numMaterialKind]uint8

type Signature struct {
	strong, weak material
}

func SignatureOf(p *board.Position) Signature {
	white, black := materialOf(p, chess.White), materialOf(p, chess.Black)
	if white.stronger(&black) {
		return Signature{strong: white, weak: black}
	}
	return Signature{strong: black, weak: white}
}

func strongerSign(p *board.Position) int {
	white, black := materialOf(p, chess.White), materialOf(p, chess.Black)
	strongerToMove := white.stronger(&black) == (p.Side() == chess.White)
	return [2]int{-1, 1}[indicator(strongerToMove)] * indicator(white != black)
}

func materialOf(p *board.Position, c chess.Color) material {
	var m material
	for i, t := range materialKinds {
		m[i] = uint8(p.Pieces(chess.NewPiece(c, t)).Count())
	}
	return m
}

func (m *material) value() int {
	v := 0
	for i, n := range m {
		v += int(n) * materialValues[i]
	}
	return v
}

func (m *material) stronger(o *material) bool {
	if m.value() != o.value() {
		return m.value() > o.value()
	}
	for i := range m {
		if m[i] != o[i] {
			return m[i] > o[i]
		}
	}
	return true
}

func (m *material) men() int {
	men := 1
	for _, n := range m {
		men += int(n)
	}
	return men
}

func (m *material) append(b []byte) []byte {
	b = append(b, kingLetter)
	for i, n := range m {
		for range n {
			b = append(b, materialLetter[i])
		}
	}
	return b
}

func (s Signature) String() string {
	return string(s.weak.append(append(s.strong.append(nil), sidesSeparator)))
}

func (s Signature) Men() int {
	return s.strong.men() + s.weak.men()
}

func (s Signature) Section() Section {
	return sectionsByMen[min(s.Men(), MaxMen)]
}

func (s Signature) EqualMaterial() bool {
	return s.strong == s.weak
}

func (s Signature) EqualPawnless() bool {
	return s.EqualMaterial() && s.strong[pawnIndex] == 0
}

func (s Signature) LoneMinor() bool {
	return s.strong == material{bishopIndex: 1} || s.strong == material{knightIndex: 1}
}

func (s Signature) Trivial() bool {
	return s.EqualPawnless() || s.LoneMinor()
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
