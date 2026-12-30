package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagcorpus"
)

const (
	corpusFileName  = "corpus.txt.gz"
	releaseFileName = "release.txt"
	drawsFileName   = "draws.txt"
	everyTag        = "all"
)

var (
	errTagCorpusUsage = errors.New("usage: training tag-corpus -out <new dir> -version <x.y.z> [-real 0] " +
		"[-tags all|<tag,...>] [-corpus <corpus.txt.gz>] [-versions <versions.txt>] <games dir>")
	errUnknownTag  = errors.New("no such tag")
	errNoRelease   = errors.New("the versions file has no entry")
	errReleasedBit = errors.New("a released bit is not that tag in the table")
)

type tagCorpusOptions struct {
	dir, out, version string
	real              int
	tags              positiontypes.Set
	corpus            []string
	previous          []positiontypes.ReleasedTag
}

func drawTagCorpus(args []string, _, stderr io.Writer) error {
	o, err := parseTagCorpusOptions(args, stderr)
	if err != nil {
		return err
	}
	text, err := os.ReadFile(filepath.Join(o.dir, headerName))
	if err != nil {
		return err
	}
	header, err := readHeader(o.dir)
	if err != nil {
		return err
	}
	chooser := tagcorpus.NewChooser(o.real, o.tags, o.corpus)
	if err := chooseFromTrain(o.dir, &header.Recipe, chooser); err != nil {
		return err
	}
	return o.write(chooser, sha256Text(text))
}

func parseTagCorpusOptions(args []string, stderr io.Writer) (*tagCorpusOptions, error) {
	flags := flag.NewFlagSet("training tag-corpus", flag.ContinueOnError)
	flags.SetOutput(stderr)
	o := &tagCorpusOptions{}
	flags.StringVar(&o.out, "out", "", "new directory for the corpus, its release entry and its draws")
	flags.StringVar(&o.version, "version", "", "the version the corpus is for")
	flags.IntVar(&o.real, "real", 0, "positions to draw from the whole training set")
	tags := flags.String("tags", everyTag, "the tags to draw members and non-members of")
	corpus := flags.String("corpus", "", "the corpus to append to")
	versions := flags.String("versions", "", "the versions file, for the tags not drawn now")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}
	if o.out == "" || o.version == "" || o.real < 0 || flags.NArg() != 1 {
		return nil, errTagCorpusUsage
	}
	o.dir = flags.Arg(0)
	return o, errors.Join(refuseExisting(o.out), o.parseTags(*tags), o.readCorpus(*corpus), o.readVersions(*versions))
}

func refuseExisting(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%s: %w", path, os.ErrExist)
	}
	return nil
}

func (o *tagCorpusOptions) parseTags(text string) error {
	if text == everyTag {
		o.tags = 1<<positiontypes.NumTags - 1
		return nil
	}
	for name := range strings.SplitSeq(text, ",") {
		t, ok := positiontypes.TagNamed(name)
		if !ok {
			return fmt.Errorf("%w: %q", errUnknownTag, name)
		}
		o.tags |= 1 << t
	}
	return nil
}

func (o *tagCorpusOptions) readCorpus(path string) error {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	o.corpus, err = positiontypes.ReadCorpus(bytes.NewReader(data))
	return err
}

func (o *tagCorpusOptions) readVersions(path string) error {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	releases, err := positiontypes.ParseReleases(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if len(releases) == 0 {
		return fmt.Errorf("%s: %w", path, errNoRelease)
	}
	o.previous = releases[len(releases)-1].Tags
	return checkReleasedBits(o.previous)
}

func checkReleasedBits(tags []positiontypes.ReleasedTag) error {
	for _, released := range tags {
		if t, ok := positiontypes.TagNamed(released.Name); !ok || int(t) != released.Bit {
			return fmt.Errorf("%w: bit %d %s", errReleasedBit, released.Bit, released.Name)
		}
	}
	return nil
}

func chooseFromTrain(dir string, r *selfplay.Recipe, chooser *tagcorpus.Chooser) error {
	selector, err := selectorFor(dir, r, netdata.Train)
	if err != nil {
		return err
	}
	var tagger positiontypes.Tagger
	record := uint64(0)
	return eachChunk(dir, r, func(games []selfplay.Game) error {
		for i := range games {
			selector.Select(&games[i], func(rec *netdata.Record) {
				chooser.Add(record, tagger.Of(rec.Position), rec.Position)
				record++
			})
		}
		return nil
	})
}

func (o *tagCorpusOptions) write(chooser *tagcorpus.Chooser, source string) error {
	corpus, release, err := chooser.Release(o.version, source, o.previous)
	if err != nil {
		return err
	}
	var packed bytes.Buffer
	if err := positiontypes.WriteCorpus(&packed, corpus); err != nil {
		return err
	}
	if err := os.Mkdir(o.out, directoryMode); err != nil {
		return err
	}
	return errors.Join(
		writeFile(filepath.Join(o.out, corpusFileName), packed.Bytes()),
		writeFile(filepath.Join(o.out, releaseFileName), []byte(release.Format())),
		writeFile(filepath.Join(o.out, drawsFileName), []byte(drawsText(chooser, len(o.corpus), len(corpus)))),
	)
}

func drawsText(chooser *tagcorpus.Chooser, before, after int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "corpus lines %d, then %d\n%-30s %12s %12s\n", before, after, "tag", "members", "non-members")
	for t := range positiontypes.NumTags {
		members, others := chooser.Seen(t)
		fmt.Fprintf(&b, "%-30s %12d %12d\n", t, members, others)
	}
	return b.String()
}
