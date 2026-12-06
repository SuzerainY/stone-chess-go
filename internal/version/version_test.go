package version

import (
	"strings"
	"testing"
)

func TestFullIsNameThenVersion(t *testing.T) {
	if got, want := Full(), Name+" "+String(); got != want {
		t.Fatalf("Full() = %q, want %q", got, want)
	}
}

func TestStringHasNoLeadingV(t *testing.T) {
	if got := String(); got == "" || strings.HasPrefix(got, "v") {
		t.Fatalf("String() = %q, want a non-empty version without a leading v", got)
	}
}
