package positiontypes

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
)

var thisList = sync.OnceValues(ThisList)

func listForTest(t *testing.T) *List {
	t.Helper()
	list, err := thisList()
	if err != nil {
		t.Fatal(err)
	}
	return &list
}

func answerLines(t *testing.T, input string, o Options) ([]string, int) {
	t.Helper()
	var out strings.Builder
	unreadable, err := AnswerLines(strings.NewReader(input), &out, listForTest(t), o)
	if err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		return nil, unreadable
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n"), unreadable
}

func TestEveryLineIsAnsweredInOrderAndABadOneDoesNotStopTheRest(t *testing.T) {
	input := "bad\r\n" + sampleFEN + "\n4k3/8/8/8/8/8/8/4K2q w - - 0 1\n" + sampleFEN
	lines, unreadable := answerLines(t, input, Options{JSON: true})
	if unreadable != 1 || len(lines) != 4 {
		t.Fatalf("%d unreadable, %d answers:\n%s", unreadable, len(lines), strings.Join(lines, "\n"))
	}
	for i, want := range []string{`"error"`, `"types"`, `"not_covered"`, `"types"`} {
		if !strings.Contains(lines[i], want) {
			t.Errorf("answer %d has no %s: %s", i, want, lines[i])
		}
	}
}

func TestABlankLineIsAnsweredAsAnErrorSoAnswersLineUpWithLines(t *testing.T) {
	lines, unreadable := answerLines(t, sampleFEN+"\n\n"+sampleFEN+"\n", Options{})
	want := []string{sampleFEN, "", sampleFEN}
	answers := []string{}
	for _, line := range lines[1:] {
		if !strings.HasPrefix(line, " ") {
			answers = append(answers, line)
		}
	}
	blankAnswered := slices.Contains(lines, "  error: 0 fields: wrong number of fields")
	if unreadable != 1 || !slices.Equal(answers, want) || !blankAnswered {
		t.Errorf("%d unreadable, answers %q:\n%s", unreadable, answers, strings.Join(lines, "\n"))
	}
}

func TestTheTextAnswersStartWithTheListsVersionAndFingerprint(t *testing.T) {
	fingerprint, err := Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	lines, _ := answerLines(t, sampleFEN+"\n", Options{})
	if lines[0] != "position types "+Version+" "+fingerprint || lines[1] != sampleFEN {
		t.Errorf("got %q", lines[:2])
	}
}

type jsonLine struct {
	Types []struct {
		Name  string            `json:"name"`
		Proof []json.RawMessage `json:"proof"`
	} `json:"types"`
	Error string `json:"error"`
}

func namesOf(t *testing.T, line string) (string, bool) {
	t.Helper()
	var a jsonLine
	if err := json.Unmarshal([]byte(line), &a); err != nil {
		t.Fatalf("%q is not JSON: %v", line, err)
	}
	var names []string
	proved := len(a.Types) > 0
	for _, ty := range a.Types {
		names = append(names, ty.Name)
		proved = proved && len(ty.Proof) > 0
	}
	return strings.Join(names, " "), proved
}

func TestJSONProofsGiveBothSidesAndEachMovesPieceAndSquares(t *testing.T) {
	fens := "8/1kp5/1p3Q2/3q4/8/K7/PB2r3/8 b - - 0 1\nr3k2r/1bp2ppp/2pp4/p3Pn2/Q1P5/7q/PP1PPK2/RNB3R1 b - - 0 1\n"
	lines, _ := answerLines(t, fens, Options{JSON: true, Proof: true})
	for _, want := range []string{
		`{"piece":"queen","from":"d5","to":"d3"}`,
		`{"what":"points","white":31,"black":32,"value":1,"max":1,` +
			`"scale":"pawns count 1, knights and bishops 3, rooks 5, queens 9"}`,
		`{"role":"attacks","piece":"knight","from":"f5","squares":["e3","g3"]}`,
	} {
		if !strings.Contains(strings.Join(lines, "\n"), want) {
			t.Errorf("no %s in\n%s", want, strings.Join(lines, "\n"))
		}
	}
}

func FuzzAnswerLines(f *testing.F) {
	for _, e := range readExamples(f, "cases.txt") {
		f.Add(e.fen)
	}
	f.Add("bad\n\n" + sampleFEN + "\r\n")
	f.Add("rk2r3/pppppppp/8/8/8/8/PPPPPPPP/RK2R3 w HAha - 0 1")
	f.Fuzz(func(t *testing.T, input string) {
		plain, _ := answerLines(t, input, Options{JSON: true})
		proved, _ := answerLines(t, input, Options{JSON: true, Proof: true})
		if len(plain) != len(proved) {
			t.Fatalf("%d answers without proof, %d with", len(plain), len(proved))
		}
		for i := range plain {
			names, _ := namesOf(t, plain[i])
			provedNames, everyTypeProved := namesOf(t, proved[i])
			if names != provedNames || names != "" && !everyTypeProved {
				t.Fatalf("answer %d: %q without proof, %q with", i, names, provedNames)
			}
		}
	})
}
