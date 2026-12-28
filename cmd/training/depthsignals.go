package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/relabel"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/internal/training/startkinds"
)

const (
	depthSignalsName = "signals.tsv"
	missingField     = "-"
)

var (
	errDepthSignalsUsage = errors.New("usage: training depth-signals -seed <n> -one-in <n> -relabelled <relabel dir> " +
		"-out <new dir> [-workers n] <games dir>")
	errNotTheRelabels = errors.New("the run's training positions are not the relabel's, in its order")

	depthSignalsColumns = []string{
		"index", "game", "kind", "fork", "ply", "men", "legal", "static", "depth", "score", "best", "nodes",
		"previous-depth", "previous-score", "previous-best", "next-score", "next-cut", "deep-score", "outcome",
	}
)

type depthSignalsOptions struct {
	seed                 uint64
	oneIn, workers       int
	relabelled, out, dir string
}

type nextLabel struct {
	label   selfplay.Label
	present bool
}

type depthSample struct {
	index, ply, fork int
	number           uint64
	kind             startkinds.Kind
	next             nextLabel
	deep             netdata.BulletBoard
}

type depthSignalsCounts struct {
	selected, dropped, sampled, noPrevious, noNext, nextCut int
}

type depthSignalsRun struct {
	o        *depthSignalsOptions
	recipe   *selfplay.Recipe
	selector *netdata.Selector
	pair     *relabelPair
	prober   *relabel.Prober
	out      *bufio.Writer
	samples  []depthSample
	probes   []relabel.Probe
	counts   depthSignalsCounts
	err      error
}

func writeDepthSignals(args []string, stdout, stderr io.Writer) error {
	o, err := parseDepthSignalsOptions(args, stderr)
	if err != nil {
		return err
	}
	header, err := readHeader(o.dir)
	if err != nil {
		return err
	}
	r, err := newDepthSignalsRun(&o, &header)
	if err != nil {
		return err
	}
	summary, written := r.writeTo(o.out)
	if err := errors.Join(written, r.pair.close()); err != nil {
		return err
	}
	text := header.Format() + summary
	if _, err := io.WriteString(stdout, summary); err != nil {
		return fmt.Errorf("write the summary: %w", err)
	}
	return writeFile(filepath.Join(o.out, netDataSummaryName), []byte(text))
}

func parseDepthSignalsOptions(args []string, stderr io.Writer) (depthSignalsOptions, error) {
	flags := flag.NewFlagSet("training depth-signals", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var o depthSignalsOptions
	flags.Uint64Var(&o.seed, "seed", 0, "seed of the sample's draw")
	flags.IntVar(&o.oneIn, "one-in", 0, "draw about one training position in this many")
	flags.StringVar(&o.relabelled, "relabelled", "", "directory a relabel of the run wrote")
	flags.StringVar(&o.out, "out", "", "new directory for the signals")
	flags.IntVar(&o.workers, "workers", runtime.NumCPU(), "searches at a time")
	if err := flags.Parse(args); err != nil {
		return depthSignalsOptions{}, fmt.Errorf("parse flags: %w", err)
	}
	if o.oneIn < 1 || o.relabelled == "" || o.out == "" || flags.NArg() != 1 || o.workers < 1 {
		return depthSignalsOptions{}, errDepthSignalsUsage
	}
	o.dir = flags.Arg(0)
	return o, nil
}

func newDepthSignalsRun(o *depthSignalsOptions, header *selfplay.Header) (*depthSignalsRun, error) {
	selector, err := netdata.NewSelector(&header.Recipe)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.dir, err)
	}
	if err := checkEngine(header); err != nil {
		return nil, err
	}
	if !chunkExists(o.dir, 0) {
		return nil, errNoGames
	}
	prober, err := relabel.NewProber(&header.Recipe, o.workers)
	if err != nil {
		return nil, err
	}
	pair, err := openRelabelPair(o.relabelled)
	if err != nil {
		return nil, err
	}
	return &depthSignalsRun{o: o, recipe: &header.Recipe, selector: selector, pair: pair, prober: prober}, nil
}

func (r *depthSignalsRun) writeTo(dir string) (string, error) {
	files, err := createSetFiles(dir, []string{depthSignalsName})
	if err != nil {
		return "", err
	}
	r.out = files.writers[0]
	if err := r.all(); err != nil {
		return "", errors.Join(err, files.close())
	}
	if err := files.finish(); err != nil {
		return "", err
	}
	return r.summary(), nil
}

