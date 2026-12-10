package gauntlet

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type BlockState uint8

const (
	Missing BlockState = iota
	Invalid
	StoneFault
	Valid
	numBlockStates
)

var blockStateNames = [numBlockStates]string{
	Missing: "missing", Invalid: "invalid", StoneFault: "stone-fault", Valid: "valid",
}

func (s BlockState) String() string {
	return blockStateNames[s]
}

type BlockStatus struct {
	Slug   string
	State  BlockState
	Reason string
}

func BlockStatuses(enginesPath, runDir string) ([]BlockStatus, error) {
	roster, err := readRoster(enginesPath)
	if err != nil {
		return nil, err
	}
	statuses := make([]BlockStatus, len(roster.Anchors))
	for i := range roster.Anchors {
		statuses[i] = blockStatus(runDir, roster.Stone.Name, &roster.Anchors[i])
	}
	return statuses, nil
}

func blockStatus(runDir, stone string, a *Anchor) BlockStatus {
	p, err := loadBlock(runDir, stone, a)
	switch {
	case errors.Is(err, errNotPlayed):
		return BlockStatus{Slug(a.Name), Missing, err.Error()}
	case err != nil:
		return BlockStatus{Slug(a.Name), Invalid, err.Error()}
	case p.result.unexplained > 0:
		return BlockStatus{p.slug, StoneFault, strings.Join(p.result.problems, "; ")}
	case !p.result.valid():
		return BlockStatus{p.slug, Invalid, strings.Join(p.result.problems, "; ")}
	}
	return BlockStatus{Slug: p.slug, State: Valid}
}

func WriteBlockStatuses(w io.Writer, statuses []BlockStatus) error {
	var b strings.Builder
	for _, s := range statuses {
		reason := strings.ReplaceAll(s.Reason, "\n", "; ")
		b.WriteString(strings.TrimSpace(s.Slug+" "+s.State.String()+" "+reason) + "\n")
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write block statuses: %w", err)
	}
	return nil
}
