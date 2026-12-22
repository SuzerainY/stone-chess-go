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

const (
	pawnLines = "3rk3/pp3ppp/8/8/8/8/P1P2PPP/3RK3 w - - 0 30 0-1\n" +
		"3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25 1-0\n" +
		"8/pp3kpp/2p5/8/8/1P6/PP3KPP/8 w - - 0 30 1/2-1/2\n"
	rookLines = pawnLines + "r4rk1/pp3ppp/2p5/8/8/4P3/PP3PPP/2RR2K1 b - - 0 25 1-0\n"
	pawnSet   = "isolated,backward,doubled"
	rookSet   = "rook-open,rook-half-open"
)

func residualsReport(t *testing.T, patterns string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(append([]string{"residuals", "-k", "0.00692053", "-patterns", patterns}, args...), &out, io.Discard)
	return out.String(), err
}

func reportFile(t *testing.T, report string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "before.txt")
	if err := os.WriteFile(path, []byte(report), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestResidualsReportsEachChosenPatternWithItsGateLine(t *testing.T) {
	cases := []struct {
		patterns, lines  string
		wanted, unwanted []string
	}{
		{
			pawnSet, pawnLines,
			[]string{
				"patterns     " + pawnSet, "gate isolated ", "gate backward ", "gate doubled ", "isolated and doubled ",
			},
			[]string{"rook-open"},
		},
		{
			rookSet, rookLines,
			[]string{
				"patterns     " + rookSet, "gate rook-open ", "gate rook-half-open ", "rook-open and rook-half-open ",
			},
			[]string{"isolated"},
		},
	}
	for _, c := range cases {
		report, err := residualsReport(t, c.patterns, "-decide", positionsFile(t, c.lines))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range append(c.wanted, "\nbench ", "\nevaluation ", "weighted by P(1-P)", " in 1 blocks") {
			if !strings.Contains(report, want) {
				t.Errorf("the report lacks %q:\n%s", want, report)
			}
		}
		for _, unwanted := range append(c.unwanted, "After-fit gate") {
			if strings.Contains(report, unwanted) {
				t.Errorf("the report has %q:\n%s", unwanted, report)
			}
		}
	}
}

func TestResidualsAppliesTheGateToTheReportBefore(t *testing.T) {
	decide := positionsFile(t, rookLines)
	before, err := residualsReport(t, rookSet, "-decide", decide)
	if err != nil {
		t.Fatal(err)
	}
	path := reportFile(t, before)
	after, err := residualsReport(t, rookSet, "-decide", decide, "-before", path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(after, "== After-fit gate against "+path) || !strings.Contains(after, "after-fit gate: ") {
		t.Errorf("the report lacks the gate:\n%s", after)
	}
}

func TestResidualsRefusesAReportBeforeOnOtherPositions(t *testing.T) {
	before, err := residualsReport(t, pawnSet, "-decide", positionsFile(t, pawnLines))
	if err != nil {
		t.Fatal(err)
	}
	other := positionsFile(t, pawnLines+pawnLines)
	_, err = residualsReport(t, pawnSet, "-decide", other, "-before", reportFile(t, before))
	if !errors.Is(err, errOtherDecide) {
		t.Fatalf("err = %v, want %v", err, errOtherDecide)
	}
}

func TestResidualsRefusesAReportBeforeOnOtherPatterns(t *testing.T) {
	decide := positionsFile(t, rookLines)
	before, err := residualsReport(t, pawnSet, "-decide", decide)
	if err != nil {
		t.Fatal(err)
	}
	path := reportFile(t, before)
	for _, patterns := range []string{rookSet, "isolated,backward", pawnSet + ",rook-open"} {
		if _, err := residualsReport(t, patterns, "-decide", decide, "-before", path); !errors.Is(err, errOtherGated) {
			t.Errorf("%s: err = %v, want %v", patterns, err, errOtherGated)
		}
	}
}

func TestResidualsNeedsKPatternsAndADecidingFile(t *testing.T) {
	cases := []struct {
		args []string
		want error
	}{
		{[]string{"-k", "0.007", "-patterns", pawnSet}, errResidualsUsage},
		{[]string{"-k", "0.007", "-patterns", pawnSet, "-decide", "a", "b"}, errResidualsUsage},
		{[]string{"-k", "0.007", "-decide", "a"}, errResidualsUsage},
		{[]string{"-k", "0.007", "-patterns", "passed", "-decide", "a"}, errResidualsUsage},
		{[]string{"-patterns", pawnSet, "-decide", "a"}, errResidualsK},
		{[]string{"-k", "-1", "-patterns", pawnSet, "-decide", "a"}, errResidualsK},
		{[]string{"-k", "NaN", "-patterns", pawnSet, "-decide", "a"}, errResidualsK},
		{[]string{"-bogus"}, errResidualsUsage},
	}
	for _, c := range cases {
		err := run(append([]string{"residuals"}, c.args...), io.Discard, io.Discard)
		if !errors.Is(err, c.want) {
			t.Errorf("%q: err = %v, want %v", c.args, err, c.want)
		}
	}
}

func TestResidualsNamesTheBadLine(t *testing.T) {
	_, err := residualsReport(t, pawnSet, "-decide", positionsFile(t, pawnLines+"8/8/8/8/8/8/8/8 w - - 0 1 1-0\n"))
	if err == nil || !strings.Contains(err.Error(), "line 4") {
		t.Fatalf("err = %v, want line 4 named", err)
	}
}
