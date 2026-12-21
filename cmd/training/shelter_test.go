package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const shelteredLines = "r1bq1rk1/pp2b2p/2n1p3/2ppn1p1/4P3/2PP1N1P/PB1NBPP1/R2Q1RK1 w - - 1 15 1-0\n" +
	"6k1/5ppp/3n4/3qr3/3QRPp1/3N3P/8/6K1 w - - 0 1 0-1\n" +
	"6k1/5ppp/3n4/3qr3/3QR3/3N4/5PPP/4K3 w - - 0 1 1/2-1/2\n"

func positionsFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "positions.txt")
	if err := os.WriteFile(path, []byte(text), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestShelterResidualsJudgesOnlyTheDecidingFile(t *testing.T) {
	decide, inform := positionsFile(t, shelteredLines), positionsFile(t, shelteredLines)
	var out bytes.Buffer
	args := []string{"shelter-residuals", "-k", "0.00692053", "-decide", decide, "-inform", inform}
	if err := run(args, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	report := out.String()
	informAt := strings.Index(report, "== Information only")
	for _, want := range []string{"\nbench ", "\nevaluation ", "== Deciding report", "lines        3 in 1 blocks"} {
		if !strings.Contains(report[:informAt], want) {
			t.Errorf("the deciding part lacks %q:\n%s", want, report)
		}
	}
	if strings.Count(report, "stop rule: ") != 1 || !strings.Contains(report[:informAt], "stop rule: ") {
		t.Errorf("want one verdict, in the deciding part:\n%s", report)
	}
	if !strings.Contains(report[informAt:], "file         "+inform) {
		t.Errorf("the information part lacks its file:\n%s", report)
	}
}

func TestShelterResidualsNeedsKAndADecidingFile(t *testing.T) {
	cases := []struct {
		args []string
		want error
	}{
		{[]string{"-k", "0.007"}, errShelterUsage},
		{[]string{"-k", "0.007", "-decide", "a", "b"}, errShelterUsage},
		{[]string{"-decide", "a"}, errShelterK},
		{[]string{"-k", "-1", "-decide", "a"}, errShelterK},
		{[]string{"-k", "NaN", "-decide", "a"}, errShelterK},
		{[]string{"-bogus"}, errShelterUsage},
	}
	for _, c := range cases {
		err := run(append([]string{"shelter-residuals"}, c.args...), io.Discard, io.Discard)
		if !errors.Is(err, c.want) {
			t.Errorf("%q: err = %v, want %v", c.args, err, c.want)
		}
	}
}

func TestShelterResidualsNamesTheBadLine(t *testing.T) {
	path := positionsFile(t, shelteredLines+"8/8/8/8/8/8/8/8 w - - 0 1 1-0\n")
	err := run([]string{"shelter-residuals", "-k", "0.007", "-decide", path}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "line 4") {
		t.Fatalf("err = %v, want line 4 named", err)
	}
}