func (r *depthSignalsRun) all() error {
	sampled := relabel.SampleCount(r.o.seed, r.pair.records, r.o.oneIn)
	if _, err := fmt.Fprintf(r.out, "# depth-signals seed %d one-in %d records %d sampled %d\n%s\n",
		r.o.seed, r.o.oneIn, r.pair.records, sampled, strings.Join(depthSignalsColumns, "\t")); err != nil {
		return fmt.Errorf("write the signals: %w", err)
	}
	for chunk := uint64(0); chunkExists(r.o.dir, chunk); chunk++ {
		if err := r.chunk(chunk); err != nil {
			return err
		}
	}
	if r.pair.index != r.pair.records || r.counts.selected != r.pair.searched {
		return fmt.Errorf("%w: met %d of its %d records, and selected %d positions where it searched %d",
			errNotTheRelabels, r.pair.index, r.pair.records, r.counts.selected, r.pair.searched)
	}
	return nil
}

func (r *depthSignalsRun) chunk(chunk uint64) error {
	games, err := readChunk(r.o.dir, r.recipe, chunk)
	if err != nil {
		return err
	}
	r.samples, r.probes = r.samples[:0], r.probes[:0]
	for i := range games {
		g := &games[i]
		r.selector.Select(g, func(rec *netdata.Record) { r.take(g, rec) })
	}
	if r.err != nil {
		return r.err
	}
	signals, err := r.prober.Probe(r.probes)
	if err != nil {
		return fmt.Errorf("chunk %d: %w", chunk, err)
	}
	for i := range signals {
		if _, err := fmt.Fprintln(r.out, r.line(&r.samples[i], &signals[i])); err != nil {
			return fmt.Errorf("write the signals: %w", err)
		}
	}
	return nil
}

func (r *depthSignalsRun) take(g *selfplay.Game, rec *netdata.Record) {
	if r.err != nil {
		return
	}
	r.counts.selected++
	b := netdata.BulletBoardOf(rec)
	index, deep, kept, err := r.pair.match(&b)
	r.err = err
	if !kept {
		r.counts.dropped++
		return
	}
	if !relabel.Sampled(r.o.seed, index, r.o.oneIn) {
		return
	}
	r.probes = append(r.probes, relabel.Probe{Position: *rec.Position, Label: rec.Label, Move: g.Moves[rec.Ply]})
	r.samples = append(r.samples, depthSample{
		index: index, ply: rec.Ply, fork: g.Fork, number: g.Number, kind: g.Kind,
		next: nextLabelOf(g, rec.Ply), deep: deep,
	})
}

func nextLabelOf(g *selfplay.Game, ply int) nextLabel {
	if ply+1 == len(g.Moves) {
		return nextLabel{}
	}
	return nextLabel{label: g.Labels[ply+1-g.Prefix()], present: true}
}

func (r *depthSignalsRun) line(s *depthSample, sig *relabel.Signals) string {
	r.counts.sampled++
	previous := [3]string{missingField, missingField, missingField}
	if p := sig.Previous; p.Depth > 0 {
		previous = [3]string{strconv.Itoa(p.Depth), strconv.Itoa(p.Score), p.Best.String()}
	}
	r.counts.noPrevious += indicator(sig.Previous.Depth == 0)
	next := [2]string{missingField, missingField}
	if s.next.present {
		next = [2]string{strconv.Itoa(s.next.label.Score), strconv.Itoa(indicator(s.next.label.Cut))}
	}
	r.counts.noNext += indicator(!s.next.present)
	r.counts.nextCut += indicator(s.next.label.Cut)
	fields := []string{
		strconv.Itoa(s.index), strconv.FormatUint(s.number, 10), s.kind.String(), strconv.Itoa(s.fork),
		strconv.Itoa(s.ply), strconv.Itoa(sig.Men), strconv.Itoa(sig.LegalMoves),
		strconv.Itoa(sig.Static), strconv.Itoa(sig.Last.Depth), strconv.Itoa(sig.Last.Score), sig.Last.Best.String(),
		strconv.FormatUint(sig.Nodes, 10), previous[0], previous[1], previous[2], next[0], next[1],
		strconv.Itoa(int(s.deep.Score)), strconv.Itoa(int(s.deep.Outcome)),
	}
	return strings.Join(fields, "\t")
}

func (r *depthSignalsRun) summary() string {
	c := &r.counts
	return fmt.Sprintf("depth-signals seed %d one-in %d\nrelabel records %d\nselected %d, not in the relabel %d\n"+
		"sampled %d\nno previous depth %d\nno next label %d, next label cut %d\n",
		r.o.seed, r.o.oneIn, r.pair.records, c.selected, c.dropped, c.sampled, c.noPrevious, c.noNext, c.nextCut)
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
