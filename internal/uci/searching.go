package uci

import (
	"strconv"
	"strings"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

const (
	nullMove        = "0000"
	millisPerSecond = 1000
)

type searchRun struct {
	start  time.Time
	done   chan struct{}
	halt   chan struct{}
	halted bool
}

func (e *Engine) goCommand(args []string) {
	arrival := e.now()
	if len(args) > 0 && args[0] == perftToken {
		e.finishSearch()
		e.perft(args[1:])
		return
	}
	e.finishSearch()
	req, err := parseGo(args, e.pos.Side())
	if err != nil {
		e.send("info string go rejected: " + err.Error())
		return
	}
	req.limits.Time.Overhead, req.limits.Time.Start = e.overhead, arrival
	e.startSearch(&req)
}

func (e *Engine) startSearch(req *goRequest) {
	run := &searchRun{start: req.limits.Time.Start, done: make(chan struct{}), halt: make(chan struct{})}
	e.running = run
	e.searcher.ClearStop()
	pos, limits, infinite := e.pos, req.limits, req.infinite
	go func() {
		defer close(run.done)
		result := e.searcher.Search(&pos, &limits)
		if infinite {
			<-run.halt
		}
		e.send("bestmove " + moveText(result.Best))
	}()
}

func (e *Engine) stopSearch() {
	if e.running == nil || e.running.halted {
		return
	}
	e.searcher.Stop()
	close(e.running.halt)
	e.running.halted = true
}

func (e *Engine) finishSearch() {
	if e.running == nil {
		return
	}
	e.stopSearch()
	<-e.running.done
	e.running = nil
}

func (e *Engine) report(info search.Info) {
	ms := e.now().Sub(e.running.start).Milliseconds()
	fields := []string{
		"info depth", strconv.Itoa(info.Depth),
		"score", scoreText(info.Score),
		"nodes", strconv.FormatUint(info.Nodes, 10),
		"nps", strconv.FormatUint(info.Nodes*millisPerSecond/uint64(max(ms, 1)), 10),
		"time", strconv.FormatInt(ms, 10),
	}
	if len(info.PV) > 0 {
		fields = append(fields, "pv", pvText(info.PV))
	}
	e.send(strings.Join(fields, " "))
}

func scoreText(score int) string {
	if moves, mate := search.MateIn(score); mate {
		return "mate " + strconv.Itoa(moves)
	}
	return "cp " + strconv.Itoa(score)
}

func pvText(pv []chess.Move) string {
	texts := make([]string, len(pv))
	for i, m := range pv {
		texts[i] = m.String()
	}
	return strings.Join(texts, " ")
}

func moveText(m chess.Move) string {
	if m == 0 {
		return nullMove
	}
	return m.String()
}
