package typeexamples

import (
	"errors"
	"fmt"
	"math/bits"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

var (
	errBothBranches = errors.New("the member board fires in both branches, so the second board has no other branch")
	errNoMember     = errors.New("no member board to take the other branch from")
	errReplay       = errors.New("the game replayed to the board's ply gives another FEN")
)

type Game struct {
	Number uint64
	ID     string
	Moves  []chess.Move
}

type Draw struct {
	tagger  positiontypes.Tagger
	members [positiontypes.NumTags]pool
	seconds [len(branchRules)][numBranches]pool
	misses  [len(nearMissRules)]pool
}

type Board struct {
	Tag        positiontypes.Tag
	Role       Role
	Seed       string
	Branch     string
	Fails      string
	Candidates []Candidate
	Chosen     int
	Fallback   bool
}

type sighting struct {
	record uint64
	game   *Game
	ply    int
	p      *board.Position
	types  positiontypes.Set
	proofs []positiontypes.Proof
}

func NewDraw() *Draw {
	d := &Draw{}
	for t := range positiontypes.NumTags {
		d.members[t] = newPool(SeedText(Member, t))
	}
	for i, r := range branchRules {
		d.seconds[i] = [numBranches]pool{newPool(SeedText(Second, r.tag)), newPool(SeedText(Second, r.tag))}
	}
	for i, r := range nearMissRules {
		d.misses[i] = newPool(SeedText(NearMiss, r.tag))
	}
	return d
}

func (d *Draw) Add(record uint64, g *Game, ply int, p *board.Position) {
	s := sighting{record: record, game: g, ply: ply, p: p, types: d.tagger.Of(p)}
	d.addMembers(&s)
	d.addSeconds(&s)
	d.addNearMisses(&s)
}

func (d *Draw) addMembers(s *sighting) {
	for t := range positiontypes.NumTags {
		pl := &d.members[t]
		if !s.types.Has(t) {
			continue
		}
		if key := pl.key(s.record); pl.wants(key, s.game.Number) {
			c := candidateOf(s, t, key, d.proofOf(s, t))
			pl.add(&c)
		}
	}
}

func (d *Draw) addSeconds(s *sighting) {
	for i, r := range branchRules {
		pools := &d.seconds[i]
		if !s.types.Has(r.tag) {
			continue
		}
		key := pools[BranchA].key(s.record)
		if !pools[BranchA].wants(key, s.game.Number) && !pools[BranchB].wants(key, s.game.Number) {
			continue
		}
		c := candidateOf(s, r.tag, key, d.proofOf(s, r.tag))
		for b := range numBranches {
			if c.branches>>b&1 == 1 && pools[b].wants(key, s.game.Number) {
				pools[b].add(&c)
			}
		}
	}
}

func (d *Draw) addNearMisses(s *sighting) {
	for i, r := range nearMissRules {
		pl := &d.misses[i]
		if s.types.Has(r.tag) {
			continue
		}
		key := pl.key(s.record)
		if !pl.wants(key, s.game.Number) {
			continue
		}
		if proof, ok := d.tagger.NearMiss(s.p, r.tag); ok {
			c := candidateOf(s, r.tag, key, proof)
			pl.add(&c)
		}
	}
}

func (d *Draw) proofOf(s *sighting, t positiontypes.Tag) positiontypes.Proof {
	if s.proofs == nil {
		_, s.proofs = d.tagger.Prove(s.p)
	}
	return s.proofs[slices.IndexFunc(s.proofs, func(pr positiontypes.Proof) bool { return pr.Tag == t })]
}

func candidateOf(s *sighting, t positiontypes.Tag, key uint64, proof positiontypes.Proof) Candidate {
	return Candidate{
		Key: key, Record: s.record, Game: s.game.Number, GameID: s.game.ID, Ply: s.ply, FEN: s.p.FEN(),
		Moves: slices.Clone(s.game.Moves[:s.ply]), Types: s.types, Instances: instancesOf(&proof),
		Others: bits.OnesCount64(uint64(s.types.Specific() &^ (1 << t))), Proof: proof,
		branches: branchesOf(t, &proof, s.p),
	}
}

func (d *Draw) Boards() ([]Board, error) {
	var boards []Board
	for t := range positiontypes.NumTags {
		boards = append(boards, boardOf(t, Member, "", d.members[t].picks))
	}
	for i, r := range branchRules {
		member := &boards[r.tag]
		b, err := secondBranch(member)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", r.tag, err)
		}
		boards = append(boards, boardOf(r.tag, Second, r.names[b], d.seconds[i][b].picks))
	}
	for i, r := range nearMissRules {
		miss := boardOf(r.tag, NearMiss, "", d.misses[i].picks)
		miss.Fails = r.fails
		boards = append(boards, miss)
	}
	return boards, checkReplays(boards)
}

func boardOf(t positiontypes.Tag, r Role, branch string, candidates []Candidate) Board {
	b := Board{Tag: t, Role: r, Seed: SeedText(r, t), Branch: branch, Candidates: candidates}
	if len(candidates) > 0 {
		b.Chosen = choose(candidates)
		b.Fallback = candidates[b.Chosen].Instances != 1
	}
	return b
}

func secondBranch(member *Board) (Branch, error) {
	if len(member.Candidates) == 0 {
		return 0, errNoMember
	}
	taken := member.Candidates[member.Chosen].branches
	if bits.OnesCount8(uint8(taken)) != 1 {
		return 0, errBothBranches
	}
	return Branch(bits.TrailingZeros8(uint8(taken))) ^ 1, nil
}

func checkReplays(boards []Board) error {
	for i := range boards {
		for j := range boards[i].Candidates {
			if err := checkReplay(&boards[i].Candidates[j]); err != nil {
				return fmt.Errorf("%s %s, game %s ply %d: %w", boards[i].Tag, boards[i].Role,
					boards[i].Candidates[j].GameID, boards[i].Candidates[j].Ply, err)
			}
		}
	}
	return nil
}

func checkReplay(c *Candidate) error {
	p := board.StartPosition()
	for _, m := range c.Moves {
		p.Make(m)
	}
	if p.FEN() != c.FEN {
		return fmt.Errorf("%w: %q, the draw has %q", errReplay, p.FEN(), c.FEN)
	}
	return nil
}
