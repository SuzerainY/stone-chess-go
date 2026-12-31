package positiontypes

import (
	"encoding/json"
	"io"
)

type jsonAnswer struct {
	FEN         string     `json:"fen"`
	List        string     `json:"list"`
	Fingerprint string     `json:"fingerprint"`
	Types       []jsonType `json:"types,omitempty"`
	NotCovered  string     `json:"not_covered,omitempty"`
	Error       string     `json:"error,omitempty"`
}

type jsonType struct {
	Name    string     `json:"name"`
	Context bool       `json:"context"`
	Proof   []jsonPart `json:"proof,omitempty"`
}

type jsonPart struct {
	Side    string        `json:"side,omitempty"`
	Numbers []jsonNumber  `json:"numbers,omitempty"`
	Squares []jsonSquares `json:"squares,omitempty"`
	Facts   []string      `json:"facts,omitempty"`
	Moves   []jsonMove    `json:"moves,omitempty"`
}

type jsonNumber struct {
	What  string `json:"what"`
	White *int   `json:"white,omitempty"`
	Black *int   `json:"black,omitempty"`
	Of    string `json:"of,omitempty"`
	Value int    `json:"value"`
	Min   *int   `json:"min,omitempty"`
	Max   *int   `json:"max,omitempty"`
	Scale string `json:"scale,omitempty"`
}

type jsonSquares struct {
	Role    string   `json:"role"`
	Piece   string   `json:"piece,omitempty"`
	From    string   `json:"from,omitempty"`
	Squares []string `json:"squares"`
}

type jsonMove struct {
	Piece     string `json:"piece"`
	From      string `json:"from"`
	To        string `json:"to"`
	Promotion string `json:"promotion,omitempty"`
}

type jsonList struct {
	List        string          `json:"list"`
	Fingerprint string          `json:"fingerprint"`
	Types       []jsonListEntry `json:"types"`
}

type jsonListEntry struct {
	Bit     int    `json:"bit"`
	Name    string `json:"name"`
	Family  string `json:"family"`
	Context bool   `json:"context"`
}

func writeJSON(w io.Writer, a *Answer, list *List) error {
	out := jsonAnswer{FEN: a.FEN, List: list.Version, Fingerprint: list.Fingerprint}
	switch {
	case a.Err != nil:
		out.Error = a.Err.Error()
	case a.NotCovered:
		out.NotCovered = NotCovered
	default:
		out.Types = jsonTypes(a)
	}
	return json.NewEncoder(w).Encode(out)
}

func jsonTypes(a *Answer) []jsonType {
	proofs := proofsByTag(a.Proofs)
	var types []jsonType
	for t := range NumTags {
		if a.Types.Has(t) {
			types = append(types, jsonType{Name: t.String(), Context: contextMask.Has(t), Proof: jsonProof(proofs[t])})
		}
	}
	return types
}

func ProofJSON(pr *Proof) ([]byte, error) {
	return json.Marshal(jsonProof(pr))
}

func jsonProof(pr *Proof) []jsonPart {
	if pr == nil {
		return nil
	}
	parts := make([]jsonPart, len(pr.Parts))
	for i := range pr.Parts {
		parts[i] = jsonPartOf(&pr.Parts[i])
	}
	return parts
}

func jsonPartOf(p *Part) jsonPart {
	out := jsonPart{Side: p.Side, Facts: p.Facts}
	for i := range p.Numbers {
		out.Numbers = append(out.Numbers, jsonNumberOf(&p.Numbers[i]))
	}
	for i := range p.Squares {
		out.Squares = append(out.Squares, jsonSquaresOf(&p.Squares[i]))
	}
	for _, m := range p.Moves {
		out.Moves = append(out.Moves, jsonMove{
			Piece: m.Piece, From: m.From.String(), To: m.To.String(), Promotion: m.Promotion,
		})
	}
	return out
}

func jsonNumberOf(n *Number) jsonNumber {
	out := jsonNumber{
		What: n.What, Value: n.Value, Min: limit(n.Min, NoMin), Max: limit(n.Max, NoMax), Scale: n.Scale,
	}
	if n.Sides != nil {
		out.White, out.Black, out.Of = &n.Sides.White, &n.Sides.Black, n.Sides.Of
	}
	return out
}

func jsonSquaresOf(s *Squares) jsonSquares {
	out := jsonSquares{Role: s.Role, Piece: s.Piece, Squares: make([]string, len(s.Squares))}
	for i, sq := range s.Squares {
		out.Squares[i] = sq.String()
	}
	if s.Piece != "" {
		out.From = s.From.String()
	}
	return out
}

func limit(value, open int) *int {
	if value == open {
		return nil
	}
	return &value
}

func WriteList(w io.Writer, l *List) error {
	list := jsonList{List: l.Version, Fingerprint: l.Fingerprint}
	for t := range NumTags {
		list.Types = append(list.Types, jsonListEntry{
			Bit: int(t), Name: t.String(), Family: familyNames[definitions[t].family], Context: contextMask.Has(t),
		})
	}
	text, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	_, err = w.Write(append(text, '\n'))
	return err
}
