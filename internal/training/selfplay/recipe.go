package selfplay

import (
	"errors"
	"fmt"

	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	MaxNodes       = 10_000_000
	MaxRandomPlies = 40
	MaxPlyCap      = 10_000
	headerFormat   = "seed %d\nnodes %d\nstart-nodes %d\nstart-max-score %d\n" +
		"random-plies %d\nply-cap %d\nhash-mb %d\nengine %s\nbench %d\nevaluation %s\n"
)

var (
	ErrNodes       = fmt.Errorf("want 1 to %d nodes", MaxNodes)
	ErrStartScore  = fmt.Errorf("want a start score bound of 0 to %d", search.MateBound-1)
	ErrRandomPlies = fmt.Errorf("want 0 to %d random plies", MaxRandomPlies)
	ErrPlyCap      = fmt.Errorf("want a ply cap above the random plies and at most %d", MaxPlyCap)
	ErrHash        = fmt.Errorf("want a hash of 1 to %d MB", search.MaxHashMB)
	errHeader      = errors.New("not a header as Format writes it")
)

type Recipe struct {
	Seed          uint64
	Nodes         uint64
	StartNodes    uint64
	StartMaxScore int
	RandomPlies   int
	PlyCap        int
	HashMB        int
}

func (r *Recipe) Validate() error {
	if err := r.validateSearches(); err != nil {
		return err
	}
	return r.validatePlies()
}

func (r *Recipe) validateSearches() error {
	switch {
	case r.Nodes < 1 || r.Nodes > MaxNodes:
		return fmt.Errorf("nodes %d: %w", r.Nodes, ErrNodes)
	case r.StartNodes < 1 || r.StartNodes > MaxNodes:
		return fmt.Errorf("start nodes %d: %w", r.StartNodes, ErrNodes)
	case r.StartMaxScore < 0 || r.StartMaxScore >= search.MateBound:
		return fmt.Errorf("%d: %w", r.StartMaxScore, ErrStartScore)
	case r.HashMB < 1 || r.HashMB > search.MaxHashMB:
		return fmt.Errorf("%d: %w", r.HashMB, ErrHash)
	}
	return nil
}

func (r *Recipe) validatePlies() error {
	switch {
	case r.RandomPlies < 0 || r.RandomPlies > MaxRandomPlies:
		return fmt.Errorf("%d: %w", r.RandomPlies, ErrRandomPlies)
	case r.PlyCap <= r.RandomPlies || r.PlyCap > MaxPlyCap:
		return fmt.Errorf("%d: %w", r.PlyCap, ErrPlyCap)
	}
	return nil
}

type Header struct {
	Recipe     Recipe
	Engine     string
	Bench      uint64
	Evaluation string
}

func (h *Header) Format() string {
	r := &h.Recipe
	return fmt.Sprintf(headerFormat, r.Seed, r.Nodes, r.StartNodes, r.StartMaxScore,
		r.RandomPlies, r.PlyCap, r.HashMB, h.Engine, h.Bench, h.Evaluation)
}

func ParseHeader(text string) (Header, error) {
	var h Header
	r := &h.Recipe
	_, err := fmt.Sscanf(text, headerFormat,
		&r.Seed, &r.Nodes, &r.StartNodes, &r.StartMaxScore, &r.RandomPlies, &r.PlyCap, &r.HashMB, &h.Engine, &h.Bench,
		&h.Evaluation)
	if err != nil {
		return Header{}, fmt.Errorf("%w: %w", errHeader, err)
	}
	if h.Format() != text {
		return Header{}, errHeader
	}
	if err := r.Validate(); err != nil {
		return Header{}, err
	}
	return h, nil
}
