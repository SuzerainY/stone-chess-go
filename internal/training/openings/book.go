package openings

import (
	"fmt"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const roundDrafts = 10_000

var lineLengths = []int{8, 10, 12}

type Recipe struct {
	Seed           uint64
	Margin         int
	FirstPlyNodes  uint64
	FirstPlyWindow int
}

type Tally [numVerdicts]int

type draft struct {
	line    Line
	verdict Verdict
}

type book struct {
	lines []Line
	ends  map[string]bool
	tally Tally
}

func Make(r Recipe, lines, workers int, progress func(Tally) error) ([]Line, error) {
	b := book{ends: make(map[string]bool, lines)}
	opening := scoreFirstPlies(r, workers)
	for number := uint64(0); len(b.lines) < lines; {
		drafts := draftRound(r, &opening, number, min(lines-len(b.lines), roundDrafts), workers)
		for i := range drafts {
			b.add(&drafts[i])
		}
		number += uint64(len(drafts))
		if err := progress(b.tally); err != nil {
			return nil, fmt.Errorf("report progress: %w", err)
		}
	}
	return b.lines, nil
}

func draftRound(r Recipe, opening *firstPlies, first uint64, count, workers int) []draft {
	drafts := make([]draft, count)
	shareOut(workers, count, draftHashMB, func(a *analyst, job int) {
		drafts[job] = a.draft(r, opening, first+uint64(job))
	})
	return drafts
}

func (a *analyst) draft(r Recipe, opening *firstPlies, number uint64) draft {
	source := chess.NumberedSplitMix(r.Seed, number)
	p := board.StartPosition()
	moves := make([]chess.Move, drawFrom(&source, lineLengths))
	for i := range moves {
		m, ok := a.nextMove(&p, r.Margin, opening, moves[:i], &source)
		if !ok {
			return draft{verdict: GameOver}
		}
		moves[i] = m
		p.Make(m)
	}
	verdict, _ := a.judge(&p)
	return draft{line: newLine(moves), verdict: verdict}
}

func (a *analyst) nextMove(
	p *board.Position, margin int, opening *firstPlies, played []chess.Move, source *chess.SplitMix,
) (chess.Move, bool) {
	if len(played) < weightedPlies {
		choices := opening.choices(played)
		return choices.draw(source), true
	}
	sound := a.soundMoves(p, margin)
	if len(sound) == 0 {
		return 0, false
	}
	return drawFrom(source, sound), true
}

func (b *book) add(d *draft) {
	verdict := d.verdict
	if verdict == Accepted && b.ends[d.line.EPD] {
		verdict = Repeated
	}
	b.tally[verdict]++
	if verdict == Accepted {
		b.ends[d.line.EPD] = true
		b.lines = append(b.lines, d.line)
	}
}
