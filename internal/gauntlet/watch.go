package gauntlet

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	BlockFile        = "block.txt"
	idleState        = "idle"
	classSeparator   = "; "
	labelSeparator   = ": "
	samplePrefix     = "sample "
	sampleTimeLayout = "2006-01-02T15:04:05Z"
)

type watchClass uint8

const (
	ownStone watchClass = iota
	otherEngines
	otherTools
	numWatchClasses
)

var watchClasses = map[string]watchClass{"stone": ownStone, "engines": otherEngines, "tools": otherTools}

var checkLines = [...]struct {
	prefix string
	when   string
	ends   bool
}{
	{"at start: ", "at the start check", false},
	{"at end: ", "at the end check", true},
}

var recordPrefixes = [...]string{"start ", "end ", "fastchess exit "}

var (
	errWatch      = errors.New("bad " + BlockFile)
	errWatchLine  = errors.New(`want "start", "at start:", "sample <time>:", "end", "at end:" or "fastchess exit"`)
	errWatchState = errors.New(`want "idle", or "stone", "engines" or "tools", then ": " and the names, joined by "; "`)
	errSampleTime = errors.New("want the sample time in UTC, as " + sampleTimeLayout)
)

type sighting struct {
	count int
	first string
	names []string
}

type watch struct {
	samples   int
	looks     int
	ended     bool
	sightings [numWatchClasses]sighting
}

func readWatchFile(path string) (watch, error) {
	f, err := os.Open(path)
	if err != nil {
		return watch{}, err
	}
	w, readErr := parseWatch(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return watch{}, fmt.Errorf("%s: %w", path, err)
	}
	return w, nil
}

func parseWatch(r io.Reader) (watch, error) {
	var w watch
	s := bufio.NewScanner(r)
	for line := 1; s.Scan(); line++ {
		if err := w.add(s.Text()); err != nil {
			return watch{}, fmt.Errorf("%w: line %d: %w", errWatch, line, err)
		}
	}
	if err := s.Err(); err != nil {
		return watch{}, fmt.Errorf("%w: %w", errWatch, err)
	}
	return w, nil
}

func (w *watch) add(text string) error {
	for _, c := range checkLines {
		if state, ok := strings.CutPrefix(text, c.prefix); ok {
			w.ended = w.ended || c.ends
			return w.observe(c.when, state)
		}
	}
	if rest, ok := strings.CutPrefix(text, samplePrefix); ok {
		return w.addSample(rest)
	}
	if slices.ContainsFunc(recordPrefixes[:], func(p string) bool { return strings.HasPrefix(text, p) }) {
		return nil
	}
	return errWatchLine
}

func (w *watch) addSample(rest string) error {
	stamp, state, ok := strings.Cut(rest, labelSeparator)
	if !ok {
		return errWatchLine
	}
	if _, err := time.Parse(sampleTimeLayout, stamp); err != nil {
		return fmt.Errorf("%q: %w", stamp, errSampleTime)
	}
	w.samples++
	return w.observe("in the sample at "+stamp, state)
}

func (w *watch) observe(when, state string) error {
	w.looks++
	if state == idleState {
		return nil
	}
	var seen [numWatchClasses]bool
	for part := range strings.SplitSeq(state, classSeparator) {
		label, names, ok := strings.Cut(part, labelSeparator)
		class, known := watchClasses[label]
		fields := strings.Fields(names)
		if !ok || !known || len(fields) == 0 || seen[class] {
			return fmt.Errorf("%q: %w", part, errWatchState)
		}
		seen[class] = true
		w.sightings[class].see(when, fields)
	}
	return nil
}

func (s *sighting) see(when string, names []string) {
	if s.count == 0 {
		s.first = when
	}
	s.count++
	for _, name := range names {
		if !slices.Contains(s.names, name) {
			s.names = append(s.names, name)
		}
	}
}

func (w *watch) problems() []string {
	var out []string
	if w.samples == 0 {
		out = append(out, BlockFile+" has no sample of the machine during the block; replay this block")
	}
	if !w.ended {
		out = append(out, BlockFile+" has no end check; replay this block")
	}
	if s := w.sightings[ownStone]; s.count > 0 {
		out = append(out, fmt.Sprintf("the run's own Stone (%s) was still running %s: did Stone not exit on"+
			" quit? Replay this block, and if it happens again, fix Stone", strings.Join(s.names, " "), s.first))
	}
	if s := w.sightings[otherEngines]; s.count > 0 {
		out = append(out, fmt.Sprintf("other engines ran (%s), first %s, in %d of %d checks and samples:"+
			" the machine was not idle; replay this block", strings.Join(s.names, " "), s.first, s.count, w.looks))
	}
	return out
}

func (w *watch) reviews() []string {
	s := w.sightings[otherTools]
	if s.count == 0 {
		return nil
	}
	return []string{fmt.Sprintf("tools ran (%s), first %s, in %d of %d checks and samples; read the block's"+
		" games for time losses and slow moves before publishing", strings.Join(s.names, " "), s.first, s.count,
		w.looks)}
}
