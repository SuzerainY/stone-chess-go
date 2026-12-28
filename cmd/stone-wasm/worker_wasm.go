//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/SuzerainY/stone-chess-go/v2/internal/uci"
)

func run() error {
	return serve(js.Global())
}

func serve(scope js.Value) error {
	lines := newLineQueue()
	receive := js.FuncOf(func(_ js.Value, args []js.Value) any {
		lines.push(args[0].Get("data").String())
		return nil
	})
	defer receive.Release()
	scope.Call("addEventListener", "message", receive)
	defer scope.Call("removeEventListener", "message", receive)
	out := &lineWriter{post: func(line string) { scope.Call("postMessage", line) }}
	return uci.New(lines, out).Run()
}
