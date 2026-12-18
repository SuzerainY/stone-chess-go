//go:build !(js && wasm)

package main

import "errors"

var errNotABrowser = errors.New("stone-wasm runs only in a web worker: build it with GOOS=js GOARCH=wasm")

func run() error {
	return errNotABrowser
}
