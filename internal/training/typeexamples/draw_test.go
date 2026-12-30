package typeexamples

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const (
	walkGames      = 400
	walkPlies      = 80
	walkSeed       = 0x5eed
	gamesPerNumber = 2
)

type sightingAt struct {
	record uint64
	game   *Game
	ply    int
	p      board.Position
}

func walkGame(source *chess.SplitMix, n uint64) *Game {
	g := &Game{Number: n / gamesPerNumber, ID: strconv.FormatUint(n, 10)}
	p := board.StartPosition()
	for range walkPlies {
		var list board.MoveList
		p.GenerateLegal(&list)
		if list.Len() == 0 {
			break
		}
		m := list.Moves()[source.Below(list.Len())]
		g.Moves = append(g.Moves, m)
		p.Make(m)
	}
	return g
}

func walkSightings() []sightingAt {
	source := chess.NumberedSplitMix(walkSeed, 0)
	var all []sightingAt
	record := uint64(0)
	for n := range uint64(walkGames) {
		g := walkGame(&source, n)
		p := board.StartPosition()
		for ply, m := range g.Moves {
			if !p.InCheck() {
				all = append(all, sightingAt{record, g, ply, p})
				record++
			}
			p.Make(m)
		}
	}
	return all
}

func drawOf(sightings []sightingAt) *Draw {
	d := NewDraw()
	for i := range sightings {
		s := &sightings[i]
		d.Add(s.record, s.game, s.ply, &s.p)
	}
	return d
}

type everyPosition struct {
	tagger  positiontypes.Tagger
	members [positiontypes.NumTags][]Candidate
	seconds [len(branchRules)][numBranches][]Candidate
	misses  [len(nearMissRules)][]Candidate
}

func (e *everyPosition) add(s *sightingAt) {
	types, proofs := e.tagger.Prove(&s.p)
	at := sighting{record: s.record, game: s.game, ply: s.ply, p: &s.p, types: types, proofs: proofs}
	for _, pr := range proofs {
		key := keyFor(Member, pr.Tag, s.record)
		e.members[pr.Tag] = append(e.members[pr.Tag], candidateOf(&at, pr.Tag, key, pr))
	}
	for i, r := range branchRules {
		if !types.Has(r.tag) {
			continue
		}
		c := candidateOf(&at, r.tag, keyFor(Second, r.tag, s.record), proofOfTag(proofs, r.tag))
		for b := range numBranches {
			if c.branches>>b&1 == 1 {
				e.seconds[i][b] = append(e.seconds[i][b], c)
			}
		}
	}
	for i, r := range nearMissRules {
		if proof, ok := e.tagger.NearMiss(&s.p, r.tag); ok {
			e.misses[i] = append(e.misses[i], candidateOf(&at, r.tag, keyFor(NearMiss, r.tag, s.record), proof))
		}
	}
}

func keyFor(r Role, t positiontypes.Tag, record uint64) uint64 {
	pl := newPool(SeedText(r, t))
	return pl.key(record)
}

func proofOfTag(proofs []positiontypes.Proof, t positiontypes.Tag) positiontypes.Proof {
	return proofs[slices.IndexFunc(proofs, func(pr positiontypes.Proof) bool { return pr.Tag == t })]
}

func smallestGames(all []Candidate) []Candidate {
	slices.SortStableFunc(all, func(a, b Candidate) int { return cmp.Compare(a.Key, b.Key) })
	var picks []Candidate
	for i := range all {
		seen := slices.ContainsFunc(picks, func(p Candidate) bool { return p.Game == all[i].Game })
		if !seen && len(picks) < Slots {
			picks = append(picks, all[i])
		}
	}
	return picks
}

func sameCandidates(got, want []Candidate) bool {
	return slices.EqualFunc(got, want, func(a, b Candidate) bool {
		return a.Key == b.Key && a.Record == b.Record && a.Instances == b.Instances && a.Others == b.Others &&
			a.branches == b.branches && a.FEN == b.FEN
	})
}

func TestTheDrawEqualsEvaluatingEveryPosition(t *testing.T) {
	sightings := walkSightings()
	d := drawOf(sightings)
	var every everyPosition
	for i := range sightings {
		every.add(&sightings[i])
	}
	for tag := range positiontypes.NumTags {
		if got, want := d.members[tag].picks, smallestGames(every.members[tag]); !sameCandidates(got, want) {
			t.Errorf("%s member: %d candidates differ from the %d of every position", tag, len(got), len(want))
		}
	}
	for i, r := range branchRules {
		for b := range numBranches {
			if got, want := d.seconds[i][b].picks, smallestGames(every.seconds[i][b]); !sameCandidates(got, want) {
				t.Errorf("%s second, branch %d: candidates differ from every position's", r.tag, b)
			}
		}
	}
	for i, r := range nearMissRules {
		if got, want := d.misses[i].picks, smallestGames(every.misses[i]); !sameCandidates(got, want) {
			t.Errorf("%s near miss: %d candidates differ from the %d of every position", r.tag, len(got), len(want))
		}
	}
}

