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

const pawnLines = "3rk3/pp3ppp/8/8/8/8/P1P2PPP/3RK3 w - - 0 30 0-1\n" +
	"3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25 1-0\n" +
	"8/pp3kpp/2p5/8/8/1P6/PP3KPP/8 w - - 0 30 1/2-1/2\n"

func pawnResiduals(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(append([]string{"pawn-residuals", "-k", "0.00692053"}, args...), &out, io.Discard)
	return out.String(), err
}

func TestPawnResidualsReportsEachPatternWithItsGateLine(t *testing.T) {
	report, err := pawnResiduals(t, "-decide", positionsFile(t, pawnLines))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\nbench ", "\nevaluation ", "weighted by P(1-P)", "lines        3 in 1 blocks",
		"gate isolated ", "gate backward ", "gate doubled ",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("the report lacks %q:\n%s", want, report)
		}
	}
	if strings.Contains(report, "After-fit gate") {
		t.Errorf("a report without -before applies the gate:\n%s", report)
	}
}

func TestPawnResidualsAppliesTheGateToTheReportBefore(t *testing.T) {
	decide := positionsFile(t, pawnLines)
	before, err := pawnResiduals(t, "-decide", decide)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "before.txt")
	if err := os.WriteFile(path, []byte(before), fileMode); err != nil {
		t.Fatal(err)
	}
	after, err := pawnResiduals(t, "-decide", decide, "-before", path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(after, "== After-fit gate against "+path) || !strings.Contains(after, "after-fit gate: ") {
		t.Errorf("the report lacks the gate:\n%s", after)
	}
}

func TestPawnResidualsRefusesAReportBeforeOnOtherPositions(t *testing.T) {
	before, err := pawnResiduals(t, "-decide", positionsFile(t, pawnLines))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "before.txt")
	if err := os.WriteFile(path, []byte(before), fileMode); err != nil {
		t.Fatal(err)
	}
	other := positionsFile(t, pawnLines+pawnLines)
	if _, err := pawnResiduals(t, "-decide", other, "-before", path); !errors.Is(err, errOtherDecide) {
		t.Fatalf("err = %v, want %v", err, errOtherDecide)
	}
}

func TestPawnResidualsNeedsKAndADecidingFile(t *testing.T) {
	cases := []struct {
		args []string
		want error
	}{
		{[]string{"-k", "0.007"}, errPawnUsage},
		{[]string{"-k", "0.007", "-decide", "a", "b"}, errPawnUsage},
		{[]string{"-decide", "a"}, errPawnK},
		{[]string{"-k", "-1", "-decide", "a"}, errPawnK},
		{[]string{"-k", "NaN", "-decide", "a"}, errPawnK},
		{[]string{"-bogus"}, errPawnUsage},
	}
	for _, c := range cases {
		err := run(append([]string{"pawn-residuals"}, c.args...), io.Discard, io.Discard)
		if !errors.Is(err, c.want) {
			t.Errorf("%q: err = %v, want %v", c.args, err, c.want)
		}
	}
}

func TestPawnResidualsNamesTheBadLine(t *testing.T) {
	_, err := pawnResiduals(t, "-decide", positionsFile(t, pawnLines+"8/8/8/8/8/8/8/8 w - - 0 1 1-0\n"))
	if err == nil || !strings.Contains(err.Error(), "line 4") {
		t.Fatalf("err = %v, want line 4 named", err)
	}
}
