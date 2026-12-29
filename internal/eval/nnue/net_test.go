package nnue

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const (
	toyNetPath  = "testdata/toy-256.nnue"
	toyScale    = 145
	firstOutput = Inputs*Hidden + Hidden
)

func toyNetFile(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile(toyNetPath)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func toyNet(t testing.TB) *Net {
	t.Helper()
	n, err := Parse(toyNetFile(t), toyScale)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func withWeight(data []byte, index int, w int16) []byte {
	edited := append([]byte(nil), data...)
	binary.LittleEndian.PutUint16(edited[index*int16Bytes:], uint16(w))
	return edited
}

func TestParseReadsTheLastWeightBeforeThePadding(t *testing.T) {
	data := toyNetFile(t)
	n := toyNet(t)
	want := int16(binary.LittleEndian.Uint16(data[dataBytes-int16Bytes:]))
	if n.outputBias != want {
		t.Fatalf("output bias %d, want %d", n.outputBias, want)
	}
}

func TestParseKeepsEachInputsWeightsTogether(t *testing.T) {
	data := toyNetFile(t)
	n := toyNet(t)
	const input, unit = 500, 17
	want := int16(binary.LittleEndian.Uint16(data[(input*Hidden+unit)*int16Bytes:]))
	if n.featureWeights[input][unit] != want {
		t.Fatalf("weight %d of input %d is %d, want %d", unit, input, n.featureWeights[input][unit], want)
	}
}

func TestParseAcceptsWeightsAtTheClip(t *testing.T) {
	data := withWeight(toyNetFile(t), 0, -maxHiddenWeight)
	data = withWeight(data, firstOutput, maxOutputWeight)
	if _, err := Parse(data, toyScale); err != nil {
		t.Fatal(err)
	}
}

func TestParseRefusesWhatIsNotABulletNet(t *testing.T) {
	data := toyNetFile(t)
	badPadding := append([]byte(nil), data...)
	badPadding[FileBytes-1] = 0
	cases := []struct {
		name  string
		data  []byte
		scale int32
		want  error
	}{
		{"a byte short", data[:FileBytes-1], toyScale, ErrSize},
		{"a byte long", append(append([]byte(nil), data...), 'b'), toyScale, ErrSize},
		{"zero padding", badPadding, toyScale, ErrPadding},
		{"a zero scale", data, 0, ErrScale},
		{"a negative scale", data, -toyScale, ErrScale},
		{"a hidden weight past the clip", withWeight(data, 0, maxHiddenWeight+1), toyScale, ErrBound},
		{"a hidden bias past the clip", withWeight(data, Inputs*Hidden, -maxHiddenWeight-1), toyScale, ErrBound},
		{"an output weight past the clip", withWeight(data, firstOutput+Hidden, maxOutputWeight+1), toyScale, ErrBound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := Parse(c.data, c.scale); !errors.Is(err, c.want) {
				t.Fatalf("error %v, want %v", err, c.want)
			}
		})
	}
}

func syntheticNetFile(bias, outputWeight int16) []byte {
	data := make([]byte, FileBytes)
	for i := range Hidden {
		binary.LittleEndian.PutUint16(data[(Inputs*Hidden+i)*int16Bytes:], uint16(bias))
	}
	for i := range 2 * Hidden {
		binary.LittleEndian.PutUint16(data[(firstOutput+i)*int16Bytes:], uint16(outputWeight))
	}
	for i := dataBytes; i < FileBytes; i++ {
		data[i] = paddingWord[(i-dataBytes)%len(paddingWord)]
	}
	return data
}

func TestParseAcceptsANetBuiltToBulletsLayout(t *testing.T) {
	if _, err := Parse(syntheticNetFile(maxHiddenWeight, maxOutputWeight), toyScale); err != nil {
		t.Fatal(err)
	}
}

func weightsWithin(n *Net) bool {
	ok := true
	for i := range n.featureWeights {
		ok = ok && inClip(n.featureWeights[i][:], maxHiddenWeight)
	}
	return ok && inClip(n.featureBias[:], maxHiddenWeight) &&
		inClip(n.outputWeights[0][:], maxOutputWeight) && inClip(n.outputWeights[1][:], maxOutputWeight)
}

func inClip(weights []int16, bound int16) bool {
	for _, w := range weights {
		if w < -bound || w > bound {
			return false
		}
	}
	return true
}

func FuzzParse(f *testing.F) {
	data, err := os.ReadFile(toyNetPath)
	if err != nil {
		f.Fatal(err)
	}
	badPadding := append([]byte(nil), data...)
	badPadding[FileBytes-1] = 0
	f.Add(data, int32(toyScale))
	f.Add(data[:FileBytes-1], int32(toyScale))
	f.Add(badPadding, int32(toyScale))
	f.Add(data, int32(0))
	f.Add(withWeight(data, 0, maxHiddenWeight+1), int32(toyScale))
	f.Add(syntheticNetFile(QA, maxOutputWeight), int32(math.MaxInt32))
	positions := []board.Position{parsed(f, kiwipete), parsed(f, "8/8/4k3/8/8/3K4/8/8 w - - 0 1")}
	f.Fuzz(func(t *testing.T, data []byte, scale int32) {
		n, err := Parse(data, scale)
		if err != nil {
			return
		}
		if !weightsWithin(n) {
			t.Fatal("Parse accepted a weight beyond the clip")
		}
		var a Accumulator
		for i := range positions {
			p := &positions[i]
			if allocs := testing.AllocsPerRun(1, func() {
				n.Refresh(&a, p)
				n.Evaluate(&a, p.Side())
			}); allocs != 0 {
				t.Fatalf("%v allocations scoring %s", allocs, p.FEN())
			}
		}
	})
}
