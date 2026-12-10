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
	BlockFile       = "block.txt"
	idleState       = "idle"
	unwatchedState  = "unwatched"
	classSeparator  = "; "
	labelSeparator  = ": "
	samplePrefix    = "sample "
	exitPrefix      = "fastchess exit "
	timeLayout      = "2006-01-02T15:04:05Z"
	sampleInterval  = 60 * time.Second
	maxSamplingGap  = 3 * sampleInterval
	replayThisBlock = "; replay this block"
	missingSamples  = BlockFile + " has no sample of the machine during the block" + replayThisBlock
	missingEndCheck = BlockFile + " has no end check" + replayThisBlock
	samplingStopped = "sampling stopped: nothing was recorded from %s to %s, more than %v apart," +
		" so the machine was not watched" + replayThisBlock
	ownStoneLeft = "the run's own Stone (%s) was still running %s: did Stone not exit on quit?" +
		" Replay this block, and if it happens again, fix Stone"
	ownAnchorLeft = "the block's own anchor (%s) was still running %s: it did not exit on quit" + replayThisBlock
	nothingListed = "no processes were listed, first %s, in %d of %d checks and samples: the machine could not" +
		" be watched" + replayThisBlock
	otherEnginesRan = "other engines ran (%s), first %s, in %d of %d checks and samples:" +
		" the machine was not idle" + replayThisBlock
	toolsRan = "tools ran (%s), first %s, in %d of %d checks and samples;" +
		" read the block's games for time losses and slow moves before publishing"
)

type watchClass uint8

const (
	ownStone watchClass = iota
	ownAnchor
	otherEngines
	otherTools
	numWatchClasses
)

var watchClasses = map[string]watchClass{
	"stone": ownStone, "anchor": ownAnchor, "engines": otherEngines, "tools": otherTools,
}

var checkLines = [...]struct {
	prefix string
	when   string
	ends   bool
}{
	{"at start: ", "at the start check", false},
	{"at end: ", "at the end check", true},
}

var timePrefixes = [...]string{"start ", "end "}

var (
	errWatch      = errors.New("bad " + BlockFile)
	errWatchLine  = errors.New(`want "start", "at start:", "sample <time>:", "end", "at end:" or "fastchess exit"`)
	errWatchState = errors.New(`want "idle", "unwatched", or "stone", "anchor", "engines" or "tools",` +
		` then ": " and the names, joined by "; "`)
	errWatchTime = errors.New("want the time in UTC, as " + timeLayout)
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
	times     []time.Time
	sightings [numWatchClasses]sighting
	unwatched sighting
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
	for _, prefix := range timePrefixes {
		if stamp, ok := strings.CutPrefix(text, prefix); ok {
			return w.addTime(stamp)
		}
	}
	if strings.HasPrefix(text, exitPrefix) {
		return nil
	}
	return errWatchLine
}

func (w *watch) addTime(stamp string) error {
	t, err := time.Parse(timeLayout, stamp)
	if err != nil {
		return fmt.Errorf("%q: %w", stamp, errWatchTime)
	}
	w.times = append(w.times, t)
	return nil
}

func (w *watch) addSample(rest string) error {
	stamp, state, ok := strings.Cut(rest, labelSeparator)
	if !ok {
		return errWatchLine
	}
	if err := w.addTime(stamp); err != nil {
		return err
	}
	w.samples++
	return w.observe("in the sample at "+stamp, state)
}

func (w *watch) observe(when, state string) error {
	w.looks++
	if state == idleState {
		return nil
	}
	if state == unwatchedState {
		w.unwatched.see(when, nil)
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
	for _, rule := range [...]func(*watch) string{
		noSample, noEndCheck, samplingGap, processesUnlisted, ownStoneLeftRunning, ownAnchorLeftRunning,
		otherEnginesRunning,
	} {
		if problem := rule(w); problem != "" {
			out = append(out, problem)
		}
	}
	return out
}

func noSample(w *watch) string {
	if w.samples > 0 {
		return ""
	}
	return missingSamples
}

func noEndCheck(w *watch) string {
	if w.ended {
		return ""
	}
	return missingEndCheck
}

func samplingGap(w *watch) string {
	for i := 1; i < len(w.times); i++ {
		if w.times[i].Sub(w.times[i-1]) > maxSamplingGap {
			return fmt.Sprintf(samplingStopped, w.times[i-1].Format(timeLayout), w.times[i].Format(timeLayout),
				maxSamplingGap)
		}
	}
	return ""
}

func processesUnlisted(w *watch) string {
	if w.unwatched.count == 0 {
		return ""
	}
	return fmt.Sprintf(nothingListed, w.unwatched.first, w.unwatched.count, w.looks)
}

func ownStoneLeftRunning(w *watch) string {
	return w.sightings[ownStone].describe(ownStoneLeft)
}

func ownAnchorLeftRunning(w *watch) string {
	return w.sightings[ownAnchor].describe(ownAnchorLeft)
}

func (s *sighting) describe(format string) string {
	if s.count == 0 {
		return ""
	}
	return fmt.Sprintf(format, strings.Join(s.names, " "), s.first)
}

func otherEnginesRunning(w *watch) string {
	return w.sightings[otherEngines].tally(otherEnginesRan, w.looks)
}

func (s *sighting) tally(format string, looks int) string {
	if s.count == 0 {
		return ""
	}
	return fmt.Sprintf(format, strings.Join(s.names, " "), s.first, s.count, looks)
}

func (w *watch) reviews() []string {
	if review := w.sightings[otherTools].tally(toolsRan, w.looks); review != "" {
		return []string{review}
	}
	return nil
}
