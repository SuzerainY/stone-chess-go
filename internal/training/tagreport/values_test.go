package tagreport

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

func TestParseValuesReadsTheHeadAndTheRows(t *testing.T) {
	v, err := ParseValues(strings.NewReader("values depth-gain train\n3\t0.5\n10\t-1.25\n"))
	if err != nil {
		t.Fatal(err)
	}
	if v.Kind != DepthGain || v.Set != netdata.Train {
		t.Errorf("head %v %v, want depth-gain train", v.Kind, v.Set)
	}
	for _, record := range []uint64{0, 3, 4, 10} {
		value, ok := v.At(record)
		want := map[uint64]float64{3: 0.5, 10: -1.25}[record]
		if ok != (record == 3 || record == 10) || value != want {
			t.Errorf("At(%d) = %v %v, want %v", record, value, ok, want)
		}
	}
	if err := v.Joined(); err != nil {
		t.Error(err)
	}
}

func TestParseValuesRefuses(t *testing.T) {
	cases := []struct {
		name, text string
		want       error
	}{
		{"nothing", "", ErrValuesHead},
		{"another head", "scores depth-gain train\n", ErrValuesHead},
		{"an unknown kind", "values error train\n", ErrValuesHead},
		{"an unknown set", "values depth-gain test\n", ErrValuesHead},
		{"a net's error on the train set", "values net-error train\n", ErrNetErrorOnTrain},
		{"a row with one cell", "values depth-gain train\n3\n", ErrValueRow},
		{"a negative record", "values depth-gain train\n-3\t1\n", ErrValueRow},
		{"a value that is not a number", "values depth-gain train\n3\tx\n", ErrValueRow},
		{"an infinite value", "values depth-gain train\n3\tInf\n", ErrValueRow},
		{"a NaN", "values depth-gain train\n3\tNaN\n", ErrValueRow},
		{"a repeated record", "values depth-gain train\n3\t1\n3\t2\n", ErrValueOrder},
		{"a falling record", "values depth-gain train\n4\t1\n3\t2\n", ErrValueOrder},
	}
	for _, c := range cases {
		if _, err := ParseValues(strings.NewReader(c.text)); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}

func TestANetsErrorOnTheValidationSetIsAccepted(t *testing.T) {
	v, err := ParseValues(strings.NewReader("values net-error validation\n0\t0.1\n"))
	if err != nil || v.Kind != NetError || v.Set != netdata.Validation {
		t.Errorf("got %+v, %v", v, err)
	}
}

func TestValuesBelongToTheirOwnSetOnly(t *testing.T) {
	v, err := ParseValues(strings.NewReader("values depth-gain validation\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := v.For(netdata.Train); !errors.Is(err, ErrOtherSet) {
		t.Errorf("For(train) = %v, want %v", err, ErrOtherSet)
	}
	if err := v.For(netdata.Validation); err != nil {
		t.Errorf("For(validation) = %v", err)
	}
}

func TestAValueNoRecordReachedIsAnError(t *testing.T) {
	v, err := ParseValues(strings.NewReader("values depth-gain train\n2\t1\n9\t1\n"))
	if err != nil {
		t.Fatal(err)
	}
	for record := range uint64(5) {
		v.At(record)
	}
	if err := v.Joined(); !errors.Is(err, ErrUnjoined) {
		t.Errorf("Joined = %v, want %v", err, ErrUnjoined)
	}
}

func FuzzParseValues(f *testing.F) {
	f.Add("values depth-gain train\n3\t0.5\n10\t-1.25\n")
	f.Add("values net-error validation\n0\t1e-3\n")
	f.Add("values net-error train\n")
	f.Fuzz(func(t *testing.T, text string) {
		v, err := ParseValues(strings.NewReader(text))
		if err != nil {
			return
		}
		if v.Set == netdata.Train && v.Kind == NetError {
			t.Fatalf("accepted a net's error on the train set: %q", text)
		}
		for i := 1; i < len(v.records); i++ {
			if v.records[i] <= v.records[i-1] {
				t.Fatalf("records do not rise in %q", text)
			}
		}
	})
}
