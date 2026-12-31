package typeexamples

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

func nearMissBoard(t *testing.T, tag positiontypes.Tag, fen string) Board {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	var tagger positiontypes.Tagger
	proof, ok := tagger.NearMiss(&p, tag)
	if !ok {
		t.Fatalf("%q is no near miss of %s", fen, tag)
	}
	c := Candidate{Key: 1, Instances: 1, FEN: fen, Types: tagger.Of(&p), Proof: proof}
	return boardOf(tag, NearMiss, "", []Candidate{c})
}

func TestANearMissGivesItsMarkedSquaresAsItsCandidateAndNoProof(t *testing.T) {
	b := nearMissBoard(t, positiontypes.Outpost, "4k3/2p5/8/3N4/4P3/8/8/4K3 w - - 0 1")
	e, err := exampleOf(&b)
	if err != nil {
		t.Fatal(err)
	}
	var parts []struct {
		Side    string            `json:"side"`
		Squares []json.RawMessage `json:"squares"`
		Numbers []json.RawMessage `json:"numbers"`
	}
	if err := json.Unmarshal(e.Candidate, &parts); err != nil {
		t.Fatal(err)
	}
	if e.Proof != nil || len(parts) != 1 || parts[0].Side != "white" || len(parts[0].Squares) == 0 ||
		parts[0].Numbers != nil {
		t.Errorf("proof %s, candidate %s; want no proof and white's squares only", e.Proof, e.Candidate)
	}
}

func TestANearMissThatMarksNoSquareHasNoCandidate(t *testing.T) {
	b := nearMissBoard(t, positiontypes.SafeChecks, "k7/8/8/8/8/8/8/1R2K2R w - - 0 1")
	if e, err := exampleOf(&b); err != nil || e.Candidate != nil {
		t.Errorf("candidate %s, %v; want none", e.Candidate, err)
	}
}

func TestTheLastMoveIsTheMoveBeforeTheBoardAndAStartHasNone(t *testing.T) {
	p := board.StartPosition()
	var list board.MoveList
	p.GenerateLegal(&list)
	i := slices.IndexFunc(list.Moves(), func(m chess.Move) bool { return m.From() == chess.E2 && m.To() == chess.E4 })
	if got := lastMove(&Candidate{Moves: list.Moves()[i : i+1]}); !slices.Equal(got, []string{"e2", "e4"}) {
		t.Errorf("last move %q, want e2 e4", got)
	}
	if got := lastMove(&Candidate{}); got != nil {
		t.Errorf("the start has last move %q", got)
	}
}

func TestSharedListsTheGamesAndPositionsThatMoreThanOneChosenBoardShows(t *testing.T) {
	kings, laterKings, cornerKings := "4k3/8/8/8/8/8/8/4K3 w - - 0 1", "4k3/8/8/8/8/8/8/4K3 w - - 5 9",
		"k7/8/8/8/8/8/8/7K w - - 0 1"
	boards := []Board{
		{Tag: positiontypes.Outpost, Role: Member, Candidates: []Candidate{{Game: 3, FEN: kings}}},
		{Tag: positiontypes.Outpost, Role: NearMiss, Candidates: []Candidate{{Game: 3, FEN: laterKings}}},
		{Tag: positiontypes.ThinShield, Role: Member, Candidates: []Candidate{{Game: 4, FEN: cornerKings}}},
		{Tag: positiontypes.ThinShield, Role: Second},
	}
	games, positions := SharedGames(boards), SharedPositions(boards)
	want := []string{"outpost member", "outpost near-miss"}
	if len(games) != 1 || games[0].What != "3" || !slices.Equal(games[0].Boards, want) {
		t.Errorf("shared games %+v, want game 3 on %q", games, want)
	}
	if len(positions) != 1 || positions[0].What != "4k3/8/8/8/8/8/8/4K3 w" {
		t.Errorf("shared positions %+v, want the two kings' board", positions)
	}
}

func TestExamplesListTheBoardsWithNoCandidate(t *testing.T) {
	var out bytes.Buffer
	boards := []Board{{Tag: positiontypes.QueenVsThreeMinors, Role: Member}}
	if err := WriteExamples(&out, &Header{}, boards); err != nil {
		t.Fatal(err)
	}
	var written struct {
		Boards       []json.RawMessage `json:"boards"`
		NoCandidates []missing         `json:"noCandidates"`
	}
	if err := json.Unmarshal(out.Bytes(), &written); err != nil {
		t.Fatal(err)
	}
	want := missing{"imb-queen-v-three-minors", "member"}
	if len(written.Boards) != 0 || !slices.Equal(written.NoCandidates, []missing{want}) {
		t.Errorf("boards %d, no candidates %+v; want none and %+v", len(written.Boards), written.NoCandidates, want)
	}
}
