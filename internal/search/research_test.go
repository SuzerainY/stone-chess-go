package search

import "testing"

func TestASecondSearchIsCountedAndSoIsItsFailingLow(t *testing.T) {
	var r Researches
	r.record(50, 10)
	r.record(10, 10)
	r.record(-5, 10)
	if r != (Researches{Searched: 3, FailedLow: 2}) {
		t.Fatalf("second searches scoring 50, 10 and -5 over alpha 10 count %+v, want 3 with 2 failing low", r)
	}
}

func TestAddSumsSecondSearches(t *testing.T) {
	sum, one := Researches{}, Researches{Searched: 4, FailedLow: 1}
	sum.Add(&one)
	sum.Add(&one)
	if sum != (Researches{Searched: 8, FailedLow: 2}) {
		t.Fatalf("adding %+v twice gives %+v", one, sum)
	}
}
