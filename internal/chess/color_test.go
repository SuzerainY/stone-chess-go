package chess

import "testing"

func TestOtherSwapsTheColours(t *testing.T) {
	if White.Other() != Black || Black.Other() != White {
		t.Fatalf("White.Other() = %v, Black.Other() = %v", White.Other(), Black.Other())
	}
}

func TestColorStringIsTheFenLetter(t *testing.T) {
	if White.String() != "w" || Black.String() != "b" {
		t.Fatalf("White = %q, Black = %q, want w and b", White.String(), Black.String())
	}
}
