package typeexamples

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

var ruleLine = regexp.MustCompile(`(?s)- \*\*Rule:\*\*(.*?)(\n- \*\*|\n#|$)`)

func ruleOf(t *testing.T, doc string, tag positiontypes.Tag) string {
	t.Helper()
	start := strings.Index(doc, ". "+tag.String()+"\n")
	if start < 0 {
		t.Fatalf("docs/position-types.md has no section for %s", tag)
	}
	rule := ruleLine.FindStringSubmatch(doc[start:])
	if rule == nil {
		t.Fatalf("%s's section has no rule", tag)
	}
	return strings.Join(strings.Fields(rule[1]), " ")
}

func TestEveryNearMissQuotesWhatItFailsWordForWordFromItsTypesRule(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "position-types.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range nearMissRules {
		if rule := ruleOf(t, string(doc), r.tag); !strings.Contains(rule, r.fails) {
			t.Errorf("%s: %q is not in its rule %q", r.tag, r.fails, rule)
		}
	}
}

func TestSeedTextsNameTheListsVersionTheRoleAndTheType(t *testing.T) {
	tests := []struct {
		role Role
		tag  positiontypes.Tag
		want string
	}{
		{Member, positiontypes.Outpost, "stone-position-types-2.0.0-examples-outpost"},
		{Second, positiontypes.ThinShield, "stone-position-types-2.0.0-second-thin-shield"},
		{NearMiss, positiontypes.KingInCenter, "stone-position-types-2.0.0-near-misses-king-in-center"},
	}
	for _, tt := range tests {
		if got := SeedText(tt.role, tt.tag); got != tt.want {
			t.Errorf("%s %s: %q, want %q", tt.role, tt.tag, got, tt.want)
		}
	}
	if got := SeedPatterns()[NearMiss]; got != "stone-position-types-2.0.0-near-misses-<type>" {
		t.Errorf("near-miss seed pattern %q", got)
	}
}

func TestEachSecondBoardsBranchIsReadFromTheProofPartAsTheRulesSay(t *testing.T) {
	tests := []struct {
		tag  positiontypes.Tag
		fen  string
		want branches
	}{
		{positiontypes.KingInCenter, "r3k2r/pppq1ppp/8/8/8/8/PPPQ1PPP/R2K3R w - - 0 1", 1 << BranchA},
		{positiontypes.KingInCenter, "1n1qkbn1/ppp1pppp/8/8/8/8/PPP1PPPP/1N1QKBN1 b - - 0 1", 1 << BranchB},
		{positiontypes.ThinShield, "3qk1r1/8/8/8/8/8/1q5P/7K w - - 0 1", 1 << BranchA},
		{positiontypes.ThinShield, "1r1qk3/8/8/8/8/8/8/2K5 w - - 0 1", 1 << BranchB},
		{positiontypes.BackwardPawn, "4k3/7p/8/8/2p5/2P5/1P6/4K3 w - - 0 1", 1 << BranchA},
		{positiontypes.BackwardPawn, "4k3/7p/8/2p5/2P5/1P6/8/4K3 w - - 0 1", 1 << BranchB},
		{positiontypes.BackwardPawn, "4k3/6p1/5p2/5P2/8/8/8/4K3 b - - 0 1", 1 << BranchA},
	}
	var tagger positiontypes.Tagger
	for _, tt := range tests {
		p, err := board.ParseFEN(tt.fen)
		if err != nil {
			t.Fatal(err)
		}
		types, proofs := tagger.Prove(&p)
		if !types.Has(tt.tag) {
			t.Errorf("%s does not fire on %q", tt.tag, tt.fen)
			continue
		}
		pr := proofOfTag(proofs, tt.tag)
		if got := branchesOf(tt.tag, &pr, &p); got != tt.want {
			t.Errorf("%s %q: branches %b, want %b", tt.tag, tt.fen, got, tt.want)
		}
	}
}

func TestAProofWithASidesPartCountsAnInstanceForEachAndOneWithoutAnyCountsOne(t *testing.T) {
	tests := []struct {
		proof positiontypes.Proof
		want  int
	}{
		{positiontypes.Proof{Parts: []positiontypes.Part{{}}}, 1},
		{positiontypes.Proof{Parts: []positiontypes.Part{{}, {Side: "white"}}}, 1},
		{positiontypes.Proof{Parts: []positiontypes.Part{{Side: "white"}, {Side: "white"}, {Side: "black"}}}, 3},
	}
	for _, tt := range tests {
		if got := instancesOf(&tt.proof); got != tt.want {
			t.Errorf("%+v: %d instances, want %d", tt.proof, got, tt.want)
		}
	}
}
