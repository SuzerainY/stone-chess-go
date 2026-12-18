//go:build !(js && wasm)

package main

import (
	"errors"
	"testing"
)

func TestOutsideABrowserRunSaysToBuildForWasm(t *testing.T) {
	if err := run(); !errors.Is(err, errNotABrowser) {
		t.Fatalf("run() = %v, want %v", err, errNotABrowser)
	}
}
