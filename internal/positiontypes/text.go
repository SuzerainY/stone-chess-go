package positiontypes

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	itemSeparator = "; "
	partSeparator = " | "
	moveSeparator = ", "
	fileNames     = "abcdefgh"
)

func writeText(w io.Writer, a *Answer, _ *List) error {
	var b strings.Builder
	b.WriteString(a.FEN + "\n")
	switch {
	case a.Err != nil:
		b.WriteString("  error: " + a.Err.Error() + "\n")
	case a.NotCovered:
		b.WriteString("  " + NotCovered + "\n")
	default:
		writeTypesText(&b, a)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func writeTypesText(b *strings.Builder, a *Answer) {
	proofs := proofsByTag(a.Proofs)
	for t := range NumTags {
		if !a.Types.Has(t) {
			continue
		}
		b.WriteString("  " + t.String())
		if proof, ok := proofs[t]; ok {
			b.WriteString(": " + proof.Text())
		}
		b.WriteString("\n")
	}
}

func proofsByTag(proofs []Proof) map[Tag]*Proof {
	byTag := make(map[Tag]*Proof, len(proofs))
	for i := range proofs {
		byTag[proofs[i].Tag] = &proofs[i]
	}
	return byTag
}

func (pr *Proof) Text() string {
	parts := make([]string, len(pr.Parts))
	for i := range pr.Parts {
		parts[i] = pr.Parts[i].text()
	}
	return strings.Join(parts, partSeparator)
}

func (p *Part) text() string {
	var items []string
	for _, n := range p.Numbers {
		items = append(items, n.Text())
	}
	for i := range p.Squares {
		items = append(items, p.Squares[i].Text())
	}
	items = append(items, p.Facts...)
	if len(p.Moves) > 0 {
		items = append(items, "checks "+moveNames(p))
	}
	text := strings.Join(items, itemSeparator)
	if p.Side != "" {
		text = p.Side + ": " + text
	}
	return text
}

func (s *Squares) Text() string {
	names := squareNames(s.Squares)
	if s.Piece == "" {
		return s.Role + " " + names
	}
	return s.Piece + " " + s.From.String() + " " + s.Role + " " + names
}

func squareNames(squares []chess.Square) string {
	var b chess.Bitboard
	for _, sq := range squares {
		b |= sq.Bitboard()
	}
	var names []string
	for file := range chess.File(chess.NumFiles) {
		if whole := file.Bitboard(); b&whole == whole {
			names = append(names, fileNames[file:file+1]+"-file")
			b &^= whole
		}
	}
	for b != 0 {
		names = append(names, b.PopLSB().String())
	}
	return strings.Join(names, " ")
}

func moveNames(p *Part) string {
	names := make([]string, len(p.Moves))
	for i := range p.Moves {
		names[i] = p.Moves[i].Text()
	}
	return strings.Join(names, moveSeparator)
}

func (m *Move) Text() string {
	text := m.Piece + " " + m.From.String() + "-" + m.To.String()
	if m.Promotion != "" {
		text += " promoting to " + m.Promotion
	}
	return text
}

func (n Number) Text() string {
	if n.Sides == nil {
		return fmt.Sprintf("%s %d (%s)", n.What, n.Value, n.bounds())
	}
	return fmt.Sprintf("%s: white %d, black %d; %s %d (%s)",
		n.What, n.Sides.White, n.Sides.Black, n.Sides.difference(), n.Value, n.bounds())
}

func (s *Sides) difference() string {
	if s.Of == "" {
		return "difference"
	}
	return s.Of + "'s less " + otherSide[s.Of] + "'s"
}

func (n Number) bounds() string {
	if n.Scale == "" {
		return n.limits()
	}
	return n.limits() + itemSeparator + n.Scale
}

func (n Number) limits() string {
	switch {
	case n.Min == n.Max:
		return "exactly " + strconv.Itoa(n.Min)
	case n.Min == NoMin:
		return "at most " + strconv.Itoa(n.Max)
	case n.Max == NoMax:
		return "at least " + strconv.Itoa(n.Min)
	default:
		return strconv.Itoa(n.Min) + " to " + strconv.Itoa(n.Max)
	}
}
