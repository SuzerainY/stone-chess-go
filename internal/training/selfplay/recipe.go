package selfplay

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const (
	MaxNodes       = 10_000_000
	MaxRandomPlies = 40
	MaxPlyCap      = 10_000
	headerFormat   = "seed %d\nnodes %d\nstart-nodes %d\nstart-max-score %d\n" +
		"random-plies %s\nply-cap %d\nhash-mb %d\nengine %s\nbench %d\nevaluation %s\n"
	softNodesFormat = "soft-nodes %d\n"
	startsFormat    = "starts %s %d\n"
	bookFormat      = "book %s %d\n"
	branchFormat    = "branch-rates %d %d\n"
	baseHeaderLines = 10
	MinBookPlies    = 2
	MaxBookPlies    = 4
	bookShare       = 45
	ordinaryShare   = 85
	startKindSalt   = 0x626f6f6b2d6f722d
	randomPliesSalt = 0x72616e646f6d2d70
	sha256Bytes     = 32
	HalfBlock       = 10
)

var (
	ErrNodes       = fmt.Errorf("want 1 to %d nodes", MaxNodes)
	ErrSoftNodes   = errors.New("want no soft node limit, or one of at most the nodes")
	ErrStartScore  = fmt.Errorf("want a start score bound of 0 to %d", search.MateBound-1)
	ErrRandomPlies = fmt.Errorf("want 0 to %d random plies, the fewest first", MaxRandomPlies)
	ErrPlyCap      = fmt.Errorf("want a ply cap above the most random plies and at most %d", MaxPlyCap)
	ErrHash        = fmt.Errorf("want a hash of 1 to %d MB", search.MaxHashMB)
	ErrStarts      = errors.New("want a starts file's lowercase SHA-256 and its count of starts, or neither")
	ErrBook        = errors.New("want a book's lowercase SHA-256 and its count of lines, or neither")
	ErrBookStarts  = errors.New("want a book or a starts file, not both")
	ErrBranchRate  = fmt.Errorf("want branch rates of 0 to %d in %d, and branches only with no starts file and "+
		"a ply cap above %d", MaxBranchRate, RateScale, LastForkPly+BranchPlies)
	errHeader = errors.New("not a header as Format writes it")
)

type Recipe struct {
	Seed          uint64
	Nodes         uint64
	SoftNodes     uint64
	StartNodes    uint64
	StartMaxScore int
	RandomPlies   PlyRange
	PlyCap        int
	HashMB        int
	Starts        StartSet
	Book          StartSet
	BranchRates   [startkinds.NumKinds]int
}

type StartSet struct {
	SHA256 string
	Count  int
}

type Start []chess.Move

func (r *Recipe) Attacking(number uint64) bool {
	return r.Starts.Count > 0 && number/HalfBlock%2 == 1
}

func (r *Recipe) BookStart(number uint64) (int, int, bool) {
	if r.Book.Count == 0 {
		return 0, 0, false
	}
	source := chess.NumberedSplitMix(r.Seed^startKindSalt, number)
	fromBook := source.Below(ordinaryShare) < bookShare
	line := source.Below(r.Book.Count)
	plies := MinBookPlies + source.Below(MaxBookPlies-MinBookPlies+1)
	return line, plies, fromBook
}

func (r *Recipe) OrdinaryPlies(number uint64) int {
	source := chess.NumberedSplitMix(r.Seed^randomPliesSalt, number)
	return r.RandomPlies.Min + source.Below(r.RandomPlies.Max-r.RandomPlies.Min+1)
}

func (r *Recipe) unscoredStart(number uint64) bool {
	_, _, fromBook := r.BookStart(number)
	return fromBook || r.Attacking(number)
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
	if err := r.Starts.validate(ErrStarts); err != nil {
		return err
	}
	if err := r.Book.validate(ErrBook); err != nil {
		return err
	}
	if r.Starts.Count > 0 && r.Book.Count > 0 {
		return ErrBookStarts
	}
	return r.validateBranchRates()
}

var maxBranchRates = [startkinds.NumKinds]int{startkinds.Attacking: MaxBranchRate, startkinds.Locked: MaxBranchRate}

