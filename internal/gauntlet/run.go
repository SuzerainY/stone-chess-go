package gauntlet

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	EventsFile   = "events.ndjson"
	LogFile      = "fastchess.log"
	IdentityFile = "identity.txt"
)

var errNotPlayed = errors.New("was not played")

type played struct {
	slug     string
	identity []byte
	block    block
	result   blockResult
	reviews  []string
	logLines []string
}

type run struct {
	roster   Roster
	blocks   []*played
	problems []string
}

func Estimate(enginesPath, runDir string) (Report, error) {
	roster, err := readRoster(enginesPath)
	if err != nil {
		return Report{}, err
	}
	r := run{roster: roster}
	for i := range roster.Anchors {
		if err := r.load(runDir, &roster.Anchors[i]); err != nil {
			return Report{}, err
		}
	}
	r.checkSameIdentity()
	r.checkSameVersion()
	r.checkSameSize()
	r.checkSameOpenings()
	return r.report(), nil
}

func (r *run) load(runDir string, a *Anchor) error {
	p, err := loadBlock(runDir, r.roster.Stone.Name, a)
	if errors.Is(err, errNotPlayed) {
		r.problems = append(r.problems, err.Error())
		return nil
	}
	if err != nil {
		return err
	}
	r.blocks = append(r.blocks, p)
	return nil
}

func loadBlock(runDir, stone string, a *Anchor) (*played, error) {
	slug := Slug(a.Name)
	dir := filepath.Join(runDir, slug)
	identity, err := os.ReadFile(filepath.Join(dir, IdentityFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("block %s %w: no %s", slug, errNotPlayed, IdentityFile)
	}
	if err != nil {
		return nil, err
	}
	b, err := readBlockFile(filepath.Join(dir, EventsFile))
	if err != nil {
		return nil, fmt.Errorf("block %s: %w", slug, err)
	}
	rulings, err := readFaultsFile(filepath.Join(dir, FaultsFile))
	if err != nil {
		return nil, fmt.Errorf("block %s: %w", slug, err)
	}
	w, err := readWatchFile(filepath.Join(dir, BlockFile))
	if err != nil {
		return nil, fmt.Errorf("block %s: %w", slug, err)
	}
	p := played{slug: slug, identity: identity, block: b, reviews: w.reviews()}
	p.result = judgeBlock(&p.block, stone, a, rulings)
	p.result.problems = append(p.result.problems, w.problems()...)
	if p.result.hasFaults() {
		p.logLines, err = linesNaming(filepath.Join(dir, LogFile), stone)
		if err != nil {
			return nil, fmt.Errorf("block %s: %w", slug, err)
		}
	}
	return &p, nil
}

func readBlockFile(path string) (block, error) {
	f, err := os.Open(path)
	if err != nil {
		return block{}, err
	}
	b, readErr := readBlock(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return block{}, fmt.Errorf("%s: %w", path, err)
	}
	return b, nil
}

func linesNaming(path, name string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var lines []string
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		if strings.Contains(s.Text(), name) {
			lines = append(lines, strings.TrimSuffix(s.Text(), "\r"))
		}
	}
	return lines, s.Err()
}

func (r *run) checkSameIdentity() {
	for _, p := range r.blocks[min(1, len(r.blocks)):] {
		if !bytes.Equal(p.identity, r.blocks[0].identity) {
			r.problems = append(r.problems, fmt.Sprintf("block %s's %s differs from block %s's: blocks of"+
				" different builds or engines do not mix", p.slug, IdentityFile, r.blocks[0].slug))
		}
	}
}

func (r *run) checkSameVersion() {
	for _, p := range r.blocks[min(1, len(r.blocks)):] {
		if p.block.version != r.blocks[0].block.version {
			r.problems = append(r.problems, fmt.Sprintf("block %s ran fastchess %q and block %s ran %q:"+
				" a new fastchess version needs a new baseline", p.slug, p.block.version, r.blocks[0].slug,
				r.blocks[0].block.version))
		}
	}
}

func (r *run) checkSameSize() {
	for _, p := range r.blocks[min(1, len(r.blocks)):] {
		if p.block.total != r.blocks[0].block.total {
			r.problems = append(r.problems, fmt.Sprintf("block %s plans %d games and block %s plans %d: blocks of"+
				" different sizes do not mix", p.slug, p.block.total, r.blocks[0].slug, r.blocks[0].block.total))
		}
	}
}

func (r *run) checkSameOpenings() {
	for _, p := range r.blocks[min(1, len(r.blocks)):] {
		base := r.blocks[0]
		for _, round := range slices.Sorted(maps.Keys(p.result.openings)) {
			if want, ok := base.result.openings[round]; ok && want != p.result.openings[round] {
				r.problems = append(r.problems, fmt.Sprintf("round %d opens differently in blocks %s and %s:"+
					" every anchor must get the same openings", round, base.slug, p.slug))
			}
		}
	}
}
