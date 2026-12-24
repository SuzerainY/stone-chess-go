// Package labelstats counts how a labelled self-play run's searches ended, so
// the test run can tell whether the hard node cap cuts too many labels before
// labelling starts. It is a tool package: the engine never imports it.
//
// NewStats refuses a run without labels. Stats reads every label of every game, ply-cap games and branches
// included, and puts it in each Group whose rule it meets: all labels; the
// bands of eval.Phase 0 to 3, 4 to 9, 10 to 17 and 18 to 24, and phase 0, a
// pure pawn ending, on its own; and four kinds of position rich in checks,
// each on its own and then together: the side to move is in check; a queen
// ending, where neither side has a knight, bishop or rook and at least one
// queen stands; the game gives check on at least ChecksAhead of the
// AheadPlies plies that follow, counting a ply's move as checking when the
// position after it is in check; and the side to move has at least
// CheckingMoves legal moves that give check. For each group it counts the
// labels, those the cap cut, those with the repetition flag, and the labels
// by depth, from which Text writes the median depth and the tenth percentile,
// the depth that a tenth of the labels fall below.
package labelstats
