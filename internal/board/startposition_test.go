package board

import "testing"

func TestStartPositionEqualsTheParsedStartFEN(t *testing.T) {
	if got, want := StartPosition(), mustParse(t, startFEN); got != want {
		t.Fatalf("StartPosition() = %q, want %q", got.FEN(), want.FEN())
	}
}
