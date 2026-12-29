package tagreport

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

type ValueKind uint8

const (
	NetError ValueKind = iota
	DepthGain
	NumValueKinds
)

const (
	headWord   = "values"
	headFields = 3
	rowFields  = 2
)

var (
	valueKindTexts = [NumValueKinds]string{"net-error", "depth-gain"}
	trainAllowed   = [NumValueKinds]bool{NetError: false, DepthGain: true}

	ErrValuesHead      = errors.New(`the first line must be "values <net-error|depth-gain> <train|validation>"`)
	ErrValueRow        = errors.New("a row must be <record index> <tab> <finite value>")
	ErrValueOrder      = errors.New("record indices must rise strictly")
	ErrNetErrorOnTrain = errors.New("a net's error is measured on held-out positions only, not on the train set")
	ErrOtherSet        = errors.New("the values are for another set")
	ErrUnjoined        = errors.New("values name records past the end of the set")
)

func (k ValueKind) String() string {
	return valueKindTexts[k]
}

type Values struct {
	Kind    ValueKind
	Set     netdata.Set
	records []uint64
	values  []float64
	next    int
}

func ParseValues(r io.Reader) (*Values, error) {
	lines := bufio.NewScanner(r)
	if !lines.Scan() {
		return nil, errors.Join(ErrValuesHead, lines.Err())
	}
	v, err := parseHead(lines.Text())
	if err != nil {
		return nil, err
	}
	for row := 2; lines.Scan(); row++ {
		if err := v.parseRow(lines.Text()); err != nil {
			return nil, fmt.Errorf("line %d: %w", row, err)
		}
	}
	return v, lines.Err()
}

func parseHead(line string) (*Values, error) {
	fields := strings.Fields(line)
	if len(fields) != headFields || fields[0] != headWord {
		return nil, ErrValuesHead
	}
	kind, okKind := parseName(fields[1], valueKindTexts[:])
	set, okSet := parseName(fields[2], []string{netdata.Train.String(), netdata.Validation.String()})
	if !okKind || !okSet {
		return nil, ErrValuesHead
	}
	v := &Values{Kind: ValueKind(kind), Set: netdata.Set(set)}
	if v.Set == netdata.Train && !trainAllowed[v.Kind] {
		return nil, ErrNetErrorOnTrain
	}
	return v, nil
}

func parseName(s string, names []string) (int, bool) {
	for i, name := range names {
		if s == name {
			return i, true
		}
	}
	return 0, false
}

func (v *Values) parseRow(line string) error {
	cells := strings.Split(line, "\t")
	if len(cells) != rowFields {
		return ErrValueRow
	}
	record, err := strconv.ParseUint(cells[0], 10, 64)
	if err != nil {
		return errors.Join(ErrValueRow, err)
	}
	value, err := strconv.ParseFloat(cells[1], 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return errors.Join(ErrValueRow, err)
	}
	if len(v.records) > 0 && record <= v.records[len(v.records)-1] {
		return ErrValueOrder
	}
	v.records = append(v.records, record)
	v.values = append(v.values, value)
	return nil
}

func (v *Values) For(set netdata.Set) error {
	if set != v.Set {
		return fmt.Errorf("%w: %v, not %v", ErrOtherSet, v.Set, set)
	}
	return nil
}

func (v *Values) At(record uint64) (float64, bool) {
	if v.next == len(v.records) || v.records[v.next] != record {
		return 0, false
	}
	v.next++
	return v.values[v.next-1], true
}

func (v *Values) Joined() error {
	if v.next != len(v.records) {
		return fmt.Errorf("%w: %d of %d joined", ErrUnjoined, v.next, len(v.records))
	}
	return nil
}
