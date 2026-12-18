//go:build !(js && wasm)

package search

type pauser struct{}

func newPauser() pauser {
	return pauser{}
}

func (pauser) poll() {}
