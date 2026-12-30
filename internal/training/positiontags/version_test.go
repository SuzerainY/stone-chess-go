package positiontags

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const pinnedFingerprint = "85c48c56ed92edd6cfb2260b7b6ad79ebe623b531893c82af1e113ceadb974c4"

var pinnedWalkCounts = [NumTags]int{
	PhasePawnEnding: 6171, PhaseEndgame: 49678, PhaseLateMiddlegame: 20235, PhaseMiddlegame: 23916,
	Men2To5: 26349, Men6To7: 11516, Men8Plus: 62135,
	MaterialLevel: 26481, MaterialEdge2: 7742, MaterialEdge3Plus: 65777, QueensOff: 53220,
	EdgeFewPawns: 29234, ExtraPieceEnding: 33729, BishopPairEdge: 18520, OppositeBishops: 8618,
	QueenVsTwoRooks: 98, RookVsBishopAndKnight: 827, Exchange: 3107, QueenVsThreeMinors: 246, PieceForPawns: 1316,
	LockedCenter: 1504, OpenCenter: 3683, IsolatedQueenPawn: 6621, BackwardPawn: 7953, DoubledIsolated: 12457,
	SpaceEdge: 2996, SymmetricPawnFiles: 6742, OppositeMajorities: 6515, AdvancedPasser: 12603, PawnOnSeventh: 8448,
	KingsUncastled: 10234, KingsOppositeWings: 5030, ThinShield: 2686, KingInCenter: 12177, Outpost: 1787,
	RookEnding: 708, MinorEnding: 7221, QueenEnding: 7, RookAndMinorEnding: 2942,
	FewMoves: 23474, SafeChecks: 6489,
}

func TestVersionIsSemver(t *testing.T) {
	if !regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`).MatchString(Version) {
		t.Errorf("Version %q is not MAJOR.MINOR.PATCH", Version)
	}
}

func TestTheFingerprintIsPinned(t *testing.T) {
	got, err := Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if got != pinnedFingerprint {
		t.Errorf("Fingerprint() = %s, pinned %s: a tag's answers changed, so Version and the pin move together",
			got, pinnedFingerprint)
	}
}

func TestEachTagsCountOnTheWalkIsPinned(t *testing.T) {
	var counts [NumTags]int
	for _, s := range walkSets() {
		for tag := range NumTags {
			counts[tag] += indicator(s.Has(tag))
		}
	}
	for tag := range NumTags {
		if counts[tag] != pinnedWalkCounts[tag] {
			t.Errorf("%s: %d of the walk's positions, pinned %d", tag, counts[tag], pinnedWalkCounts[tag])
		}
	}
}

func TestTheWalkHasOnlyPositionsWhoseSideToMoveIsNotInCheck(t *testing.T) {
	n := 0
	walk(checkedWalk, func(p *board.Position) {
		n++
		if p.InCheck() {
			t.Fatalf("%q: in check", p.FEN())
		}
	})
	if n != checkedWalk {
		t.Errorf("the walk visited %d positions, want %d", n, checkedWalk)
	}
}

func TestATagsFingerprintDependsOnItsNameItsBitAndItsColumn(t *testing.T) {
	sets := []Set{1 << PhaseEndgame, 0, 1 << PhaseEndgame}
	base := tagFingerprint(PhaseEndgame, sets)
	for name, other := range map[string][sha256.Size]byte{
		"another tag":     tagFingerprint(PhaseMiddlegame, []Set{1 << PhaseMiddlegame, 0, 1 << PhaseMiddlegame}),
		"another column":  tagFingerprint(PhaseEndgame, []Set{1 << PhaseEndgame, 1 << PhaseEndgame, 0}),
		"a longer column": tagFingerprint(PhaseEndgame, append(sets, 0)),
	} {
		if other == base {
			t.Errorf("%s gives the same fingerprint", name)
		}
	}
}

var (
	documentPath    = filepath.Join("..", "..", "..", "docs", "position-types.md")
	documentTag     = regexp.MustCompile(`(?m)^### (\d+)\. ([a-z0-9-]+)$`)
	documentVersion = regexp.MustCompile(`(?m)^\| (\d+\.\d+\.\d+) \| [0-9-]+ \| ([0-9a-f]{64}) \|`)
)

func readDocument(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(documentPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestTheDocumentListsEveryTagWithItsBitAndNothingElse(t *testing.T) {
	var listed []string
	for _, m := range documentTag.FindAllStringSubmatch(readDocument(t), -1) {
		listed = append(listed, m[1]+" "+m[2])
	}
	var table []string
	for tag := range NumTags {
		table = append(table, strconv.Itoa(int(tag))+" "+tag.String())
	}
	if !slices.Equal(listed, table) {
		t.Errorf("the document lists\n%s\nthe table has\n%s", strings.Join(listed, "\n"), strings.Join(table, "\n"))
	}
}

func TestTheDocumentsLastVersionIsVersionWithItsFingerprint(t *testing.T) {
	rows := documentVersion.FindAllStringSubmatch(readDocument(t), -1)
	if len(rows) == 0 {
		t.Fatal("the document has no versions table")
	}
	last := rows[len(rows)-1]
	fingerprint, err := Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if last[1] != Version || last[2] != fingerprint {
		t.Errorf("the last version row is %s %s, want %s %s", last[1], last[2], Version, fingerprint)
	}
}

func checkDocumentRows(rows [][]string, releases []Release) error {
	documented := map[string]string{}
	for _, row := range rows {
		documented[row[1]] = row[2]
	}
	for i := range releases {
		r := &releases[i]
		if got, ok := documented[r.Version]; !ok || got != hex.EncodeToString(r.Set[:]) {
			return fmt.Errorf("release %s: the document gives fingerprint %q, the versions file %x", r.Version, got,
				r.Set)
		}
	}
	return nil
}

func TestEveryReleaseHasItsFingerprintInTheDocument(t *testing.T) {
	rows := documentVersion.FindAllStringSubmatch(readDocument(t), -1)
	if err := checkDocumentRows(rows, readReleases(t)); err != nil {
		t.Error(err)
	}
}

func TestCheckDocumentRowsFindsAMissingOrWrongRow(t *testing.T) {
	r := Release{Version: "1.0.0", Set: [32]byte{1}}
	right := hex.EncodeToString(r.Set[:])
	if err := checkDocumentRows([][]string{{"", "1.0.0", right}}, []Release{r}); err != nil {
		t.Errorf("a matching row: %v", err)
	}
	if err := checkDocumentRows([][]string{{"", "0.1.0", right}}, []Release{r}); err == nil {
		t.Error("a release with no row passed")
	}
	if err := checkDocumentRows([][]string{{"", "1.0.0", strings.Repeat("0", 64)}}, []Release{r}); err == nil {
		t.Error("a row with another fingerprint passed")
	}
}
