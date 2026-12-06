// Package uci runs the Universal Chess Interface loop.
//
// This is the boundary of the engine: input is parsed and validated here and
// nowhere deeper. Unknown commands are ignored, as the protocol requires.
// Until the engine can search (roadmap Phase 2), "go" answers the null move.
package uci
