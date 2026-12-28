package nnue

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	Inputs = 768
	Hidden = 256
	QA     = 255
	QB     = 64
)

const (
	maxHiddenWeight = 505
	maxOutputWeight = 127
	paddingBlock    = 64
	paddingWord     = "bullet"
	int16Bytes      = 2
	weightCount     = Inputs*Hidden + Hidden + 2*Hidden + 1
	dataBytes       = weightCount * int16Bytes
	FileBytes       = (dataBytes + paddingBlock - 1) / paddingBlock * paddingBlock
)

var (
	ErrSize    = errors.New("not the size of a (768→256)×2→1 net")
	ErrPadding = errors.New("padding is not bullet's")
	ErrBound   = errors.New("weight beyond the clip")
	ErrScale   = errors.New("scale is not positive")
)

type Net struct {
	featureWeights [Inputs][Hidden]int16
	featureBias    [Hidden]int16
	outputWeights  [2][Hidden]int16
	outputBias     int16
	scale          int32
}

func Parse(data []byte, scale int32) (*Net, error) {
	if len(data) != FileBytes {
		return nil, fmt.Errorf("parse net of %d bytes, want %d: %w", len(data), FileBytes, ErrSize)
	}
	if scale <= 0 {
		return nil, fmt.Errorf("parse net with scale %d: %w", scale, ErrScale)
	}
	if !bulletPadding(data[dataBytes:]) {
		return nil, fmt.Errorf("parse net: %w", ErrPadding)
	}
	n := decode(data, scale)
	if err := n.checkBounds(); err != nil {
		return nil, fmt.Errorf("parse net: %w", err)
	}
	return n, nil
}

func decode(data []byte, scale int32) *Net {
	n := &Net{scale: scale}
	r := reader{data: data}
	for i := range n.featureWeights {
		r.read(n.featureWeights[i][:])
	}
	r.read(n.featureBias[:])
	r.read(n.outputWeights[0][:])
	r.read(n.outputWeights[1][:])
	n.outputBias = r.next()
	return n
}

func bulletPadding(padding []byte) bool {
	for i, b := range padding {
		if b != paddingWord[i%len(paddingWord)] {
			return false
		}
	}
	return true
}

type reader struct {
	data []byte
	at   int
}

func (r *reader) next() int16 {
	v := int16(binary.LittleEndian.Uint16(r.data[r.at:]))
	r.at += int16Bytes
	return v
}

func (r *reader) read(out []int16) {
	for i := range out {
		out[i] = r.next()
	}
}

func (n *Net) checkBounds() error {
	for i := range n.featureWeights {
		if err := within(n.featureWeights[i][:], maxHiddenWeight); err != nil {
			return fmt.Errorf("hidden weights of input %d: %w", i, err)
		}
	}
	if err := within(n.featureBias[:], maxHiddenWeight); err != nil {
		return fmt.Errorf("hidden bias: %w", err)
	}
	for side := range n.outputWeights {
		if err := within(n.outputWeights[side][:], maxOutputWeight); err != nil {
			return fmt.Errorf("output weights of perspective %d: %w", side, err)
		}
	}
	return nil
}

func within(weights []int16, bound int16) error {
	for i, w := range weights {
		if w < -bound || w > bound {
			return fmt.Errorf("weight %d is %d, beyond ±%d: %w", i, w, bound, ErrBound)
		}
	}
	return nil
}
