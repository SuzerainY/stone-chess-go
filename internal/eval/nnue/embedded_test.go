package nnue

import (
	"bytes"
	"encoding/hex"
	"os"
	"testing"
)

const netNameDigits = 12

func TestTheEmbeddedNetPassesParsesChecks(t *testing.T) {
	parsed, err := Parse(embeddedFile, EmbeddedScale)
	if err != nil {
		t.Fatal(err)
	}
	if *parsed != *Embedded() {
		t.Fatal("the embedded net differs from the one Parse reads from its file")
	}
}

func TestTheEmbeddedNetsFileIsNamedByTheFirst12DigitsOfItsHash(t *testing.T) {
	sum := EmbeddedSHA256()
	if want := "stone-" + hex.EncodeToString(sum[:])[:netNameDigits] + ".nnue"; embeddedName != want {
		t.Fatalf("the embedded net is named %s, want %s", embeddedName, want)
	}
	onDisk, err := os.ReadFile(embeddedName)
	if err != nil || !bytes.Equal(onDisk, embeddedFile) {
		t.Fatalf("the embedded bytes are not %s: %v", embeddedName, err)
	}
}

func TestTheEmbeddedNetScoresAColourFlipAsTheSideToMove(t *testing.T) {
	n := Embedded()
	for _, pair := range fields(t, mirroredPath, 2) {
		if a, b := n.scoreFEN(t, pair[0]), n.scoreFEN(t, pair[1]); a != b {
			t.Errorf("%s scores %d, its flip %s scores %d", pair[0], a, pair[1], b)
		}
	}
}
