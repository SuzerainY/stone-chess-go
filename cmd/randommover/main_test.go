package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const clockNanos = 1_700_000_000_123_456_789

func fixedClock() time.Time {
	return time.Unix(0, clockNanos)
}

func TestSeedFlagSetsTheSeed(t *testing.T) {
	if seed, err := parseSeed([]string{"-seed", "18446744073709551615"}, fixedClock); err != nil || seed != 1<<64-1 {
		t.Fatalf("parseSeed = %d, %v, want the largest seed", seed, err)
	}
}

func TestSeedComesFromTheClockWithoutTheFlag(t *testing.T) {
	if seed, err := parseSeed(nil, fixedClock); err != nil || seed != clockNanos {
		t.Fatalf("parseSeed = %d, %v, want %d", seed, err, uint64(clockNanos))
	}
}

func TestBadFlagsAreRejected(t *testing.T) {
	for _, args := range [][]string{{"-seed", "-1"}, {"-seed", "x"}, {"-depth", "3"}, {"extra"}} {
		if _, err := parseSeed(args, fixedClock); err == nil {
			t.Errorf("parseSeed(%q) accepted, want an error", args)
		}
	}
}

func TestPositionalArgumentsAreUnexpected(t *testing.T) {
	if _, err := parseSeed([]string{"-seed", "1", "go"}, fixedClock); !errors.Is(err, errArguments) {
		t.Fatalf("parseSeed = %v, want %v", err, errArguments)
	}
}

func TestRunPlaysWithTheGivenSeed(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"-seed", "7"}, strings.NewReader("uci\ngo\nquit\n"), &out, fixedClock); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "info string seed 7\n") || !strings.Contains(got, "bestmove ") {
		t.Fatalf("output %q, want seed 7 reported and a bestmove", got)
	}
}

func TestRunReturnsTheFlagError(t *testing.T) {
	if err := run([]string{"extra"}, strings.NewReader("uci\n"), &strings.Builder{}, fixedClock); err == nil {
		t.Fatal("run accepted a positional argument")
	}
}
