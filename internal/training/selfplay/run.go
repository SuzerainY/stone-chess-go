package selfplay

import (
	"sync"
	"sync/atomic"
)

func PlayChunk(r *Recipe, starts []Start, chunk uint64, workers int) []Game {
	return playGames(r, starts, chunk*GamesPerChunk, GamesPerChunk, workers)
}

func playGames(r *Recipe, starts []Start, first uint64, count, workers int) []Game {
	games := make([]Game, count)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			pl := newPlayer(r.HashMB)
			for job := int(next.Add(1)) - 1; job < count; job = int(next.Add(1)) - 1 {
				games[job] = pl.play(r, starts, first+uint64(job))
			}
		})
	}
	wg.Wait()
	return games
}
