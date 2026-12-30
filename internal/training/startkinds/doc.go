// Package startkinds names the positions that self-play branches from and
// that v1.0.0's attacking games started from, by reading only the board.
// It is a tool package: the engine never imports it.
//
// OppositeWings: each king on its own first two ranks, one on files a to c
// and the other on files f to h. ThinShield: a king on those files and ranks
// with at most one pawn of its own on its second or third rank and its zone's
// files, while the other side has a queen and at least two pieces attacking
// that zone, both as eval's king safety counts them. BothQueens: each side
// still has a queen. LockedCentre: at least two rams, a white pawn with a
// black pawn directly in front of it, on adjacent files from c to f, so the
// centre is closed and not only a wing, and at most one file with no pawn of
// either colour.
//
// OppositeWings is also the rule of position type kings-opposite-wings, which
// internal/positiontypes writes again without this package's evaluation
// import; the tests pin that the two agree, and that ThinShield holds wherever
// position type thin-shield does.
//
// KindOf gives a position's Kind: Attacking when both queens are on and
// OppositeWings or ThinShield holds, else Locked when LockedCentre holds,
// else Ordinary. A position that is both is Attacking.
package startkinds
