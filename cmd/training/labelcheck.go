package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/relabel"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/internal/training/startkinds"
)

const (
	labelCheckName = "checks.tsv"
	indexColumn    = "index"
	commentPrefix  = "#"
)

var (
	errLabelCheckUsage = errors.New("usage: training label-check -relabelled <relabel dir> " +
		"(-indices <tsv> | -seed <n> -one-in <n>) -out <new dir> [-workers n] <games dir>")
	errNotThisRelabel    = errors.New("the relabel's summary does not name these games and its limits")
	errNoIndexColumn     = errors.New("the indices file has no index column")
	errIndicesMissing    = errors.New("not every index asked for is a training record of the relabel")
	errDeepNotReproduced = errors.New("a search at the relabel's limits did not give the relabel's score")

	labelCheckColumns = []string{
		"index", "game", "kind", "fork", "ply", "fen", "side", "result", "depth", "score", "nodes", "best",
		"deep-depth", "deep-score", "deep-nodes", "deep-best",
	}
)

type labelCheckOptions struct {
	seed                          uint64
	oneIn, workers                int
	indices, relabelled, out, dir string
}

type relabelLimits struct {
	nodes, softNodes uint64
}

type checkSample struct {
	index, ply, fork int
	number           uint64
	kind             startkinds.Kind
	result           selfplay.Result
	deep             int
}

type labelCheckRun struct {
	o          *labelCheckOptions
	recipe     *selfplay.Recipe
	limits     relabelLimits
	selector   *netdata.Selector
	pair       *relabelPair
	prober     *relabel.Prober
	relabeller *relabel.Relabeller
	chosen     func(index int) bool
	wanted     int
	out        *bufio.Writer
	samples    []checkSample
	probes     []relabel.Probe
	items      []relabel.Item
	selected   int
	checked    int
	err        error
}

func checkLabels(args []string, stdout, stderr io.Writer) error {
	o, err := parseLabelCheckOptions(args, stderr)
	if err != nil {
		return err
	}
	header, err := readHeader(o.dir)
	if err != nil {
		return err
	}
	r, err := newLabelCheckRun(&o, &header)
	if err != nil {
		return err
	}
	summary, written := r.writeTo(o.out)
	if err := errors.Join(written, r.pair.close()); err != nil {
		return err
	}
	if _, err := io.WriteString(stdout, summary); err != nil {
		return fmt.Errorf("write the summary: %w", err)
	}
	return writeFile(filepath.Join(o.out, netDataSummaryName), []byte(header.Format()+summary))
}

func parseLabelCheckOptions(args []string, stderr io.Writer) (labelCheckOptions, error) {
	flags := flag.NewFlagSet("training label-check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var o labelCheckOptions
	flags.StringVar(&o.relabelled, "relabelled", "", "directory a relabel of the run wrote")
	flags.StringVar(&o.indices, "indices", "", "TSV whose index column names the training records to check")
	flags.Uint64Var(&o.seed, "seed", 0, "seed of the sample's draw, without -indices")
	flags.IntVar(&o.oneIn, "one-in", 0, "check about one training record in this many, without -indices")
	flags.StringVar(&o.out, "out", "", "new directory for the checks")
	flags.IntVar(&o.workers, "workers", runtime.NumCPU(), "searches at a time")
	if err := flags.Parse(args); err != nil {
		return labelCheckOptions{}, fmt.Errorf("parse flags: %w", err)
	}
	oneChoice := (o.indices == "") != (o.oneIn == 0)
	if !oneChoice || o.oneIn < 0 || o.relabelled == "" || o.out == "" || flags.NArg() != 1 || o.workers < 1 {
		return labelCheckOptions{}, errLabelCheckUsage
	}
	o.dir = flags.Arg(0)
	return o, nil
}

func newLabelCheckRun(o *labelCheckOptions, header *selfplay.Header) (*labelCheckRun, error) {
	r := &labelCheckRun{o: o, recipe: &header.Recipe}
	selector, err := netdata.NewSelector(&header.Recipe)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.dir, err)
	}
	r.selector = selector
	if err := checkEngine(header); err != nil {
		return nil, err
	}
	if !chunkExists(o.dir, 0) {
		return nil, errNoGames
	}
	if r.limits, err = readRelabelLimits(o.relabelled, header); err != nil {
		return nil, err
	}
	if err := r.makeSearchers(); err != nil {
		return nil, err
	}
	if r.pair, err = openRelabelPair(o.relabelled); err != nil {
		return nil, err
	}
	if err := r.choose(); err != nil {
		return nil, errors.Join(err, r.pair.close())
	}
	return r, nil
}

func readRelabelLimits(dir string, header *selfplay.Header) (relabelLimits, error) {
	content, err := os.ReadFile(filepath.Join(dir, netDataSummaryName))
	if err != nil {
		return relabelLimits{}, fmt.Errorf("read the relabel's summary: %w", err)
	}
	rest, named := strings.CutPrefix(string(content), header.Format())
	var l relabelLimits
	_, err = fmt.Sscanf(rest, "relabelled at nodes %d, soft-nodes %d\n", &l.nodes, &l.softNodes)
	if err != nil || !named {
		return relabelLimits{}, fmt.Errorf("%w: %s", errNotThisRelabel, dir)
	}
	return l, nil
}

func (r *labelCheckRun) makeSearchers() error {
	prober, err := relabel.NewProber(r.recipe, r.o.workers)
	if err != nil {
		return err
	}
	relabeller, err := relabel.New(r.recipe, r.limits.nodes, r.limits.softNodes, r.o.workers)
	if err != nil {
		return err
	}
	r.prober, r.relabeller = prober, relabeller
	return nil
}

