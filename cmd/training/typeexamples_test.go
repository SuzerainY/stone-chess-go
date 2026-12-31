package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

type writtenBoard struct {
	Type  string          `json:"type"`
	Role  string          `json:"role"`
	FEN   string          `json:"fen"`
	Proof json.RawMessage `json:"proof"`
}

type writtenExamples struct {
	List        string         `json:"list"`
	GamesSHA256 string         `json:"gamesSha256"`
	DrawCommit  string         `json:"drawCommit"`
	Boards      []writtenBoard `json:"boards"`
}

type printedType struct {
	Name  string          `json:"name"`
	Proof json.RawMessage `json:"proof"`
}

type printedAnswer struct {
	Types []printedType `json:"types"`
}

func typeExamples(t *testing.T, args ...string) error {
	t.Helper()
	return run(append([]string{"type-examples"}, args...), io.Discard, io.Discard)
}

func printedProof(t *testing.T, fen, name string) any {
	t.Helper()
	list, err := positiontypes.ThisList()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	o := positiontypes.Options{Proof: true, JSON: true}
	if _, err := positiontypes.AnswerLines(strings.NewReader(fen+"\n"), &out, &list, o); err != nil {
		t.Fatal(err)
	}
	var answer printedAnswer
	if err := json.Unmarshal(out.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	for _, typ := range answer.Types {
		if typ.Name == name {
			return decoded(t, typ.Proof)
		}
	}
	return nil
}

func decoded(t *testing.T, raw json.RawMessage) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func readExamples(t *testing.T, out, games string) writtenExamples {
	t.Helper()
	var written writtenExamples
	if err := json.Unmarshal(readBytes(t, filepath.Join(out, examplesFileName)), &written); err != nil {
		t.Fatal(err)
	}
	source := sha256Text(readBytes(t, filepath.Join(games, headerName)))
	if written.List != positiontypes.Version || written.GamesSHA256 != source || written.DrawCommit != "abc123" {
		t.Errorf("header names list %s, games %s, commit %s", written.List, written.GamesSHA256, written.DrawCommit)
	}
	return written
}

func TestTypeExamplesWritesBoardsWhoseProofsThePositionTypesProgramPrints(t *testing.T) {
	games, out := labelledGames(t), filepath.Join(t.TempDir(), "examples")
	if err := typeExamples(t, "-out", out, "-commit", "abc123", games); err != nil {
		t.Fatal(err)
	}
	written := readExamples(t, out, games)
	if len(written.Boards) == 0 {
		t.Fatal("no board was drawn")
	}
	for _, b := range written.Boards {
		if b.Role == "near-miss" {
			continue
		}
		if got, want := decoded(t, b.Proof), printedProof(t, b.FEN, b.Type); !reflect.DeepEqual(got, want) {
			t.Errorf("%s %s %q: proof %v, the program prints %v", b.Type, b.Role, b.FEN, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, drawFileName)); err != nil {
		t.Error(err)
	}
}

func TestTypeExamplesRefusesBeforeReadingTheGames(t *testing.T) {
	out, missing := filepath.Join(t.TempDir(), "examples"), filepath.Join(t.TempDir(), "no-games")
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no out", []string{"-commit", "abc"}, errTypeExamplesUsage},
		{"no commit", []string{"-out", out}, errTypeExamplesUsage},
		{"an existing out", []string{"-out", t.TempDir(), "-commit", "abc"}, os.ErrExist},
	}
	for _, c := range cases {
		if err := typeExamples(t, append(c.args, missing)...); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}
