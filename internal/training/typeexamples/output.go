package typeexamples

import (
	"encoding/json"
	"io"
	"slices"
	"strconv"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

type Header struct {
	List         string   `json:"list"`
	Fingerprint  string   `json:"fingerprint"`
	CorpusSHA256 string   `json:"corpusSha256"`
	GamesSHA256  string   `json:"gamesSha256"`
	SeedPatterns []string `json:"seedPatterns"`
	DrawCommit   string   `json:"drawCommit"`
}

type gameRef struct {
	ID  string `json:"id"`
	Ply int    `json:"ply"`
}

type example struct {
	Type      string          `json:"type"`
	Role      string          `json:"role"`
	Branch    string          `json:"branch,omitempty"`
	Fails     string          `json:"fails,omitempty"`
	FEN       string          `json:"fen"`
	LastMove  []string        `json:"lastMove,omitempty"`
	Game      gameRef         `json:"game"`
	Seed      string          `json:"seed"`
	DrawIndex int             `json:"drawIndex"`
	Types     []string        `json:"types"`
	Proof     json.RawMessage `json:"proof,omitempty"`
	Candidate json.RawMessage `json:"candidate,omitempty"`
}

type missing struct {
	Type string `json:"type"`
	Role string `json:"role"`
}

type examplesFile struct {
	Header
	Boards       []example `json:"boards"`
	NoCandidates []missing `json:"noCandidates"`
}

type drawnCandidate struct {
	DrawIndex int             `json:"drawIndex"`
	Key       string          `json:"key"`
	Record    uint64          `json:"record"`
	Game      gameRef         `json:"game"`
	FEN       string          `json:"fen"`
	Types     []string        `json:"types"`
	Instances int             `json:"instances"`
	Others    int             `json:"otherTypes"`
	Proof     json.RawMessage `json:"proof"`
}

type drawnBoard struct {
	Type       string           `json:"type"`
	Role       string           `json:"role"`
	Seed       string           `json:"seed"`
	Branch     string           `json:"branch,omitempty"`
	Fails      string           `json:"fails,omitempty"`
	Chosen     *int             `json:"chosen"`
	Fallback   bool             `json:"fallback"`
	Candidates []drawnCandidate `json:"candidates"`
}

type drawFile struct {
	Header
	Program         string       `json:"program"`
	Boards          []drawnBoard `json:"boards"`
	SharedGames     []Shared     `json:"sharedGames"`
	SharedPositions []Shared     `json:"sharedPositions"`
}

func SeedPatterns() []string {
	patterns := make([]string, numRoles)
	for r := range numRoles {
		patterns[r] = SeedPattern(r)
	}
	return patterns
}

func WriteExamples(w io.Writer, h *Header, boards []Board) error {
	out := examplesFile{Header: *h, Boards: []example{}, NoCandidates: []missing{}}
	for i := range boards {
		b := &boards[i]
		if len(b.Candidates) == 0 {
			out.NoCandidates = append(out.NoCandidates, missing{b.Tag.String(), b.Role.String()})
			continue
		}
		e, err := exampleOf(b)
		if err != nil {
			return err
		}
		out.Boards = append(out.Boards, e)
	}
	return writeIndented(w, &out)
}

func exampleOf(b *Board) (example, error) {
	c := &b.Candidates[b.Chosen]
	e := example{
		Type: b.Tag.String(), Role: b.Role.String(), Branch: b.Branch, Fails: b.Fails, FEN: c.FEN,
		LastMove: lastMove(c), Game: gameRef{c.GameID, c.Ply}, Seed: b.Seed, DrawIndex: b.Chosen,
		Types: typeNames(c.Types),
	}
	proof, err := positiontypes.ProofJSON(&c.Proof)
	if err != nil {
		return example{}, err
	}
	if b.Role == NearMiss {
		e.Candidate, err = candidateSquares(&c.Proof)
		return e, err
	}
	e.Proof = proof
	return e, nil
}

func lastMove(c *Candidate) []string {
	if len(c.Moves) == 0 {
		return nil
	}
	m := c.Moves[len(c.Moves)-1]
	return []string{m.From().String(), m.To().String()}
}

func typeNames(s positiontypes.Set) []string {
	var names []string
	for t := range positiontypes.NumTags {
		if s.Has(t) {
			names = append(names, t.String())
		}
	}
	return names
}

func candidateSquares(pr *positiontypes.Proof) (json.RawMessage, error) {
	marked := positiontypes.Proof{Tag: pr.Tag}
	for _, part := range pr.Parts {
		if len(part.Squares) > 0 {
			marked.Parts = append(marked.Parts, positiontypes.Part{Side: part.Side, Squares: part.Squares})
		}
	}
	if len(marked.Parts) == 0 {
		return nil, nil
	}
	return positiontypes.ProofJSON(&marked)
}

func WriteDraw(w io.Writer, h *Header, program string, boards []Board) error {
	out := drawFile{
		Header: *h, Program: program, Boards: make([]drawnBoard, len(boards)),
		SharedGames: SharedGames(boards), SharedPositions: SharedPositions(boards),
	}
	for i := range boards {
		b, err := drawnBoardOf(&boards[i])
		if err != nil {
			return err
		}
		out.Boards[i] = b
	}
	return writeIndented(w, &out)
}

func drawnBoardOf(b *Board) (drawnBoard, error) {
	out := drawnBoard{
		Type: b.Tag.String(), Role: b.Role.String(), Seed: b.Seed, Branch: b.Branch, Fails: b.Fails,
		Fallback: b.Fallback, Candidates: make([]drawnCandidate, len(b.Candidates)),
	}
	if len(b.Candidates) > 0 {
		out.Chosen = &b.Chosen
	}
	for i := range b.Candidates {
		c := &b.Candidates[i]
		proof, err := positiontypes.ProofJSON(&c.Proof)
		if err != nil {
			return drawnBoard{}, err
		}
		out.Candidates[i] = drawnCandidate{
			DrawIndex: i, Key: strconv.FormatUint(c.Key, 16), Record: c.Record, Game: gameRef{c.GameID, c.Ply},
			FEN: c.FEN, Types: typeNames(c.Types), Instances: c.Instances, Others: c.Others, Proof: proof,
		}
	}
	return out, nil
}

func writeIndented(w io.Writer, v any) error {
	text, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = w.Write(slices.Concat(text, []byte("\n")))
	return err
}
