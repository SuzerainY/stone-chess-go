// Package texel fits the evaluation's weights to the results of self-play
// games, the Texel method. It is a tool package: the engine never imports
// it.
//
// A Set holds labelled positions as ReadSet reads them from the lines
// internal/training/positions writes: each position's eval.Coefficients,
// White's score's slope in each tuned weight, kept sparse in float32, and
// its game's result from White's view, 1, 0.5 or 0. A position the mop-up
// scores is refused, since its values are not weights. The model's score is
// the coefficients times the weights: Evaluate's value from White's view
// before its divisions truncate, with the drawish scale fixed as the
// current weights decide it.
//
// The loss is the mean squared difference between the result and
// sigmoid(K × score), with sigmoid(x) = 1 / (1 + e^-x). FitK finds K once, on
// the current weights, by golden-section search on its logarithm, and the fit
// then keeps it fixed: with K free, a fit could stretch every weight and
// match the results as well, and the search's margins are in centipawns.
//
// A Fit is full-batch gradient descent in float64 with Adam's step, its rate
// falling linearly to zero over the epochs, from the current weights. Each
// step adds a pull of strength λ toward the starting weights, the gradient of
// λ × the squared distance, so squares a piece rarely stands on keep their
// starting values, and Fit.Results runs one fit for each λ in a fixed grid,
// rounds each, and reports its training and held-out loss. After every step
// eval.Centre moves each placement table's mean, and each mobility table's
// value at its reference count, into its piece's material, which no position
// can tell apart from them, centres the kings' tables, and moves the danger
// table so its entry for no danger is 0, since each side reads one entry and
// a constant on all of them cancels; the starting
// weights are centred once the same way, so the pull never works against it.
// Before centring, each step projects every mobility table, in each half,
// and the danger table onto the nearest non-decreasing table, by
// unweighted pool-adjacent-violators, so no fit scores more mobility or more
// danger as worse; the placement tables are never projected. Centring
// shifts a table by a constant, which keeps its order, so projecting first
// leaves the pinned entries at 0, and rounding keeps the order too.
// The positions are scored in blocks of blockSize by Fit.Workers goroutines,
// and the blocks' sums are added in order, so the fit is the same for any
// number of workers.
//
// Best is the lowest exact held-out loss among the fits whose weights pass
// every check in checks.go. The held-out loss scores only positions that
// games reach, and the search evaluates many they never do, so a square
// fitted from a few positions can drift to values no chess player would
// accept while the loss cannot see it. The checks are chess truths a fit must
// keep: the whole-position pairs in truth.go, each scored higher for the
// better side, for both castling sides; squares seen in fewer than
// thinSquare training positions stay within thinDrift of their start, a
// king's table compared by its shape since the king has no material; a rook
// is worth one to two and a half pawns more than either minor in the
// middlegame, two rooks at least a queen in the endgame, and a minor three to
// four and a half pawns there; the knight's rim is knightRimGap below its
// centre and d4, e4, d5 and e5 are each in the upper quarter of its squares,
// in both halves; and a rook on the seventh rank is at most rookSeventhCap
// above one on the first. The knight's centre asks for the upper quarter, not
// the top few squares, because outposts on the fifth and sixth ranks, such as
// e6, d6, f6 and f5, may rightly outrank d4 and e4; the bound was set after
// the first per-square fit, whose table ranked d4 thirteenth behind such
// outposts, while a stronger pull ranked it higher only by flattening the
// table back toward the rules. Material is a table's mean, over the squares
// its piece can stand on. The mobility tables have checks of their own, in
// mobilitychecks.go: a count seen in fewer than thinSquare training positions
// stays within thinCountDrift of its start; a table falls from one count to
// the next by at most mobilityDip, and only where either count is that
// thinly seen; and each table's span, its largest value less its smallest,
// stays within mobilitySpans for its piece and half. A trapped piece has no
// bound of its own on these tables: whole positions in truth.go check it
// instead, a back-rank knight that one enemy pawn's advance cages, on each
// wing, and a bishop caged on a7 or h7. Set.Occupancy counts, from each
// piece's own side, how often a piece stands on each square in the training
// positions, and how often a mobile piece has each mobility count.
// DescribeMobility reports each mobile piece's mean count in the training
// positions beside its reference count, marked far when they differ by more
// than farFromTypical, for information.
// The danger table's checks are in dangerchecks.go: a count of danger units
// seen in fewer than thinSquare training sides stays within thinDangerDrift
// of its start; the table falls from one count to the next by at most
// dangerDip, and only where either count is that thinly seen, so more danger
// never scores as safer; and the greatest danger is at most dangerCeiling.
// Set.Occupancy counts each side's danger units too, and DescribeDanger
// reports them. Its own truth pairs, kingSafetyPairs, are two attacks on a
// castled king, one on each wing, against the same pieces placed quietly,
// checked as king-safety truth. The base's truth pairs include four pawn
// shelters in front of a castled king, two on each wing: an intact g- or b-pawn
// against one two ranks up, and exf3 or dxc3 against gxf3 or bxc3. The shelters
// were written before the pawn-shelter term's first fit, and the reference
// engine prefers each better side by at least 30 cp. For information only,
// never as a check, texel-fit reports for every pull the margins of the pairs
// in informationPairs, and, through DangerReviews, each count from
// firstReviewed to lastReviewed that the fit cut below half its start, which
// the grandmaster consultant reviews before an STC.
// The pawn-structure checks are in pawnchecks.go: every weak-pawn weight is
// at most 0 in both halves, and in the middlegame an unopposed isolated or
// backward pawn scores at most its opposed one. Its own truth pairs,
// pawnStructurePairs, are two backward pawns against the same pawn beside
// its neighbour and two pairs of isolated pawns against connected ones,
// checked as pawn-structure truth; two pawn endings with doubled pawns are
// information pairs. Set.Occupancy counts the sides showing each defect,
// and DescribePawnDefects reports them.
// The rook-files check is in rookchecks.go: in each half a rook on an open
// file scores at least one on a half-open file, which scores at least 0. Its
// truth pairs are the base's four open-file pairs, a rook on an open file
// against one behind its own pawn and rooks doubled on an open file against
// a rook buried in the corner, on each wing; two rooks on a half-open file
// against one in the corner are information pairs. Set.Occupancy counts the
// sides with a rook on each kind of file, and DescribeRookFiles reports them.
//
// A Term is a group of weights a fit can add to the rest, the base, with
// the checks that belong to it; Danger is the danger table, with its three
// table checks and its truth pairs, PawnStructure the ten weak-pawn
// weights, with their order check and truth pairs, and RookFiles the four
// rook-file weights, with their order check. A Scope says which
// weights a fit moves and which checks judge it. Whole moves every weight
// and runs every check. WithoutTerm, the first of a new term's two stages,
// starts with the term's weights at 0 and freezes them there, and runs every
// check but the term's own, since a term at 0 cannot pass them; the base's
// own checks, its truth pairs among them, still run. TermAlone, the second,
// starts from the first stage's chosen weights with the term's put back at
// their committed values, which for a term not yet fitted are its declared
// start, moves only the term's weights, and runs every check. Each stage
// chooses its pull by the rule above, so the pull toward the start, the pull
// that bounds the base's drift, no longer bounds the new term too, and the
// term's gain is the base stage's chosen held-out loss less the new stage's.
//
// A weight eval.Pinned names, a mobility table's entry at its reference
// count or the danger table's entry for no danger, has its gradient masked
// to 0, so a fit never moves it from the 0 that centring gives it, and
// material, or for danger nothing, carries that value instead.
//
// ExactLoss scores the same lines through Trace.Evaluate instead, the
// evaluation's own integer arithmetic with its truncations, for the one
// figure kept on record: the chosen weights' held-out loss.
//
// GoSource writes a set of weights as internal/eval's weightvalues.go, in
// gofmt's form, which a test holds equal to the committed file for the
// current weights.
package texel
