package nnue

import (
	"crypto/sha256"
	_ "embed"
)

const (
	EmbeddedScale = 145
	embeddedName  = "stone-6bd8ed81.nnue"
)

//go:embed stone-6bd8ed81.nnue
var embeddedFile []byte

var embedded = decode(embeddedFile, EmbeddedScale)

func Embedded() *Net {
	return embedded
}

func EmbeddedSHA256() [sha256.Size]byte {
	return sha256.Sum256(embeddedFile)
}
