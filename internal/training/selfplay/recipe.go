package selfplay

import (
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	MaxNodes       = 10_000_000
	MaxRandomPlies = 40
	MaxPlyCap      = 10_000
	headerFormat   = "seed %d\nnodes %d\nstart-nodes %d\nstart-max-score %d\n" +
		"random-plies %d\nply-cap %d\nhash-mb %d\nengine %s\nbench %d\nevaluation %s\n"
	softNodesFormat = "soft-nodes %d\n"
	startsFormat    = "starts %s %d\n"
	sha256Bytes     = 32
	HalfBlock       = 10
)

var (
	ErrNodes       = fmt.Errorf("want 1 to %d nodes", MaxNodes)
	ErrSoftNodes   = errors.New("want no soft node limit, or one of at most the nodes")
	ErrStartScore  = fmt.Errorf("want a start score bound of 0 to %d", search.MateBound-1)
	ErrRandomPlies = fmt.Errorf("want 0 to %d random plies", MaxRandomPlies)
	ErrPlyCap      = fmt.Errorf("want a ply cap above the random plies and at most %d", MaxPlyCap)
	ErrHash        = fmt.Errorf("want a hash of 1 to %d MB", search.MaxHashMB)
	ErrStarts      = errors.New("want a starts file's lowercase SHA-256 and its count of starts, or neither")
	errHeader      = errors.New("not a header as Format writes it")
)

type Recipe struct {
	Seed          uint64
	Nodes         uint64
	SoftNodes     uint64
	StartNodes    uint64
	StartMaxScore int
	RandomPlies   int
	PlyCap        int
	HashMB        int
	Starts        StartSet
}

type StartSet struct {
	SHA256 string
	Count  int
}

type Start []chess.Move

func (r *Recipe) Attacking(number uint64) bool {
	return r.Starts.Count > 0 && number/HalfBlock%2 == 1
}

func (r *Recipe) Labelled() bool {
	return r.SoftNodes > 0
}

func (r *Recipe) label(result *search.Result, repeatsThePast bool) Label {
	if !r.Labelled() {
		return Label{Score: result.Score}
	}
	return Label{Score: result.Score, Depth: result.Depth, Cut: result.Interrupted, Repetition: repeatsThePast}
}

func StartIndex(number uint64) int {
	return int(number/(2*HalfBlock)*HalfBlock + number%HalfBlock)
}

func (r *Recipe) Validate() error {
	if err := r.validateSearches(); err != nil {
		return err
	}
	if err := r.validatePlies(); err != nil {
		return err
	}
	return r.Starts.validate()
}

func (s *StartSet) validate() error {
	sum, err := hex.DecodeString(s.SHA256)
	named := err == nil && len(sum) == sha256Bytes && strings.ToLower(s.SHA256) == s.SHA256
	if s.Count < 0 || named != (s.Count > 0) {
		return fmt.Errorf("%q and %d: %w", s.SHA256, s.Count, ErrStarts)
	}
	return nil
}

func (r *Recipe) validateSearches() error {
	switch {
	case r.Nodes < 1 || r.Nodes > MaxNodes:
		return fmt.Errorf("nodes %d: %w", r.Nodes, ErrNodes)
	case r.SoftNodes > r.Nodes:
		return fmt.Errorf("soft nodes %d over %d: %w", r.SoftNodes, r.Nodes, ErrSoftNodes)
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
	text := fmt.Sprintf(headerFormat, r.Seed, r.Nodes, r.StartNodes, r.StartMaxScore,
		r.RandomPlies, r.PlyCap, r.HashMB, h.Engine, h.Bench, h.Evaluation)
	if r.SoftNodes > 0 {
		text += fmt.Sprintf(softNodesFormat, r.SoftNodes)
	}
	if r.Starts.Count != 0 {
		text += fmt.Sprintf(startsFormat, r.Starts.SHA256, r.Starts.Count)
	}
	return text
}

func ParseHeader(text string) (Header, error) {
	h, err := scanHeader(text)
	if err != nil {
		return Header{}, fmt.Errorf("%w: %w", errHeader, err)
	}
	if h.Format() != text {
		return Header{}, errHeader
	}
	if err := h.Recipe.Validate(); err != nil {
		return Header{}, err
	}
	return h, nil
}

type headerShape struct {
	softNodes, starts bool
}

var headerShapes = [...]headerShape{{true, true}, {true, false}, {false, true}, {false, false}}

func scanHeader(text string) (Header, error) {
	var err error
	for _, shape := range headerShapes {
		var h Header
		format, fields := shape.layout(&h)
		if _, err = fmt.Sscanf(text, format, fields...); err == nil {
			return h, nil
		}
	}
	return Header{}, err
}

func (s headerShape) layout(h *Header) (string, []any) {
	r := &h.Recipe
	format, fields := headerFormat, []any{
		&r.Seed, &r.Nodes, &r.StartNodes, &r.StartMaxScore, &r.RandomPlies, &r.PlyCap, &r.HashMB, &h.Engine, &h.Bench,
		&h.Evaluation,
	}
	if s.softNodes {
		format, fields = format+softNodesFormat, append(fields, &r.SoftNodes)
	}
	if s.starts {
		format, fields = format+startsFormat, slices.Concat(fields, []any{&r.Starts.SHA256, &r.Starts.Count})
	}
	return format, fields
}
