package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/depthgain"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
)

const labelBuffer = 1 << 20

var (
	errDepthGainUsage = errors.New(
		"usage: training depth-gain -shallow <file> -deep <file> -chosen <new file> <games dir>")
	errGameSums     = errors.New("the games differ from their " + sumsName)
	errChosenExists = errors.New("-chosen names a file that exists")
)

type depthGainOptions struct {
	dir, shallow, deep, chosen string
}

type hashedFile struct {
	path   string
	file   *os.File
	hash   hash.Hash
	reader *bufio.Reader
}

type depthGainRun struct {
	selector *netdata.Selector
	aligner  *depthgain.Aligner
	tagger   positiontypes.Tagger
	sink     func(*depthgain.Position)
	sums     bytes.Buffer
	err      error
}

func measureDepthGain(args []string, stdout, stderr io.Writer) error {
	o, err := parseDepthGainOptions(args, stderr)
	if err != nil {
		return err
	}
	types, err := typesHead()
	if err != nil {
		return err
	}
	tally := depthgain.NewTally()
	head, err := pairLabels(&labelRun{name: "depth-gain", types: types, options: o, sink: tally.Add})
	if err != nil {
		return err
	}
	report := tally.Analyse()
	var chosen strings.Builder
	if err := report.WriteChosen(&chosen, types); err != nil {
		return err
	}
	if err := writeNewFile(o.chosen, chosen.String()); err != nil {
		return err
	}
	return report.Write(stdout, head)
}

func parseDepthGainOptions(args []string, stderr io.Writer) (*depthGainOptions, error) {
	flags := flag.NewFlagSet("training depth-gain", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var o depthGainOptions
	flags.StringVar(&o.shallow, "shallow", "", "the run's own labels, as training relabel copies them")
	flags.StringVar(&o.deep, "deep", "", "the same positions with deeper labels, from training relabel")
	flags.StringVar(&o.chosen, "chosen", "", "new file for the chosen types")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() != 1 || o.shallow == "" || o.deep == "" || o.chosen == "" {
		return nil, errDepthGainUsage
	}
	o.dir = flags.Arg(0)
	if err := checkAbsent(o.chosen); err != nil {
		return nil, err
	}
	return &o, nil
}

func checkAbsent(path string) error {
	_, err := os.Stat(path)
	if err == nil {
		return fmt.Errorf("%w: %s", errChosenExists, path)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

type labelRun struct {
	name, types string
	options     *depthGainOptions
	sink        func(*depthgain.Position)
}

func pairLabels(l *labelRun) (string, error) {
	shallow, err := openHashed(l.options.shallow)
	if err != nil {
		return "", err
	}
	deep, err := openHashed(l.options.deep)
	if err != nil {
		return "", errors.Join(err, shallow.file.Close())
	}
	head, err := measureLabels(l, shallow, deep)
	return head, errors.Join(err, shallow.file.Close(), deep.file.Close())
}

func openHashed(path string) (*hashedFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	return &hashedFile{path: path, file: f, hash: h, reader: bufio.NewReaderSize(io.TeeReader(f, h), labelBuffer)}, nil
}

func typesHead() (string, error) {
	fingerprint, err := positiontypes.Fingerprint()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("position types %s %s\n", positiontypes.Version, fingerprint), nil
}

func measureLabels(l *labelRun, shallow, deep *hashedFile) (string, error) {
	dir := l.options.dir
	header, err := readHeader(dir)
	if err != nil {
		return "", err
	}
	selector, err := netdata.NewSelector(&header.Recipe)
	if err != nil {
		return "", fmt.Errorf("%s: %w", dir, err)
	}
	aligner, err := depthgain.NewAligner(shallow.reader, deep.reader)
	if err != nil {
		return "", err
	}
	run := &depthGainRun{selector: selector, aligner: aligner, sink: l.sink}
	if err := run.replay(dir, &header.Recipe); err != nil {
		return "", err
	}
	if err := errors.Join(checkGameSums(dir, run.sums.Bytes()), aligner.Done()); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s, training %s\n%sgames %x %s\nshallow %x %s\ndeep %x %s\n"+
		"positions %d paired, %d left out by the relabel\n", l.name, version.Full(), l.types,
		sha256.Sum256(run.sums.Bytes()), sumsName, shallow.hash.Sum(nil), shallow.path, deep.hash.Sum(nil), deep.path,
		aligner.Kept, aligner.LeftOut), nil
}

func checkGameSums(dir string, sums []byte) error {
	recorded, err := os.ReadFile(filepath.Join(dir, sumsName))
	if err != nil {
		return err
	}
	if !bytes.Equal(recorded, sums) {
		return fmt.Errorf("%w: %s", errGameSums, dir)
	}
	return nil
}

func (r *depthGainRun) replay(dir string, recipe *selfplay.Recipe) error {
	header, err := os.ReadFile(filepath.Join(dir, headerName))
	if err != nil {
		return err
	}
	fmt.Fprintf(&r.sums, "%x  %s\n", sha256.Sum256(header), headerName)
	if !chunkExists(dir, 0) {
		return errNoGames
	}
	for chunk := uint64(0); chunkExists(dir, chunk); chunk++ {
		if err := r.replayChunk(dir, recipe, chunk); err != nil {
			return err
		}
	}
	return nil
}

func (r *depthGainRun) replayChunk(dir string, recipe *selfplay.Recipe, chunk uint64) error {
	path := chunkPath(dir, chunk)
	packed, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read chunk %d: %w", chunk, err)
	}
	fmt.Fprintf(&r.sums, "%x  %s\n", sha256.Sum256(packed), filepath.Base(path))
	games, err := unpackChunk(packed, recipe, chunk)
	if err != nil {
		return err
	}
	for i := range games {
		r.selector.Select(&games[i], func(rec *netdata.Record) { r.add(&games[i], rec) })
	}
	if r.err != nil {
		return fmt.Errorf("chunk %d: %w", chunk, r.err)
	}
	return nil
}

func (r *depthGainRun) add(g *selfplay.Game, rec *netdata.Record) {
	if r.err != nil {
		return
	}
	board := netdata.BulletBoardOf(rec)
	labels, kept, err := r.aligner.Pair(&board)
	r.err = err
	if !kept {
		return
	}
	r.sink(&depthgain.Position{
		Game:   g.Number,
		Tags:   r.tagger.Of(rec.Position),
		Labels: labels,
		Swing:  depthgain.Swing(rec.Label.Score, g.Labels[rec.Ply+1-g.Prefix():]),
	})
}
