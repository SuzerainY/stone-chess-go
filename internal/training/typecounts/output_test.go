package typecounts

import (
	"strconv"
	"strings"
	"testing"

	pt "github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

func TestWriteRunNamesEverythingTheCountDependsOn(t *testing.T) {
	var b strings.Builder
	r := Run{
		List: "2.0.0", Fingerprint: "f", GamesSHA256: "g", Selection: "train", Commit: "c", Program: "p",
		Positions: 7,
	}
	if err := WriteRun(&b, &r); err != nil {
		t.Fatal(err)
	}
	want := "list 2.0.0\nfingerprint f\ngames g\nselection train\ncommit c\nprogram p\npositions 7\n"
	if b.String() != want {
		t.Errorf("run file\n%s\nwant\n%s", b.String(), want)
	}
}

func TestWriteTypesGivesEveryTypeItsCountTotalAndShare(t *testing.T) {
	var c Counts
	c.Add(setOf(pt.PhaseMiddlegame, pt.Outpost), &noSteps)
	c.Add(setOf(pt.PhaseMiddlegame), &noSteps)
	c.Add(setOf(pt.PhaseEndgame), &noSteps)
	c.Add(setOf(pt.PhaseEndgame), &noSteps)
	var b strings.Builder
	if err := WriteTypes(&b, &c); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if len(lines) != int(pt.NumTags)+1 {
		t.Fatalf("%d lines, want a header and %d types", len(lines), pt.NumTags)
	}
	if lines[0] != "bit\ttype\tcontext\tpositions\ttotal\tshare" {
		t.Errorf("header %q", lines[0])
	}
	checks := map[pt.Tag]string{
		pt.PhaseMiddlegame: "\ttrue\t2\t4\t0.500000",
		pt.Outpost:         "\tfalse\t1\t4\t0.250000",
		pt.ThinShield:      "\tfalse\t0\t4\t0.000000",
	}
	for tag, tail := range checks {
		if want := tag.String() + tail; !strings.HasSuffix(lines[tag+1], want) {
			t.Errorf("%s: line %q, want it to end %q", tag, lines[tag+1], want)
		}
	}
}

func TestWritePairsWritesRawCountsAndTheTotal(t *testing.T) {
	c := countsWith(1000, 200, 400, 120, pt.Outpost, pt.ThinShield)
	var b strings.Builder
	if err := WritePairs(&b, []Pair{c.pair(pt.Outpost, pt.ThinShield)}, c.Positions); err != nil {
		t.Fatal(err)
	}
	want := "a\tb\twith a\twith b\twith both\ttotal\toverlap\tlift\tone family\tprinted\n" +
		"outpost\tthin-shield\t200\t400\t120\t1000\t0.6000\t1.500\tfalse\ttrue\n"
	if b.String() != want {
		t.Errorf("pairs file\n%s\nwant\n%s", b.String(), want)
	}
}

func TestWriteStepsSetsEachStepBesideItsTypesPublishedCount(t *testing.T) {
	var c Counts
	var held [pt.NumSteps]bool
	steps := pt.Steps()
	last := pt.NumSteps - 1
	held[last] = true
	c.Add(setOf(steps[last].Tag), &noSteps)
	c.Add(0, &held)
	c.Add(0, &held)
	var b strings.Builder
	if err := WriteSteps(&b, &c); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if len(lines) != pt.NumSteps+1 {
		t.Fatalf("%d lines, want a header and %d steps", len(lines), pt.NumSteps)
	}
	s := &steps[last]
	want := strings.Join([]string{
		strconv.Itoa(last), s.Tag.String(), s.Clause, s.Now, s.To, strconv.FormatBool(s.Looser()), "true",
		"1", "2", "3", "0.333333", "0.666667", s.Reason,
	}, "\t")
	if lines[last+1] != want {
		t.Errorf("last step\n%q\nwant\n%q", lines[last+1], want)
	}
}
