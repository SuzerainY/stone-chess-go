package positions

import (
	"reflect"
	"strings"
	"testing"
)

var testStartsHead = StartsHead{Games: strings.Repeat("ab", 32), Nodes: 20_000, Seed: 1, PerPool: 7_500}

func testStartsText(t *testing.T) string {
	t.Helper()
	g := attackGame(t, attackGameNumber)
	s, ok := FirstAttack(&g, &testRecipe)
	if !ok {
		t.Fatal("the attack game gave no start")
	}
	return FormatStarts(&testStartsHead, []Start{s, s})
}

func TestAStartsFileRecordsTheScoreItUsedAndReadsBack(t *testing.T) {
	text := testStartsText(t)
	if !strings.Contains(text, "\nscore the run's recorded 20000-node search\n") {
		t.Errorf("%q does not say which score it used", text)
	}
	h, starts, err := ParseStarts(text)
	if err != nil {
		t.Fatal(err)
	}
	if again := FormatStarts(&h, starts); h != testStartsHead || again != text {
		t.Errorf("read back as %+v and %q, want %+v and %q", h, again, testStartsHead, text)
	}
}

func TestParseStartsRefusesAnythingFormatStartsDoesNotWrite(t *testing.T) {
	text := testStartsText(t)
	for name, bad := range map[string]string{
		"no head":            strings.SplitN(text, "\n", 2)[1],
		"another score":      strings.Replace(text, "recorded", "fresh", 1),
		"an unwritten space": strings.Replace(text, "draw-seed ", "draw-seed  ", 1),
		"a bad start":        text + "X 1 0 0\n",
		"no last newline":    strings.TrimSuffix(text, "\n"),
		"no starts":          testStartsHead.format(),
	} {
		if _, _, err := ParseStarts(bad); err == nil {
			t.Errorf("%s: %q was read", name, bad)
		}
	}
}

func FuzzParseStarts(f *testing.F) {
	f.Add(FormatStarts(&testStartsHead, []Start{{Pool: ThinShield, Game: 3, Score: -7}}))
	f.Fuzz(func(t *testing.T, text string) {
		h, starts, err := ParseStarts(text)
		if err != nil {
			return
		}
		if again, againStarts, err := ParseStarts(FormatStarts(&h, starts)); err != nil || again != h ||
			!reflect.DeepEqual(againStarts, starts) {
			t.Fatalf("%q read as starts that do not read back: %v", text, err)
		}
	})
}