func (r *labelCheckRun) choose() error {
	if r.o.indices == "" {
		r.wanted = relabel.SampleCount(r.o.seed, r.pair.records, r.o.oneIn)
		r.chosen = func(index int) bool { return relabel.Sampled(r.o.seed, index, r.o.oneIn) }
		return nil
	}
	set, err := readIndices(r.o.indices)
	if err != nil {
		return err
	}
	r.wanted = len(set)
	r.chosen = func(index int) bool { return set[index] }
	return nil
}

func readIndices(path string) (map[int]bool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the indices: %w", err)
	}
	var lines []string
	for line := range strings.Lines(strings.ReplaceAll(string(content), "\r\n", "\n")) {
		if !strings.HasPrefix(line, commentPrefix) {
			lines = append(lines, strings.TrimSuffix(line, "\n"))
		}
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("%w: %s", errNoIndexColumn, path)
	}
	at := slices.Index(strings.Split(lines[0], "\t"), indexColumn)
	if at < 0 {
		return nil, fmt.Errorf("%w: %s", errNoIndexColumn, path)
	}
	set := make(map[int]bool, len(lines)-1)
	for n, line := range lines[1:] {
		index, err := indexAt(line, at)
		if err != nil {
			return nil, fmt.Errorf("line %d of %s: %w", n+2, path, err)
		}
		set[index] = true
	}
	return set, nil
}

func indexAt(line string, at int) (int, error) {
	fields := strings.Split(line, "\t")
	if at >= len(fields) {
		return 0, fmt.Errorf("%w: %q", errNoIndexColumn, line)
	}
	index, err := strconv.Atoi(fields[at])
	if err != nil || index < 0 {
		return 0, fmt.Errorf("%w: %q", errNoIndexColumn, line)
	}
	return index, nil
}

func (r *labelCheckRun) writeTo(dir string) (string, error) {
	files, err := createSetFiles(dir, []string{labelCheckName})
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

func (r *labelCheckRun) all() error {
	if _, err := fmt.Fprintf(r.out, "# label-check relabelled at nodes %d, soft-nodes %d\n%s\n",
		r.limits.nodes, r.limits.softNodes, strings.Join(labelCheckColumns, "\t")); err != nil {
		return fmt.Errorf("write the checks: %w", err)
	}
	for chunk := uint64(0); chunkExists(r.o.dir, chunk); chunk++ {
		if err := r.chunk(chunk); err != nil {
			return err
		}
	}
	if r.pair.index != r.pair.records || r.selected != r.pair.searched {
		return fmt.Errorf("%w: met %d of its %d records, and selected %d positions where it searched %d",
			errNotTheRelabels, r.pair.index, r.pair.records, r.selected, r.pair.searched)
	}
	if r.checked != r.wanted {
		return fmt.Errorf("%w: found %d of %d", errIndicesMissing, r.checked, r.wanted)
	}
	return nil
}

func (r *labelCheckRun) chunk(chunk uint64) error {
	games, err := readChunk(r.o.dir, r.recipe, chunk)
	if err != nil {
		return err
	}
	r.samples, r.probes, r.items = r.samples[:0], r.probes[:0], r.items[:0]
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
	return r.write(signals, r.relabeller.Results(r.items))
}

func (r *labelCheckRun) take(g *selfplay.Game, rec *netdata.Record) {
	if r.err != nil {
		return
	}
	r.selected++
	b := netdata.BulletBoardOf(rec)
	index, deep, kept, err := r.pair.match(&b)
	r.err = err
	if !kept || !r.chosen(index) {
		return
	}
	r.probes = append(r.probes, relabel.Probe{Position: *rec.Position, Label: rec.Label, Move: g.Moves[rec.Ply]})
	r.items = append(r.items, relabel.ItemOf(rec))
	r.samples = append(r.samples, checkSample{
		index: index, ply: rec.Ply, fork: g.Fork, number: g.Number, kind: g.Kind,
		result: rec.Result, deep: int(deep.Score),
	})
}

func (r *labelCheckRun) write(signals []relabel.Signals, results []search.Result) error {
	for i := range results {
		s, sig, got := &r.samples[i], &signals[i], &results[i]
		if got.Score != s.deep {
			return fmt.Errorf("%w: record %d searched %d, the relabel has %d", errDeepNotReproduced, s.index,
				got.Score, s.deep)
		}
		p := &r.items[i].Position
		fields := []string{
			strconv.Itoa(s.index), strconv.FormatUint(s.number, 10), s.kind.String(), strconv.Itoa(s.fork),
			strconv.Itoa(s.ply), p.FEN(), p.Side().String(), s.result.String(),
			strconv.Itoa(sig.Last.Depth), strconv.Itoa(sig.Last.Score), strconv.FormatUint(sig.Nodes, 10),
			sig.Last.Best.String(), strconv.Itoa(got.Depth), strconv.Itoa(got.Score),
			strconv.FormatUint(got.Nodes, 10), got.Best.String(),
		}
		if _, err := fmt.Fprintln(r.out, strings.Join(fields, "\t")); err != nil {
			return fmt.Errorf("write the checks: %w", err)
		}
		r.checked++
	}
	return nil
}

func (r *labelCheckRun) summary() string {
	return fmt.Sprintf("label-check relabelled at nodes %d, soft-nodes %d\nrelabel records %d\n"+
		"checked %d, every deep score reproduced\n", r.limits.nodes, r.limits.softNodes, r.pair.records, r.checked)
}
