package nnue

import (
	"encoding/binary"
	"math"
	"testing"
)

const rowsPerCase = 6

type kernelRows [rowsPerCase][Hidden]int16

func rowsFrom(data []byte) kernelRows {
	var rows kernelRows
	if len(data) < int16Bytes {
		return rows
	}
	at := 0
	for r := range rows {
		for i := range rows[r] {
			rows[r][i] = int16(binary.LittleEndian.Uint16(data[at:]))
			at = (at + int16Bytes) % (len(data) - 1)
		}
	}
	return rows
}

func clipped(w *[Hidden]int16) *[Hidden]int16 {
	var c [Hidden]int16
	for i := range w {
		c[i] = min(max(w[i], -maxOutputWeight), maxOutputWeight)
	}
	return &c
}

func checkKernelsAgree(t *testing.T, rows *kernelRows) {
	t.Helper()
	src, a0, a1, r0, r1 := &rows[0], &rows[1], &rows[2], &rows[3], &rows[4]
	var got, want [Hidden]int16
	addSub(&got, src, a0, r0)
	addSubScalar(&want, src, a0, r0)
	if got != want {
		t.Fatal("addSub differs from the scalar kernel")
	}
	addSubSub(&got, src, a0, r0, r1)
	addSubSubScalar(&want, src, a0, r0, r1)
	if got != want {
		t.Fatal("addSubSub differs from the scalar kernel")
	}
	addAddSubSub(&got, src, a0, a1, r0, r1)
	addAddSubSubScalar(&want, src, a0, a1, r0, r1)
	if got != want {
		t.Fatal("addAddSubSub differs from the scalar kernel")
	}
	w := clipped(&rows[5])
	if g, s := activated(src, w), activatedScalar(src, w); g != s {
		t.Fatalf("activated gives %d, the scalar kernel %d", g, s)
	}
}

func filledRows(values ...int16) kernelRows {
	var rows kernelRows
	for r := range rows {
		for i := range rows[r] {
			rows[r][i] = values[(r*Hidden+i)%len(values)]
		}
	}
	return rows
}

var edgeRows = []struct {
	name string
	rows kernelRows
}{
	{"all zero", filledRows(0)},
	{"hidden weights at the clip", filledRows(maxHiddenWeight, -maxHiddenWeight)},
	{"output weights at the clip", filledRows(maxOutputWeight, -maxOutputWeight)},
	{"int16 at both ends", filledRows(math.MaxInt16, math.MinInt16, -math.MaxInt16)},
	{"the largest sum, every value at QA and every weight at +127", filledRows(QA, maxOutputWeight)},
	{"values just past the clamp", filledRows(-1, QA+1, QA, 1)},
}

func TestTheKernelsAgreeWithTheScalarOnesOnEdgeRows(t *testing.T) {
	for i := range edgeRows {
		c := &edgeRows[i]
		t.Run(c.name, func(t *testing.T) {
			checkKernelsAgree(t, &c.rows)
		})
	}
}

func TestTheLargestActivationSumFitsInInt32(t *testing.T) {
	var h, w [Hidden]int16
	for i := range h {
		h[i], w[i] = QA, maxOutputWeight
	}
	if got, want := activated(&h, &w), int32(Hidden*QA*QA*maxOutputWeight); got != want {
		t.Fatalf("%d, want %d", got, want)
	}
}

func FuzzTheKernelsAgreeWithTheScalarOnes(f *testing.F) {
	for i := range edgeRows {
		rows := &edgeRows[i].rows
		data := make([]byte, 0, rowsPerCase*Hidden*int16Bytes)
		for r := range rows {
			for _, v := range &rows[r] {
				data = binary.LittleEndian.AppendUint16(data, uint16(v))
			}
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		rows := rowsFrom(data)
		checkKernelsAgree(t, &rows)
	})
}

func benchmarkRows() *kernelRows {
	rows := filledRows(3, -7, 11, QA, -QA, 100)
	return &rows
}

func BenchmarkAddSub(b *testing.B) {
	r := benchmarkRows()
	for b.Loop() {
		addSub(&r[5], &r[0], &r[1], &r[3])
	}
}

func BenchmarkAddSubSub(b *testing.B) {
	r := benchmarkRows()
	for b.Loop() {
		addSubSub(&r[5], &r[0], &r[1], &r[3], &r[4])
	}
}

func BenchmarkAddAddSubSub(b *testing.B) {
	r := benchmarkRows()
	for b.Loop() {
		addAddSubSub(&r[5], &r[0], &r[1], &r[2], &r[3], &r[4])
	}
}

func BenchmarkActivated(b *testing.B) {
	r := benchmarkRows()
	w := clipped(&r[5])
	want := activatedScalar(&r[0], w)
	for b.Loop() {
		if activated(&r[0], w) != want {
			b.Fatal("activated differs from the scalar kernel")
		}
	}
}
