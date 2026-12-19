package main

import "log"

func main() {
	log.SetFlags(0)
	log.SetPrefix("stone-wasm: ")
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
