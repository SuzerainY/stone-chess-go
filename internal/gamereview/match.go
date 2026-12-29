package gamereview

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	whiteTag    = "White"
	blackTag    = "Black"
	bookComment = "book"
)

var (
	errPlayers  = errors.New("the White and Black tags must name two different players")
	errLateBook = errors.New("book move after the book ended")
)

var playerTags = [chess.NumColors]string{chess.White: whiteTag, chess.Black: blackTag}

var matchTags = []string{whiteTag, blackTag, resultTag}

func Match(ctx context.Context, paths []string, o *Oracle, out string) (int, error) {
	reviews, err := loadMatch(paths)
	if err != nil {
		return 0, err
	}
	if err := os.Mkdir(out, dirPerm); err != nil {
		return 0, fmt.Errorf("output directory: %w", withoutPath(err))
	}
	if err := runJobs(ctx, o, reviews, passAndProfileRecheck); err != nil {
		return 0, errors.Join(err, removeEmpty(out))
	}
	for _, t := range matchTables(reviews) {
		if err := t.write(out); err != nil {
			return 0, err
		}
	}
	return len(reviews), nil
}

func loadMatch(paths []string) ([]review, error) {
	files, err := pgnFiles(paths)
	if err != nil {
		return nil, err
	}
	var reviews []review
	for i, path := range files {
		games, err := readGames(path)
		if err != nil {
			return nil, fmt.Errorf("file %d: %w", i+1, err)
		}
		for j := range games {
			id := strconv.Itoa(i+1) + "." + strconv.Itoa(j+1)
			r, err := matchReview(&games[j], id)
			if err != nil {
				return nil, fmt.Errorf("game %s: %w", id, err)
			}
			reviews = append(reviews, r)
		}
	}
	if len(reviews) == 0 {
		return nil, ErrNoGames
	}
	return reviews, nil
}

func matchReview(g *notation.Game, id string) (review, error) {
	if err := checkPlayers(g.Tags); err != nil {
		return review{}, err
	}
	o, err := parseOutcome(g.Tags[resultTag])
	if err != nil {
		return review{}, err
	}
	book, err := bookPlies(g.Plies)
	if err != nil {
		return review{}, err
	}
	played, err := replayPlies(g, [chess.NumColors]time.Duration{}, (*replay).playUntimed)
	if err != nil {
		return review{}, err
	}
	state, err := finalStateOf(&played)
	if err != nil {
		return review{}, err
	}
	return review{id: id, tags: g.Tags, outcome: o, state: state, bookPlies: book, replay: played}, nil
}

func checkPlayers(tags map[string]string) error {
	for _, name := range matchTags {
		if _, ok := tags[name]; !ok {
			return fmt.Errorf("%w %s", errMissingTag, name)
		}
	}
	if tags[whiteTag] == "" || tags[whiteTag] == tags[blackTag] {
		return fmt.Errorf("%w: %q and %q", errPlayers, tags[whiteTag], tags[blackTag])
	}
	return nil
}

func bookPlies(plies []notation.Ply) (int, error) {
	book := slices.IndexFunc(plies, func(p notation.Ply) bool { return !isBook(&p) })
	if book < 0 {
		return len(plies), nil
	}
	if late := slices.IndexFunc(plies[book:], func(p notation.Ply) bool { return isBook(&p) }); late >= 0 {
		return 0, fmt.Errorf("ply %d: %w", book+late+1, errLateBook)
	}
	return book, nil
}

func isBook(p *notation.Ply) bool {
	return slices.Contains(p.Comments, bookComment)
}

func passAndProfileRecheck(ctx context.Context, e *uciclient.Engine, o *Oracle, r *review) error {
	if err := analyseGame(ctx, e, o, r); err != nil {
		return err
	}
	r.lossRechecks = map[int]lossRecheck{}
	for _, m := range profileTargets(r) {
		rc, err := recheckLoss(ctx, e, o, r, m)
		if err != nil {
			return fmt.Errorf("recheck ply %d: %w", m.number, err)
		}
		r.lossRechecks[m.number] = rc
	}
	return nil
}

func (r *review) player(c chess.Color) string {
	return r.tags[playerTags[c]]
}

func (r *review) reviewedMoves() []move {
	return r.moves[r.bookPlies:]
}
