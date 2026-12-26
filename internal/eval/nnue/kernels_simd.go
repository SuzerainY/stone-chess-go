//go:build goexperiment.simd && amd64.v3

package nnue

import "simd/archsimd"

const (
	lanes     = 16
	halfLanes = 4
)

func row(h *[Hidden]int16, i int) archsimd.Int16x16 {
	return archsimd.LoadInt16x16Array((*[lanes]int16)(h[i : i+lanes]))
}

func store(v archsimd.Int16x16, h *[Hidden]int16, i int) {
	v.StoreArray((*[lanes]int16)(h[i : i+lanes]))
}

func addSub(dst, src, a, r *[Hidden]int16) {
	for i := 0; i < Hidden; i += lanes {
		store(row(src, i).Add(row(a, i)).Sub(row(r, i)), dst, i)
	}
}

func addSubSub(dst, src, a, r0, r1 *[Hidden]int16) {
	for i := 0; i < Hidden; i += lanes {
		store(row(src, i).Add(row(a, i)).Sub(row(r0, i)).Sub(row(r1, i)), dst, i)
	}
}

func addAddSubSub(dst, src, a0, a1, r0, r1 *[Hidden]int16) {
	for i := 0; i < Hidden; i += lanes {
		store(row(src, i).Add(row(a0, i)).Add(row(a1, i)).Sub(row(r0, i)).Sub(row(r1, i)), dst, i)
	}
}

func activated(h, w *[Hidden]int16) int32 {
	floor, ceiling := archsimd.BroadcastInt16x16(0), archsimd.BroadcastInt16x16(QA)
	var sum archsimd.Int32x8
	for i := 0; i < Hidden; i += lanes {
		x := row(h, i).Max(floor).Min(ceiling)
		sum = sum.Add(x.Mul(row(w, i)).DotProductPairs(x))
	}
	var parts [halfLanes]int32
	sum.GetLo().Add(sum.GetHi()).StoreArray(&parts)
	return parts[0] + parts[1] + parts[2] + parts[3]
}
