package gamereview

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

const dirPerm = 0o755

func Scan(sel Selection, out string) (int, error) {
	reviews, err := selectReviews(sel)
	if err != nil {
		return 0, err
	}
	if err := os.Mkdir(out, dirPerm); err != nil {
		return 0, fmt.Errorf("output directory: %w", withoutPath(err))
	}
	if err := writeTables(out, reviews, &scanLayout); err != nil {
		return 0, err
	}
	return len(reviews), nil
}

func writeTables(out string, reviews []review, l *layout) error {
	for _, t := range tables(reviews, l) {
		if err := t.write(out); err != nil {
			return err
		}
	}
	return nil
}

func selectReviews(sel Selection) ([]review, error) {
	sources, err := load(sel.Paths)
	if err != nil {
		return nil, err
	}
	var reviews []review
	seen := map[string]bool{}
	for i := range sources {
		r, chosen, err := reviewChosen(sel, &sources[i])
		switch {
		case err != nil:
			return nil, err
		case !chosen:
			continue
		case seen[r.id]:
			return nil, fmt.Errorf("game %s: %w", r.id, ErrDuplicate)
		}
		seen[r.id] = true
		reviews = append(reviews, r)
	}
	if err := checkSelected(sel, len(reviews)); err != nil {
		return nil, err
	}
	slices.SortFunc(reviews, func(a, b review) int {
		return cmp.Or(a.start.Compare(b.start), cmp.Compare(a.id, b.id))
	})
	fillRatingsAfter(reviews)
	return reviews, nil
}

func reviewChosen(sel Selection, s *source) (review, bool, error) {
	if err := checkTags(s.game.Tags); err != nil {
		return review{}, false, fmt.Errorf("%s: %w", s.label, err)
	}
	start, err := parseStart(s.game.Tags)
	if err != nil {
		return review{}, false, fmt.Errorf("%s: %w", s.label, err)
	}
	if !sel.chosen(s.game.Tags[gameIDTag], start) {
		return review{}, false, nil
	}
	r, err := newReview(s)
	return r, err == nil, err
}

func checkSelected(sel Selection, n int) error {
	switch {
	case n > 0:
		return nil
	case sel.Game != "":
		return fmt.Errorf("game %s: %w", sel.Game, ErrGameMissing)
	default:
		return ErrNoGames
	}
}

func tables(reviews []review, l *layout) []table {
	flags := reviewFlags(reviews, l.checks)
	return []table{
		gamesTable(reviews, l.games), movesTable(reviews, l.moves), flagsTable(flags),
		summaryTable(reviews, flags, l.summary),
	}
}
