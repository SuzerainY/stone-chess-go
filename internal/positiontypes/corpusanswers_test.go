package positiontypes

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const corpusAnswersHeader = 5

func corpusAnswers(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	if err := WriteCorpusAnswers(&b, listForTest(t)); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestTheCorpusAnswersMatchTheHashTheReleaseChecks(t *testing.T) {
	pin, err := os.ReadFile(filepath.Join("testdata", "answers.tsv.sha256"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(corpusAnswers(t)))
	if got, want := hex.EncodeToString(sum[:])+"  answers.tsv\n", string(pin); got != want {
		t.Errorf("answers.tsv hashes to %q, but testdata/answers.tsv.sha256 pins %q: "+
			"a new list version pins the new hash", got, want)
	}
}

func TestEachCorpusAnswerIsTheProgramsAnswerForItsFEN(t *testing.T) {
	corpus, err := EmbeddedCorpus()
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(corpusAnswers(t), "\n"), "\n")
	list := listForTest(t)
	header := "# position types " + list.Version + " " + list.Fingerprint
	columns := lines[corpusAnswersHeader-1]
	if len(lines) != corpusAnswersHeader+len(corpus) || lines[0] != header || columns != "fen\ttypes" {
		t.Fatalf("%d lines, header %q", len(lines), lines[:corpusAnswersHeader])
	}
	var tagger Tagger
	for i, row := range lines[corpusAnswersHeader:] {
		fen, types, _ := strings.Cut(row, "\t")
		a := tagger.Answer(fen, false)
		if a.Err != nil || a.Types.String() != types || !strings.HasPrefix(fen, corpus[i]) {
			t.Errorf("row %q: the program answers %q, %v", row, a.Types, a.Err)
		}
	}
}
