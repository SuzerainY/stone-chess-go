package uciclient

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseInfoReadsEachField(t *testing.T) {
	seven := Score{value: 7}
	cases := []struct {
		text string
		want info
	}{
		{"depth 12", info{multiPV: 1, line: Line{Depth: 12}}},
		{"seldepth 30", info{multiPV: 1, line: Line{SelDepth: 30}}},
		{"nodes 18446744073709551615", info{multiPV: 1, line: Line{Nodes: 1<<64 - 1}}},
		{"time 1500", info{multiPV: 1, line: Line{Time: 1500 * time.Millisecond}}},
		{"multipv 256", info{multiPV: 256}},
		{"score cp -35", info{multiPV: 1, scored: true, line: Line{Score: Score{value: -35}}}},
		{"score mate 4", info{multiPV: 1, scored: true, line: Line{Score: Score{mate: true, value: 4}}}},
		{"score cp 7 lowerbound", info{multiPV: 1, scored: true, bound: lowerBound, line: Line{Score: seven}}},
		{"score cp 1 lowerbound score cp 2", info{multiPV: 1, scored: true, line: Line{Score: Score{value: 2}}}},
		{"score cp 7 upperbound", info{multiPV: 1, scored: true, bound: upperBound, line: Line{Score: seven}}},
		{"pv e2e4 e7e5", info{multiPV: 1, line: Line{PV: []string{"e2e4", "e7e5"}}}},
		{"pv", info{multiPV: 1}},
		{"nps 1 hashfull 2 tbhits 3 cpuload 4 currmove e2e4 currmovenumber 5 depth 6", info{
			multiPV: 1, line: Line{Depth: 6},
		}},
		{"wdl 120 830 50", info{multiPV: 1, line: Line{WDL: WDL{Win: 120, Draw: 830, Loss: 50}, HasWDL: true}}},
		{"string depth 9 score cp 1", info{multiPV: 1}},
		{"depth 3 refutation d1h5 g6h5", info{multiPV: 1, line: Line{Depth: 3}}},
		{"depth 3 currline 1 e2e4", info{multiPV: 1, line: Line{Depth: 3}}},
		{"foo 12 depth 4 bar", info{multiPV: 1, line: Line{Depth: 4}}},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			got, err := parseInfo(strings.Fields(c.text))
			if err != nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("parseInfo(%q) = %+v, %v; want %+v", c.text, got, err, c.want)
			}
		})
	}
}

func TestParseInfoRejectsMalformedValues(t *testing.T) {
	cases := []string{
		"depth", "depth deep", "depth -1", "seldepth 2147483648", "nodes 18446744073709551616",
		"time -5", "time 1099511627776", "multipv 0", "multipv 257", "score", "score cp", "score wdl 1",
		"score cp x", "score mate 2147483648", "nps", "wdl 1 2", "wdl 1 -2 3", "wdl 1 2 x", "currmove",
	}
	for _, text := range cases {
		t.Run(text, func(t *testing.T) {
			if got, err := parseInfo(strings.Fields(text)); !errors.Is(err, ErrProtocol) {
				t.Errorf("parseInfo(%q) = %+v, %v; want ErrProtocol", text, got, err)
			}
		})
	}
}

func formatInfo(in *info) string {
	fields := []string{
		"depth", strconv.Itoa(in.line.Depth),
		"seldepth", strconv.Itoa(in.line.SelDepth),
		"multipv", strconv.Itoa(in.multiPV),
		"nodes", strconv.FormatUint(in.line.Nodes, 10),
		"time", strconv.FormatInt(in.line.Time.Milliseconds(), 10),
	}
	if in.scored {
		fields = append(fields, "score", scoreText(in.line.Score))
	}
	if in.bound != exactBound {
		fields = append(fields, map[bound]string{lowerBound: "lowerbound", upperBound: "upperbound"}[in.bound])
	}
	if in.line.HasWDL {
		w := in.line.WDL
		fields = append(fields, "wdl", strconv.Itoa(w.Win), strconv.Itoa(w.Draw), strconv.Itoa(w.Loss))
	}
	if len(in.line.PV) > 0 {
		fields = append(append(fields, "pv"), in.line.PV...)
	}
	return strings.Join(fields, " ")
}

func scoreText(s Score) string {
	if n, mate := s.Mate(); mate {
		return "mate " + strconv.Itoa(n)
	}
	n, _ := s.CP()
	return "cp " + strconv.Itoa(n)
}

func FuzzParseInfo(f *testing.F) {
	for _, seed := range []string{
		"depth 20 seldepth 31 multipv 1 score cp 34 nodes 1000000 nps 1500000 hashfull 120 time 666 pv e2e4 e7e5",
		"depth 9 multipv 2 score mate -3 upperbound nodes 5 time 0 pv d2d4",
		"string hello world",
		"currmove e2e4 currmovenumber 1",
		"depth 5 wdl 100 800 100 score cp 0 lowerbound",
		"multipv 0", "score mate", "depth", "pv",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		in, err := parseInfo(strings.Fields(text))
		if err != nil {
			if !errors.Is(err, ErrProtocol) {
				t.Fatalf("parseInfo(%q) = %v, which does not wrap ErrProtocol", text, err)
			}
			return
		}
		formatted := formatInfo(&in)
		again, err := parseInfo(strings.Fields(formatted))
		if err != nil || !reflect.DeepEqual(again, in) {
			t.Fatalf("parseInfo(%q) = %+v, but its formatting %q parses to %+v, %v", text, in, formatted, again, err)
		}
	})
}
