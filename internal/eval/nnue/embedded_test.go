package nnue

import (
	"bytes"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

func TestTheEmbeddedNetPassesParsesChecks(t *testing.T) {
	parsed, err := Parse(embeddedFile, EmbeddedScale)
	if err != nil {
		t.Fatal(err)
	}
	if *parsed != *Embedded() {
		t.Fatal("the embedded net differs from the one Parse reads from its file")
	}
}

func TestTheEmbeddedNetsFileIsNamedByItsHash(t *testing.T) {
	sum := EmbeddedSHA256()
	prefix := strings.TrimSuffix(strings.TrimPrefix(embeddedName, "stone-"), ".nnue")
	if !strings.HasPrefix(hex.EncodeToString(sum[:]), prefix) {
		t.Fatalf("%s holds a net whose SHA-256 is %x", embeddedName, sum)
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
