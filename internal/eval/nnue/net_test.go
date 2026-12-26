package nnue

import (
	"encoding/binary"
	"errors"
	"os"
	"testing"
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
