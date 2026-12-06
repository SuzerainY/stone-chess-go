// Package bench runs the fixed benchmark whose node count fingerprints the
// engine's search.
//
// Search changes alter the node count; refactors and speed-ups do not. Every
// commit on main records it in a "Bench:" line that CI checks, and OpenBench
// reads the same "<nodes> nodes <nps> nps" line, so TestString pins its format.
package bench
