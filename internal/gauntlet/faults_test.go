package gauntlet

import (
	"errors"
	"maps"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestParseFaultsReadsEachRecordedCause(t *testing.T) {
	text := faultsHeader + "\r\n7\tanchor\t Halogen 3.0 lost on time by 900 ms \r\n12\texternal\tthe machine slept\n"
	got, err := parseFaults(strings.NewReader(text))
	want := map[int]ruling{
		7:  {line: 2, cause: causeAnchor, reason: "Halogen 3.0 lost on time by 900 ms"},
		12: {line: 3, cause: causeExternal, reason: "the machine slept"},
	}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("parseFaults = %+v, %v; want %+v", got, err, want)
	}
}

func TestParseFaultsRefusesABadFileAndNamesTheLine(t *testing.T) {
	cases := []struct {
		text string
		want error
		line string
	}{
		{"", errFaultsHeader, ""},
		{"game\tcause\n", errFaultsHeader, ""},
		{faultsHeader + "\n7\tanchor\n", errRulingFields, "line 2"},
		{faultsHeader + "\n7\tanchor\twhy\textra\n", errRulingFields, "line 2"},
		{faultsHeader + "\n0\tanchor\twhy\n", errGameID, "line 2"},
		{faultsHeader + "\nseven\tanchor\twhy\n", errGameID, "line 2"},
		{faultsHeader + "\n7\tstone\twhy\n", errCause, "line 2"},
		{faultsHeader + "\n7\tAnchor\twhy\n", errCause, "line 2"},
		{faultsHeader + "\n7\tanchor\t \n", errNoReason, "line 2"},
		{faultsHeader + "\n7\tanchor\twhy\n8\texternal\twhy\n7\texternal\twhy\n", errRuledTwice, "line 4"},
		{faultsHeader + "\n\n", errRulingFields, "line 2"},
	}
	for _, c := range cases {
		_, err := parseFaults(strings.NewReader(c.text))
		if !errors.Is(err, errFaults) || !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.line) {
			t.Errorf("parseFaults(%q) = %v, want %v at %q", c.text, err, c.want, c.line)
		}
	}
}

func TestParseFaultsPassesOnAReadError(t *testing.T) {
	broken := errors.New("disk gone")
	_, err := parseFaults(iotest.ErrReader(broken))
	if !errors.Is(err, broken) {
		t.Errorf("parseFaults = %v, want %v", err, broken)
	}
}

func TestReadFaultsFileRecordsNothingWhenThereIsNoFile(t *testing.T) {
	got, err := readFaultsFile(filepath.Join(t.TempDir(), FaultsFile))
	if err != nil || len(got) != 0 {
		t.Errorf("readFaultsFile = %v, %v; want no records", got, err)
	}
}

func FuzzParseFaults(f *testing.F) {
	f.Add(faultsHeader + "\n7\tanchor\tlost on time\n12\texternal\tthe machine slept\n")
	f.Add(faultsHeader + "\r\n7\tstone\t\r\n")
	f.Add("game\tcause\treason\n-1\tanchor\tx\n")
	f.Fuzz(func(t *testing.T, text string) {
		rulings, err := parseFaults(strings.NewReader(text))
		if err != nil {
			return
		}
		for id, r := range rulings {
			if id <= 0 || r.line < firstDataLine || r.reason == "" || strings.TrimSpace(r.reason) != r.reason ||
				(r.cause != causeAnchor && r.cause != causeExternal) {
				t.Fatalf("game %d recorded as %+v", id, r)
			}
		}
	})
}