func (r *Recipe) validateBranchRates() error {
	for kind, rate := range r.BranchRates {
		if rate < 0 || rate > maxBranchRates[kind] {
			return fmt.Errorf("%v: %w", r.BranchRates, ErrBranchRate)
		}
	}
	if r.Branching() && (r.Starts.Count > 0 || r.PlyCap <= LastForkPly+BranchPlies) {
		return fmt.Errorf("%v with %d starts and ply cap %d: %w", r.BranchRates, r.Starts.Count, r.PlyCap,
			ErrBranchRate)
	}
	return nil
}

func (r *Recipe) Branching() bool {
	return r.BranchRates != [startkinds.NumKinds]int{}
}

func (s *StartSet) validate(unnamed error) error {
	sum, err := hex.DecodeString(s.SHA256)
	named := err == nil && len(sum) == sha256Bytes && strings.ToLower(s.SHA256) == s.SHA256
	if s.Count < 0 || named != (s.Count > 0) {
		return fmt.Errorf("%q and %d: %w", s.SHA256, s.Count, unnamed)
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
	case r.RandomPlies.Min < 0 || r.RandomPlies.Min > r.RandomPlies.Max || r.RandomPlies.Max > MaxRandomPlies:
		return fmt.Errorf("%v: %w", r.RandomPlies, ErrRandomPlies)
	case r.PlyCap <= r.RandomPlies.Max || r.PlyCap > MaxPlyCap:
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

type optionalLine struct {
	format  string
	present func(*Recipe) bool
	values  func(*Recipe) []any
	targets func(*Recipe) []any
}

var optionalLines = [...]optionalLine{
	{
		softNodesFormat,
		func(r *Recipe) bool { return r.SoftNodes > 0 },
		func(r *Recipe) []any { return []any{r.SoftNodes} },
		func(r *Recipe) []any { return []any{&r.SoftNodes} },
	},
	{
		bookFormat,
		func(r *Recipe) bool { return r.Book.Count != 0 },
		func(r *Recipe) []any { return []any{r.Book.SHA256, r.Book.Count} },
		func(r *Recipe) []any { return []any{&r.Book.SHA256, &r.Book.Count} },
	},
	{
		branchFormat,
		(*Recipe).Branching,
		func(r *Recipe) []any {
			return []any{r.BranchRates[startkinds.Attacking], r.BranchRates[startkinds.Locked]}
		},
		func(r *Recipe) []any {
			return []any{&r.BranchRates[startkinds.Attacking], &r.BranchRates[startkinds.Locked]}
		},
	},
	{
		startsFormat,
		func(r *Recipe) bool { return r.Starts.Count != 0 },
		func(r *Recipe) []any { return []any{r.Starts.SHA256, r.Starts.Count} },
		func(r *Recipe) []any { return []any{&r.Starts.SHA256, &r.Starts.Count} },
	},
}

func (l *optionalLine) keyword() string {
	return l.format[:strings.IndexByte(l.format, ' ')+1]
}

func (h *Header) Format() string {
	r := &h.Recipe
	var b strings.Builder
	fmt.Fprintf(&b, headerFormat, r.Seed, r.Nodes, r.StartNodes, r.StartMaxScore,
		r.RandomPlies.String(), r.PlyCap, r.HashMB, h.Engine, h.Bench, h.Evaluation)
	for i := range optionalLines {
		if l := &optionalLines[i]; l.present(r) {
			fmt.Fprintf(&b, l.format, l.values(r)...)
		}
	}
	return b.String()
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

func scanHeader(text string) (Header, error) {
	var h Header
	r := &h.Recipe
	lines := strings.SplitAfter(text, "\n")
	if len(lines) < baseHeaderLines {
		return Header{}, errHeader
	}
	_, err := fmt.Sscanf(strings.Join(lines[:baseHeaderLines], ""), headerFormat, &r.Seed, &r.Nodes, &r.StartNodes,
		&r.StartMaxScore, &r.RandomPlies, &r.PlyCap, &r.HashMB, &h.Engine, &h.Bench, &h.Evaluation)
	rest := lines[baseHeaderLines:]
	for i := range optionalLines {
		if l := &optionalLines[i]; err == nil && len(rest) > 0 && strings.HasPrefix(rest[0], l.keyword()) {
			_, err = fmt.Sscanf(rest[0], l.format, l.targets(r)...)
			rest = rest[1:]
		}
	}
	return h, err
}
