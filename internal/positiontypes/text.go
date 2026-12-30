package positiontypes

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	itemSeparator = "; "
	partSeparator = " | "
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
	for _, s := range p.Squares {
		items = append(items, s.Role+" "+squareNames(&s))
	}
	items = append(items, p.Facts...)
	if len(p.Moves) > 0 {
		items = append(items, "moves "+moveNames(p))
	}
	text := strings.Join(items, itemSeparator)
	if p.Side != "" {
		text = p.Side + ": " + text
	}
	return text
}

func squareNames(s *Squares) string {
	names := make([]string, len(s.Squares))
	for i, sq := range s.Squares {
		names[i] = sq.String()
	}
	return strings.Join(names, " ")
}

func moveNames(p *Part) string {
	names := make([]string, len(p.Moves))
	for i, m := range p.Moves {
		names[i] = m.String()
	}
	return strings.Join(names, " ")
}

func (n Number) Text() string {
	return fmt.Sprintf("%s %d (%s)", n.What, n.Value, n.limits())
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
