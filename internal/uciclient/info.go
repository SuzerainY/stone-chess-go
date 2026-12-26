package uciclient

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

const (
	maxMultiPV    = 256
	countBits     = 31
	nodesBits     = 64
	timeBits      = 40
	scoreBits     = 32
	wdlValues     = 3
	scoreKindArgs = 2
)

var (
	errMissingValue = errors.New("missing value")
	errScoreKind    = errors.New("score is neither cp nor mate")
	errMultiPV      = fmt.Errorf("multipv outside 1 to %d", maxMultiPV)
)

type Line struct {
	Depth    int
	SelDepth int
	Nodes    uint64
	Time     time.Duration
	Score    Score
	WDL      WDL
	HasWDL   bool
	PV       []string
}

type WDL struct {
	Win, Draw, Loss int
}

type Score struct {
	mate  bool
	value int
}

func (s Score) CP() (int, bool) {
	return s.value, !s.mate
}

func (s Score) Mate() (int, bool) {
	return s.value, s.mate
}

type bound uint8

const (
	exactBound bound = iota
	lowerBound
	upperBound
)

type info struct {
	line    Line
	multiPV int
	bound   bound
	scored  bool
}

type infoField func(in *info, args []string) (int, error)

var infoTable = infoFields()

var scoreKinds = map[string]bool{"cp": false, "mate": true}

var boundWords = map[string]bound{"lowerbound": lowerBound, "upperbound": upperBound}

func infoFields() map[string]infoField {
	return map[string]infoField{
		"depth":          countField(countBits, setDepth),
		"seldepth":       countField(countBits, setSelDepth),
		"nodes":          countField(nodesBits, setNodes),
		"time":           countField(timeBits, setTime),
		"multipv":        multiPVField,
		"score":          scoreField,
		"pv":             pvField,
		"nps":            skipValue,
		"hashfull":       skipValue,
		"tbhits":         skipValue,
		"cpuload":        skipValue,
		"currmove":       skipValue,
		"currmovenumber": skipValue,
		"wdl":            wdlField,
		"string":         restField,
		"refutation":     restField,
		"currline":       restField,
	}
}

func parseInfo(fields []string) (info, error) {
	in := info{multiPV: 1}
	for i := 0; i < len(fields); {
		field, known := infoTable[fields[i]]
		if !known {
			i++
			continue
		}
		used, err := field(&in, fields[i+1:])
		if err != nil {
			return info{}, fmt.Errorf("%w: info %s: %w", ErrProtocol, fields[i], err)
		}
		i += 1 + used
	}
	return in, nil
}

func countField(bits int, set func(*info, uint64)) infoField {
	return func(in *info, args []string) (int, error) {
		if len(args) == 0 {
			return 0, errMissingValue
		}
		n, err := strconv.ParseUint(args[0], 10, bits)
		if err != nil {
			return 0, err
		}
		set(in, n)
		return 1, nil
	}
}

func setDepth(in *info, n uint64) {
	in.line.Depth = int(n)
}

func setSelDepth(in *info, n uint64) {
	in.line.SelDepth = int(n)
}

func setNodes(in *info, n uint64) {
	in.line.Nodes = n
}

func setTime(in *info, n uint64) {
	in.line.Time = time.Duration(n) * time.Millisecond
}

func setMultiPV(in *info, n uint64) {
	in.multiPV = int(n)
}

func multiPVField(in *info, args []string) (int, error) {
	used, err := countField(countBits, setMultiPV)(in, args)
	if err != nil {
		return 0, err
	}
	if in.multiPV < 1 || in.multiPV > maxMultiPV {
		return 0, errMultiPV
	}
	return used, nil
}

func scoreField(in *info, args []string) (int, error) {
	if len(args) < scoreKindArgs {
		return 0, errMissingValue
	}
	mate, ok := scoreKinds[args[0]]
	if !ok {
		return 0, errScoreKind
	}
	value, err := strconv.ParseInt(args[1], 10, scoreBits)
	if err != nil {
		return 0, err
	}
	in.line.Score = Score{mate: mate, value: int(value)}
	in.scored = true
	in.bound = exactBound
	if len(args) > scoreKindArgs {
		if b, ok := boundWords[args[scoreKindArgs]]; ok {
			in.bound = b
			return scoreKindArgs + 1, nil
		}
	}
	return scoreKindArgs, nil
}

func wdlField(in *info, args []string) (int, error) {
	if len(args) < wdlValues {
		return 0, errMissingValue
	}
	var values [wdlValues]int
	for i := range values {
		n, err := strconv.ParseUint(args[i], 10, countBits)
		if err != nil {
			return 0, err
		}
		values[i] = int(n)
	}
	in.line.WDL, in.line.HasWDL = WDL{Win: values[0], Draw: values[1], Loss: values[2]}, true
	return wdlValues, nil
}

func pvField(in *info, args []string) (int, error) {
	in.line.PV = append([]string(nil), args...)
	return len(args), nil
}

func skipValue(_ *info, args []string) (int, error) {
	if len(args) == 0 {
		return 0, errMissingValue
	}
	return 1, nil
}

func restField(_ *info, args []string) (int, error) {
	return len(args), nil
}