func TestTheWalkFillsEnoughPoolsForTheDrawToSkipPositions(t *testing.T) {
	d := drawOf(walkSightings())
	full := 0
	for i := range d.members {
		full += indicator(len(d.members[i].picks) == Slots)
	}
	for i := range d.misses {
		full += indicator(len(d.misses[i].picks) == Slots)
	}
	if full < len(d.members)/2+len(d.misses)/2 {
		t.Errorf("only %d pools are full, too few for the equality test to test skipping", full)
	}
}

func TestAGameIsRepresentedOnceByItsSmallestKey(t *testing.T) {
	games := []uint64{1, 2, 1, 1, 3, 2}
	pl := newPool("test")
	smallest := map[uint64]uint64{}
	for record, game := range games {
		key := pl.key(uint64(record))
		if pl.wants(key, game) {
			pl.add(&Candidate{Key: key, Record: uint64(record), Game: game})
		}
		if k, ok := smallest[game]; !ok || key < k {
			smallest[game] = key
		}
	}
	got := map[uint64]uint64{}
	for _, c := range pl.picks {
		got[c.Game] = c.Key
	}
	byKey := func(a, b Candidate) int { return cmp.Compare(a.Key, b.Key) }
	if !maps.Equal(got, smallest) || len(pl.picks) != len(smallest) || !slices.IsSortedFunc(pl.picks, byKey) {
		t.Errorf("the pool holds %v in %d candidates, want each game once at its smallest key, %v, in key order",
			got, len(pl.picks), smallest)
	}
}

func TestAChoiceTakesOneInstanceThenFewestOtherTypesThenTheSmallerKey(t *testing.T) {
	tests := []struct {
		name       string
		candidates []Candidate
		want       int
	}{
		{
			"one instance beats fewer other types",
			[]Candidate{{Key: 1, Instances: 2}, {Key: 2, Instances: 1, Others: 5}},
			1,
		},
		{
			"fewer other types beat a smaller key",
			[]Candidate{{Key: 1, Instances: 1, Others: 3}, {Key: 2, Instances: 1}},
			1,
		},
		{"the smaller key breaks a tie", []Candidate{{Key: 2, Instances: 1}, {Key: 1, Instances: 1}}, 1},
		{
			"with no single instance, the fewest",
			[]Candidate{{Key: 1, Instances: 3}, {Key: 2, Instances: 2, Others: 4}},
			1,
		},
	}
	for _, tt := range tests {
		if got := choose(tt.candidates); got != tt.want {
			t.Errorf("%s: chose %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestABoardIsAFallbackExactlyWhenItsChoiceHasMoreThanOneInstance(t *testing.T) {
	for _, instances := range []int{1, 2, 3} {
		b := boardOf(positiontypes.Outpost, Member, "", []Candidate{{Key: 1, Instances: instances}})
		if b.Fallback != (instances != 1) {
			t.Errorf("%d instances: fallback %t", instances, b.Fallback)
		}
	}
}

func TestBoardsRefuseACandidateWhoseGameReplaysToAnotherFEN(t *testing.T) {
	sightings := walkSightings()
	d := drawOf(sightings)
	d.members[positiontypes.PhaseMiddlegame].picks[0].FEN = "8/8/8/8/8/8/8/K6k w - - 0 1"
	if _, err := d.Boards(); !errors.Is(err, errReplay) {
		t.Errorf("Boards gives %v, want %v", err, errReplay)
	}
}

func TestEverySecondBoardIsInTheBranchItsMemberIsNot(t *testing.T) {
	boards, err := drawOf(walkSightings()).Boards()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range branchRules {
		member, second := boardFor(boards, r.tag, Member), boardFor(boards, r.tag, Second)
		if len(member.Candidates) == 0 || len(second.Candidates) == 0 {
			continue
		}
		taken := member.Candidates[member.Chosen].branches
		if second.Candidates[second.Chosen].branches&^taken == 0 || second.Branch == "" {
			t.Errorf("%s: member in branches %b, second in %b (%q)", r.tag, taken,
				second.Candidates[second.Chosen].branches, second.Branch)
		}
	}
}

func boardFor(boards []Board, t positiontypes.Tag, r Role) *Board {
	return &boards[slices.IndexFunc(boards, func(b Board) bool { return b.Tag == t && b.Role == r })]
}
