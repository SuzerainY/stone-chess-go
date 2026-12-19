// Stone-wasm is the engine's entry point in a browser: built with GOOS=js
// GOARCH=wasm, it runs in a dedicated web worker under Go's wasm_exec.js and
// speaks the same UCI as cmd/stone, through the worker's messages instead of
// stdin and stdout.
//
// Each message event's data is passed to the UCI loop as one or more lines, in
// the order the events arrive. Data that is not a string becomes a line UCI
// ignores, such as "<number: 5>", as js.Value.String gives it. Each line the
// engine writes is posted back with postMessage as one string, without its
// newline.
//
// Stone listens from the moment go.run starts it: the call runs main until it
// waits for its first line, and Stone's listener is in place when the call
// returns. A worker script that receives messages before then holds them and
// dispatches them again after go.run returns. "quit" ends the loop: Stone
// removes its listener and exits, and the promise go.run returned resolves.
//
// A command reaches the engine during a search because every wasm search
// pauses for the browser every 16 ms (internal/search). Built for any other
// target, stone-wasm only reports that it runs in a browser.
package main
