//go:build !(goexperiment.simd && amd64.v3)

package nnue

func addSub(dst, src, a, r *[Hidden]int16) {
	addSubScalar(dst, src, a, r)
}

func addSubSub(dst, src, a, r0, r1 *[Hidden]int16) {
	addSubSubScalar(dst, src, a, r0, r1)
}

func addAddSubSub(dst, src, a0, a1, r0, r1 *[Hidden]int16) {
	addAddSubSubScalar(dst, src, a0, a1, r0, r1)
}

func activated(h, w *[Hidden]int16) int32 {
	return activatedScalar(h, w)
}
