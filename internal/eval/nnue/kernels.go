package nnue

func addSubScalar(dst, src, a, r *[Hidden]int16) {
	for i := range dst {
		dst[i] = src[i] + a[i] - r[i]
	}
}

func addSubSubScalar(dst, src, a, r0, r1 *[Hidden]int16) {
	for i := range dst {
		dst[i] = src[i] + a[i] - r0[i] - r1[i]
	}
}

func addAddSubSubScalar(dst, src, a0, a1, r0, r1 *[Hidden]int16) {
	for i := range dst {
		dst[i] = src[i] + a0[i] + a1[i] - r0[i] - r1[i]
	}
}

func activatedScalar(h, w *[Hidden]int16) int32 {
	var sum int32
	for i := range h {
		x := min(max(int32(h[i]), 0), QA)
		sum += x * x * int32(w[i])
	}
	return sum
}
