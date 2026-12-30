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
	Moves   []string      `json:"moves,omitempty"`
}

type jsonNumber struct {
	What  string `json:"what"`
	Value int    `json:"value"`
	Min   *int   `json:"min,omitempty"`
	Max   *int   `json:"max,omitempty"`
}

type jsonSquares struct {
	Role    string   `json:"role"`
	Squares []string `json:"squares"`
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
	for _, n := range p.Numbers {
		out.Numbers = append(out.Numbers, jsonNumber{
			What: n.What, Value: n.Value, Min: limit(n.Min, NoMin),
			Max: limit(n.Max, NoMax),
		})
	}
	for _, s := range p.Squares {
		names := make([]string, len(s.Squares))
		for i, sq := range s.Squares {
			names[i] = sq.String()
		}
		out.Squares = append(out.Squares, jsonSquares{Role: s.Role, Squares: names})
	}
	for _, m := range p.Moves {
		out.Moves = append(out.Moves, m.String())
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
