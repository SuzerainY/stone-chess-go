package positiontypes

import "testing"

func TestAnswerIgnoresTheCastlingField(t *testing.T) {
	var tagger Tagger
	plain := tagger.Answer("rk2r3/pppppppp/8/8/8/8/PPPPPPPP/RK2R3 w - - 0 1", false)
	for _, fen := range []string{
		"rk2r3/pppppppp/8/8/8/8/PPPPPPPP/RK2R3 w EAea - 0 1",
		"rk2r3/pppppppp/8/8/8/8/PPPPPPPP/RK2R3 w KQkq - 0 1",
	} {
		a := tagger.Answer(fen, false)
		if a.Err != nil || a.Types != plain.Types {
			t.Errorf("%s: %q, %v; without the castling field %q", fen, a.Types, a.Err, plain.Types)
		}
	}
}

func TestAPositionWhoseSideToMoveIsInCheckIsNotCovered(t *testing.T) {
	var tagger Tagger
	for _, prove := range []bool{false, true} {
		a := tagger.Answer("4k3/8/8/8/8/8/8/4K2q w - - 0 1", prove)
		if !a.NotCovered || a.Err != nil || a.Types != 0 || len(a.Proofs) != 0 {
			t.Errorf("prove %v: %+v, want not covered and no types", prove, a)
		}
	}
}

func TestAnAnswerWithAndWithoutProofNamesTheSameTypes(t *testing.T) {
	var tagger Tagger
	for _, e := range allExamples(t) {
		plain, proved := tagger.Answer(e.fen, false), tagger.Answer(e.fen, true)
		if plain.Types != proved.Types || plain.Types == 0 || len(proved.Proofs) == 0 || len(plain.Proofs) != 0 {
			t.Errorf("%s: %q without proof, %q with", e.fen, plain.Types, proved.Types)
		}
	}
}

func TestALineThatIsNotAFENIsAnsweredWithItsError(t *testing.T) {
	var tagger Tagger
	for _, line := range []string{"", "not a fen", "8/8/8/8/8/8/8/8 w - - 0 1"} {
		if a := tagger.Answer(line, true); a.Err == nil || a.NotCovered || a.Types != 0 {
			t.Errorf("%q: %+v, want an error", line, a)
		}
	}
}

func TestAnErrorGivesTheReasonAndQuotesNoCopyOfTheLine(t *testing.T) {
	var tagger Tagger
	for _, c := range []struct{ line, reason string }{
		{"not a fen", "3 fields: wrong number of fields"},
		{"", "0 fields: wrong number of fields"},
		{"rk2r3/pppppppp/8/8/8/8/PPPPPPPP/RK2R3 x HAha - 0 1", `"x": invalid side to move`},
	} {
		a := tagger.Answer(c.line, false)
		if a.Err == nil || a.Err.Error() != c.reason {
			t.Errorf("%q: error %v, want %q", c.line, a.Err, c.reason)
		}
	}
}
