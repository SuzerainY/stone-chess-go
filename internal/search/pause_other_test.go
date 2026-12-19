//go:build !(js && wasm)

package search

import (
	"reflect"
	"testing"
)

func TestThePauserAddsNothingToTheSearcherOutsideTheBrowser(t *testing.T) {
	if size := reflect.TypeFor[pauser]().Size(); size != 0 {
		t.Fatalf("the native pauser is %d bytes, want 0", size)
	}
	searcher := reflect.TypeFor[Searcher]()
	if last := searcher.Field(searcher.NumField() - 1); last.Type.Size() == 0 {
		t.Fatalf("the Searcher ends with the empty field %s, which Go pads to a word", last.Name)
	}
}

func TestPollingThePauserOutsideTheBrowserReturnsAtOnce(t *testing.T) {
	p := newPauser()
	if allocs := testing.AllocsPerRun(100, p.poll); allocs != 0 {
		t.Fatalf("a poll allocates %v times", allocs)
	}
}
