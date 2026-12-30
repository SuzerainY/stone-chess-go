// Package search owns the search: iterative-deepening negamax alpha-beta,
// as a principal variation search (PVS), with a quiescence search, over a
// board.Position, scored by the embedded net, nnue.Embedded, through the
// Searcher's own nnue.Stack, which every make and unmake below the root goes
// through. The net's score is clamped to ±netScoreLimit, far below
// MateBound, so no evaluation reads as a mate and the scores between are
// left for tablebase wins. A position where one side has only its king and
// the other has mating material is scored by eval.KnownWin instead of the
// net, under the same clamp, because the net has no pull toward the mate:
// v2.0.0 drew 43 of 500 won king and queen against king starts at 20,000
// nodes. The cheap eval.HasBareKing test comes first, so other positions pay
// only for it. A side to move with no legal move there scores the mate or the
// stalemate it is, at the ply limit too.
//
// A Searcher is built once and reused. It holds one move list to generate
// into, the root's own move list, a frame for every ply, the history table, the
// principal-variation tables, the transposition table and the net's stack, so a
// search allocates nothing. Search makes and unmakes moves in the caller's
// position and leaves it exactly as it was. It reports each completed depth
// through the function given to NewSearcher; Info.PV is a view into the
// Searcher's table, valid only during that call.
// search knows nothing of UCI or of the clock.
//
// Every node below the root, quiescence nodes included, runs the checks in
// the order of docs/roadmap.md, Phase 2: the ply limit (MaxPly, where the
// position is evaluated), then board's IsDraw, then, in the main search, the
// transposition table, the node's assessment, reverse futility pruning, the
// null move, then the moves.
// A main-search node at depth 0 is a quiescence node. A side with no legal move in the main search
// is mated, scoring -Mate plus the ply, or stalemated, scoring
// Draw. The root is never asked IsDraw, so it always returns a searched move
// when one exists; Result.Best is the zero move only when the root has no
// legal move. Mate scores count from the root, so a shorter mate scores
// higher, and MateIn turns one into moves for UCI.
//
// Quiescence searches board's GenerateNoisy moves: captures, promoting only
// to a queen, and quiet queen promotions. The side to move may stand pat on
// its evaluation, and the node's best score starts there. Before the order is
// filled, it drops every capture whose static exchange evaluation (SEE) is
// below zero; a promotion, capturing or not, is kept whatever its exchange.
// On the bench this cut the nodes beyond the horizon from 52% of all nodes to
// 25%. In check there is no stand-pat and nothing is dropped: every legal
// evasion is searched, losing captures and underpromotions included, and a
// side with none is mated, so a mate in N can be found at depth 2N-1. Late
// move reductions and forward pruning can delay it. Reverse futility pruning
// fires at the mating side's own nodes, so it can hide a mate while the last
// mating node, at ply 2N-2, has L plies or fewer left, where L is the deepest
// forward-pruning limit. A test holds the search to every mate of the mate
// suite by depth 2N+L+1, 2N+7 today, and to keeping it once found. Stalemate
// is not detected in quiescence. Its depth is bounded by the material on the
// board, and MaxPly still guards it. Quiescence asks the whole of IsDraw, not only the
// insufficient-material rule: after a capture the repetition scan reaches
// back no plies, so the fifty-move and repetition checks cost about 1% of
// search time, within measurement noise, and checks through quiet evasions
// are scored by the same rules as the main search.
//
// see(p, m, threshold) reports whether the exchange that m starts on its
// target square gains at least threshold for the side to move. It is the
// threshold form: it never computes the exchange's value, and stops as soon
// as the answer is known. Each side in turn either stops or captures with
// its least valuable attacker, the lowest square first among pieces of one
// type. The values are search's own, not eval's: pawn 100, knight and bishop
// 300 each, rook 500, queen 900. A bishop and a knight are equal, so trading
// one for the other is not a losing capture. The king captures last, and
// only when no enemy piece attacks the square. Its value is 0, because a
// legal king move never steps into an attack, so a king's own capture scores
// its victim at once. Lifting the king could uncover only a slider on the
// line through it to the square, which would be giving check, and no capture
// in the exchange can open that line: the piece that opened it would have to
// pass through the king.
//
// The move's kind shifts the first gain and risk through a table, with no
// branch per kind: en passant gains a pawn on an empty square and lifts the
// victim off its own square, so a rook behind it on the file then attacks;
// a promotion gains and risks the promoted piece in place of the pawn; and
// castling, the king taking its own rook, cancels the rook and scores 0, as
// the king's value is 0. When the victim is worth at least the capturer, the
// first two comparisons decide and no attacker is generated. Otherwise each
// capture lifts the capturer from the occupancy passed to board's
// AttackersTo, which uncovers the sliders behind it, batteries included.
// Pins are ignored: a pinned piece counts as an attacker, and a test says
// so. A pawn recapturing on the last rank counts as a pawn.
//
// A test checks see against an exchange minimax on positions from random
// playouts, from every legal move except castling and promotions: each side
// in turn stands pat or captures with its least valuable attacker, and the
// king captures only when no enemy piece attacks the square with the king
// lifted. The minimax shares SEE's blind spots, pins and promoting
// recaptures. Taking with the least valuable attacker first is not always
// best, because a cheaper capturer can uncover an enemy slider: trying every
// order changed the value of 88 of the test's 718,469 moves. A test pins one
// such case.
//
// Moves are searched in the roadmap's order: the transposition table's move;
// the previous iteration's principal-variation move along that variation,
// second when the two differ; captures by MVV-LVA (most
// valuable victim, then least valuable attacker), with captures that promote
// to a queen first; quiet queen promotions; the ply's first killer move,
// then its second; the other quiet moves by their history, highest first;
// below the root and out of check, losing captures, those whose SEE is
// below zero, by MVV-LVA;
// underpromotions, capturing or not, last. En passant is a pawn taking a pawn. The key is a
// sum of two table lookups, one by victim and attacker and one by move kind
// and promotion, so ordering has no branch per class. A castling move is the
// king taking its own rook on the board, so its kind key cancels the king
// takes rook capture key and it orders as a quiet move. Any later rule that
// asks whether a move is a capture uses board's IsCapture, never the piece
// on the target. Each move's key, its generation index and the move are
// packed into one integer, and the largest is picked lazily before each move
// is searched, so a cut-off pays only for the moves it searched, and moves
// with equal keys keep the order of generation. Of moves that score the
// same, the first searched is kept.
//
// Below the root, the main search adds its moves in stages, so a node that
// cuts off early never generates or scores the moves it doesn't reach. The
// table's move and then the variation's move come first, each only if
// board's IsLegal accepts it here, so a move from a colliding entry is never
// made; then GenerateNoisy's captures and queen promotions; then
// GenerateQuiet's quiet moves, castling and underpromotions, scored by a
// quiet scorer built when that stage starts. Each stage leaves out the two
// hinted moves and appends to the same order with the same keys, so a move's
// index, which LMR reads, counts every move searched at the node, and with
// the history unchanged the stages pick exactly the order of one full list,
// move for move, which a test checks. The history is read when the quiet
// stage starts, after the captures' subtrees have taught it, and that is the
// only way the stages change the search. A node has no legal move only when
// every stage has added none. Once LMP or SEE pruning starts at a node, it
// also acts on each stage added after, so the same moves are skipped as from
// one list.
//
// Out of check, a capture is tested for a losing exchange only when the
// picker is about to return it, so a node cut off by an earlier capture
// computes no SEE for the rest. A capture whose SEE is below zero is set
// aside, its key lowered by losingCaptureDrop to sit below every quiet move
// and above every underpromotion, and the picker picks again. Only keys in
// the plain capture band are tested: the hinted moves, queen promotions,
// capturing or not, and every key in check lie outside it, so a hinted
// losing capture is still searched first. The set-aside entries wait at the
// top of the order's own array and return to the order when the quiet stage
// is added, which is when the noisy moves are used up, so no capture can be
// set aside after them. The order and the set-aside entries together never
// hold more than the node's legal moves, at most 218, and the array holds
// board.MaxMoves, 512, so neither end needs a guard. A test checks that the
// picker yields exactly the order of one full list keyed with SEE up front.
// The root, whose moves are an argument, and quiescence fill one
// full list; there the table's and the variation's moves only raise the key
// of a generated move that equals them.
//
// A quiet move is one that neither captures nor promotes; castling is quiet.
// The two lookups give every quiet move, and only a quiet move, the key 0,
// and only then are the killers and the history asked. When a quiet move
// causes a beta cutoff in the main search, it becomes the ply's first killer
// and the first becomes the second, unless it is the first already. Its
// history entry, indexed by the side to move and its from and to squares,
// is rewarded by delta = min(depth squared, 400), and every quiet move
// searched before it at that node is penalised by the same delta. An entry
// moves by 32 delta less entry times |delta| / 512, so it stays within
// ±16384, historyLimit. A capture's cutoff changes neither. One constant,
// quietScoreLimit, the sum of the history terms' limits, bounds a quiet
// move's score; the killers' keys sit just above it, and every other key
// is a multiple of it, so a new history term widens every band and changes
// nothing else. A test checks that the bands stay in order and fit the key.
// Quiescence orders its quiet evasions the same way and teaches nothing.
// Killers are cleared when a search starts, because a ply's killers in the
// last search belong to positions two plies away; the history is kept
// through a game and cleared by NewGame.
//
// A ply's frame holds what the node at that ply keeps while its children are
// searched: its ordered moves, its killers, whether a null move reached it,
// whether the side to move is in check, and its static evaluation. A
// main-search node that the table does not cut off, and the root, assess
// themselves once, so every pruning rule reads the same check and evaluation,
// and a later rule can read an ancestor's: every ancestor of a main-search
// node is a main-search node that assessed itself. The evaluation is computed
// eagerly, since reverse futility pruning reads it at almost every assessed
// node. A side in check has no static evaluation: its frame holds noEval,
// -Infinity, below every beta, so a rule that prunes when the evaluation
// reaches beta fails in check with no test of its own. A rule that prunes
// when the evaluation stays below alpha must test the check itself. The
// table does not store the evaluation: its record has no free bits.
// Quiescence nodes use their frame for the ordered moves only. A search
// clears only the killers: the ordered moves, the check and the evaluation
// are written before they are read, and the null-move flag is cleared after
// every null search.
//
// The frame also says whether the node is improving: not in check, with a
// static evaluation strictly above the reference two plies up, the last time
// the same side was to move. A node hands its grandchildren its own
// evaluation as their reference, or, in check, the evaluation of its own
// grandparent, so below a node in check a node compares with four plies up.
// Where that is in check too, or lies before the root, there is no
// reference, noEval, and the node is improving. The two frames before the
// root are sentinels holding noEval, written once by NewSearcher and never
// assessed, so the first plies need no test of their own: frames are reached
// through frameAt, two places on. The reference is copied when a node
// assesses itself, so a grandchild never reads a frame that another line
// has since rewritten. The null move's child is a main-search node whenever
// its depth is above zero, so it keeps its evaluation for its grandchildren,
// which compare with the side that passed. Improvement is an index of 0 or
// 1, not a flag, so the rules that read it index their tables with it
// instead of branching. Late move reductions, LMP and reverse futility
// pruning each hold a row for each value: a node that is not improving
// reduces more and skips quiet moves sooner, and one that is improving fails
// high on a smaller margin. The null move does not read it. The comparison
// uses the evaluation as the net gives it, clamped: a scale of the score by the
// halfmove clock must not feed it, or a long ending would read as never
// improving.
//
// The move loop picks the next move, makes it, searches the child, unmakes
// it, and then raises the best score, alpha and the variation, stopping at
// beta. The search is a PVS. A PV node is one whose window (alpha, beta) is
// wider than one point; every other node has a zero window, beta = alpha +
// 1. The first move is searched with the node's window and every later move
// with a zero window at alpha, the scout, which only asks whether it beats
// alpha. A later move that does, and scores below beta, is searched again
// with the window (alpha, beta), which gives its exact score and its line.
// At a zero-window node the scout is the node's own window, so nothing is
// ever searched twice there. A scout that reaches beta cuts off at once, on
// its fail-soft score, and a second search that fails low leaves the best
// move and the variation as they were. A search interrupted by the stop or a
// limit returns a draw, which may lie inside the window, so an interrupted
// scout is never searched again: the node limit stays exact. The root is
// always a PV node, its window being wider than one point, so the same loop,
// searchInOrder, serves it. The loop returns the best score and move, and
// its caller stores them in the table. The root's moves are generated once
// per search and given to root at each depth, so root can search any part of
// the list. Make, the scout and unmake stay in the loop rather than in a
// helper: with them inlined, the helper costs more than the compiler's
// profile-guided inlining budget, so it would add a call at every node. The
// second search, which also counts itself, is a helper, and so is the
// full-depth search that checks a reduction: each runs at a small share of
// the nodes. Picking the next move is a helper too, pick, which calls
// restock only when a stage runs out, and so is childDepth, which gives each
// move its depth.
//
// From depth 5 a depth starts with an aspiration window, the last completed
// depth's score ± 30, instead of the full window: a narrower window cuts off
// more, and the last score is a good guess. Shallower depths cost little and
// their scores jump the most. The half-width must exceed 20, what the tempo
// bonus alone can move the score by when the side to move at the leaves
// changes. When the last score is a mate, for either side, the window is
// full, so a mate gets its exact distance or none. A score strictly inside
// the window is exact and completes the depth. A score on an edge or beyond
// it is a fail, which is only a bound, and the depth is searched again,
// always at its full depth. Only the side that failed widens, from the same
// centre: to 120, then to the full width, passing straight to the first of
// these that holds the failing score, so a mate opens its side at once.
// Neither side ever narrows and a fully open side cannot fail, so a depth
// takes at most five searches.
//
// A fail is not reported, changes no result and proves no mate: only a
// completed depth does. So a search interrupted while it searches a depth
// again keeps the last completed depth's move, score and line, even after a
// fail high found a better move. Whether the search was interrupted is asked
// before its score is read, because the draw an interrupted search returns
// may lie outside the window. After a fail high the next search starts with
// the move that failed high, which the table now holds; after a fail low,
// which names no move, with the table's older move, the last completed
// depth's best unless another move failed high in between. Nothing is
// cleared between the searches of a depth, and the table's generation
// advances once for them all. The Searcher reads the first depth and the
// widths through a pointer, which tests set to tiny windows: with them, and
// with the table, the reductions and every pruning off, each depth still
// scores exactly as plain alpha-beta with the same check extension.
//
// Below the root, a node in check searches its evasions at its own depth
// instead of one ply less: the check extension. It applies from ply 1 up to,
// not including, ply 2D, where D is the iteration's depth, so a run of checks
// can at most double the depth and a perpetual cannot run the search to
// MaxPly. The node itself keeps its depth: the table stores and probes it at
// the depth it was given, and only its children are deeper. Evasions are never
// reduced, and neither reverse futility pruning, the null move, LMP nor SEE
// pruning acts at a node in check, so it searches every evasion at its own
// depth. The root is not extended, being searched at the depth asked for. The
// Searcher counts the nodes it extends, and Extended reports the count of the
// last search.
//
// Late move reductions (LMR) search a late quiet move less deeply first. A
// move is reduced only when every rule holds: the node's depth is at least 3;
// the move is the fourth or later in the node's order, counting every move
// searched there, the table's and the previous variation's moves and the
// captures included; the move is quiet and not a killer; and the node is not
// in check. A quiet check is reduced like any other quiet move: its child is
// extended if it is in check, so LMR never asks whether the move gives check
// and never looks at the child. The move's class is read from its order key
// with one unsigned comparison: only a quiet move's history key lies within
// ±quietScoreLimit, and the table's and the variation's moves, captures, en
// passant, promotions, underpromotions included, and the killers are all keyed
// outside it. Castling is quiet, so it can be reduced. The reduction is r =
// floor(0.5 + ln(depth) × ln(index + 1) / 2.5), from a table by depth and
// index built once, whose rows below depth 3 and columns below index 3 are
// zero. A node that is not improving reduces one ply more, only inside the
// formula's cells, where r is already at least 1: outside them it would turn a
// move at depth 1 into a search one ply deeper. A PV node, the root included,
// then reduces one ply less, never below zero. The reduced child is searched
// at depth - 1 - r, but never below depth 1, so a reduced move never drops
// into quiescence. Nothing else changes r.
//
// A reduced move climbs a ladder. Its first search uses the scout's window at
// the reduced depth. If that fails low, it stands. If it beats alpha, even at
// or above beta, the score is not trusted: the move is searched again at full
// depth with a zero window at alpha, so a reduced search never causes a cutoff
// or raises alpha. At a PV node, a move that then scores inside the window is
// searched with the node's window, as an unreduced scout is. Each step runs
// only when the search before it was not interrupted, so the node limit stays
// exact. The final mating move can be reduced, but its child has no evasion
// and is mated at any depth, so the reduced search finds the mate and the
// ladder confirms it at full depth. The Searcher reads the table through a
// pointer, which tests set to an all-zero table to search with no reductions:
// with the table, the null move, reverse futility pruning, late move pruning
// and SEE pruning off too, the search then scores exactly as plain alpha-beta
// with the same check extension.
//
// Late move pruning (LMP) skips the quiet moves left once a node has searched
// enough of them: 3 + depth squared, so 4, 7, 12 and 19 at depths 1 to 4, and
// never deeper, at an improving node, and half that, rounded down, at any
// other: 2, 3, 6 and 9. The 3 covers a quiet table move and two killers. It counts
// quiet moves, not all moves, so the good captures searched before them do
// not use up the count, and it never skips the losing captures that follow
// them. It applies only at a zero-window node whose side to move is not
// in check, and only once the node's best score is above -MateBound, so a side
// that is being mated searches every defence, and the first legal move is
// always searched. Captures, promotions and quiet moves that give check are
// never skipped; castling is a quiet move and can be. The table's move and the
// killers count but come first, so they are never late. Each condition but the
// score's is folded into the number of quiet moves allowed, read once per
// node: where nothing is pruned it is neverLate, more than any position has
// moves.
//
// SEE pruning skips a capture whose static exchange evaluation is below -100
// per ply of depth, at depths 1 to 4 and never deeper. It applies at the same
// nodes as LMP and under the same guard on the best score, so the first move
// is always searched, even a losing capture the table or the variation names.
// Any other losing capture comes after the quiet moves, where the rule sees
// it. A capture that gives check,
// directly or by uncovering one, is never skipped. No promotion or en passant
// capture needs a guard of its own, because none has an exchange worth less
// than -100. SEE ignores pins, so a capture whose only defender is pinned can
// be skipped. Quiet moves that lose material are not skipped for it.
//
// Both rules drop moves from the node's order. skipRulesAt reads both limits
// once per node, and gives skipNothing where nothing may be skipped. Losing
// captures are dropped in one pass as soon as the best score allows it, and
// late quiet moves in one pass once the count is reached as well; each pass
// runs at most once at a node. The order then holds exactly the moves
// searched, so a skipped move counts neither towards a later move's reduction
// nor as a move searched before a cutoff, and is not penalised in the history.
// Moves are dropped before they are made, so board's GivesCheck, not the
// position after Make, says which give check. The node returns its best score
// as usual and stores it as an upper bound. A skipped move can delay a mate or
// hide it. Both rules leave L at 6, reverse futility pruning's limit, since
// their own deepest depth is 4, and the mate suite still meets the bound
// above. The suite's mates are in at most 3 moves, so it shows nothing about
// longer ones. The Searcher reads both tables through pointers, which tests
// set to tables that skip nothing.
//
// The root, and every node on the line of the previous iteration's variation,
// orders that variation's move: that is the flag negamax passes down as
// onPrevious, set for a child only when its move is the variation's move. It
// is not the PV node, which the window alone defines.
//
// Reverse futility pruning runs at a main-search node after its assessment and
// before the null move: a node whose static evaluation, less a margin for its
// depth, is still at least beta fails high on beta without searching a move.
// It prunes only when every condition holds, the cheapest first: the node is
// not a PV node, which also keeps the rule from the root; beta is above
// -MateBound; the halfmove clock is below 90, the null move's bound, so the
// fifty-move draw lies beyond the depth the rule prunes; the evaluation less
// the margin is at least beta; and the side to move has a piece besides its
// king and pawns. That last guard is the null move's own: both rules rest on
// the move being worth something, and in a pawn ending a move can be worth
// less than nothing (zugzwang). Asked last, it is paid only by a node that
// would otherwise be pruned. The margin is 100 per ply of depth up to depth 6,
// a ply less at an improving node but never below one ply, so 100, 100, 200
// to 500 there and 100 to 600 at any other. Quiescence searches no quiet
// checks, so a margin of 0 at depth 1 would hide every quiet threat at the
// frontier: in one rook mate it let a longer mate be proven first. The
// margins come from a table by depth whose other entries are 2 × Infinity, so no evaluation
// clears them and the depth needs no test of its own. A side in check never
// prunes, through noEval. Beta is tested only against a mated score: no
// evaluation reaches MateBound, so a beta at or above it can never be cleared,
// and testing it would be dead code. The rule runs after a null move too. A
// pruned node stores nothing in the table. The Searcher reads the margins
// through a pointer, which tests set to a table of the never-pruning entry to
// turn the rule off.
//
// Null-move pruning runs at a main-search node after the table and before
// the moves: the side to move passes, and if a search of the position with
// the other side to move, reduced by R = 3 + depth/3 and with a window just
// at beta, still scores at least beta, the node fails high on that score
// without searching a move. It is tried only when every condition holds,
// checked cheapest first: depth at least 3; the node is not a PV node, so
// passing never stands in for the line the search reports; the node was not
// itself reached by a null move, which a flag in the child's frame records,
// set and cleared around the null search so that ordinary moves never write
// it; the halfmove clock is below 90, where the table is still trusted,
// because the null move restarts the clock and would hide the fifty-move
// horizon and turn table cutoffs back on in its subtree; beta is not a mate
// score; the side to move has a piece besides its king and pawns, since in a
// pawn ending passing can be better than any move (zugzwang); and its
// static evaluation, from the node's frame, is at least beta, which in check,
// at noEval, it never is. A mate found after passing is not a proof, so such
// a score fails high at beta. A null-move cutoff stores nothing in the table.
//
// Each search counts its main search's beta cutoffs, quiescence's excluded, by
// the kind of the move that cut and by its place among the moves the node
// searched, from 0, with every place from CutoffSlots-1 on counted in the last
// slot. The kind is read from the move's order key and the board: the table's
// move or the previous variation's, whatever it is; another capture or
// promotion; another quiet move. The count is one increment at a cutoff, and
// Cutoffs returns it after the search, for the searchstats tool. Search clears
// it when it starts, as it clears the node count, and Result does not carry
// it: play needs only the move. Researches likewise counts the second searches
// and those of them that failed low, at or below alpha, after their scout beat
// it: the table and the null move make the two searches see different trees.
// Reductions counts the moves reduced, the full-depth searches that checked a
// reduced move that beat alpha, and those of them that beat alpha again, so
// the reduction was wrong. Prunings counts the nodes reverse futility pruning
// cut, the quiet moves late move pruning skipped and the captures SEE pruning
// skipped, by the node's depth. Widenings counts the completed depths that
// started with an aspiration window, by how many steps each side had widened
// when a search held the score.
//
// The variation is kept in a triangular table: when a move raises alpha,
// the child's line is copied up behind it. Quiescence nodes add nothing to
// it. A transposition-table cutoff ends a line early, so a reported variation
// can be shorter than the depth: PV nodes take table cutoffs as every other
// node does. Nothing else ends a line before the depth but a node with no
// move, a draw or the ply limit, and never a scout's score, since only a
// move searched with the node's own window raises alpha inside it.
//
// The variation reported for a depth is that line walked on through the
// table: from its last position, the table's move is followed while the
// board's IsLegal accepts it, until a draw, counting the root among the
// earlier positions so any repetition ends it, a position without an entry
// or the ply limit. The walk is shown only if its end agrees with the score.
// A mate score keeps it only if it ends in checkmate at the stated distance,
// with no other limit, since a mate in three can be found at depth 2 with
// five plies. Any other score stops it at the depth, in plies from the root,
// or at the searched line's end if that is longer, so it restores what
// cutoffs cut but adds nothing the search never looked at, a deep entry
// being possibly stale; and it keeps a walk that ends in checkmate never and
// one that ends in a draw, by stalemate or by rule (a repetition, counted as
// the walk counts it, the fifty-move rule or too little material to mate),
// only for a draw score. Otherwise the searched line is shown, so a score is
// never shown with a line that contradicts it. The walk only reports: the
// next depth's ordering, the proven-mate check of a timed search and the best
// move all use the searched line, so it changes no node count and no move,
// and it works in the Searcher's own arrays, so it allocates nothing.
//
// Search deepens one ply at a time up to Limits.Depth, at most MaxPly. Depth
// 1 always completes. From depth 2 on, a node limit is checked at every
// node, the root of every search of a depth included, so a node limit is
// exact, and the stop request and the hard time limit every 1024 nodes. An
// interrupted iteration is discarded, and the result is the last completed
// depth, with Result.Interrupted set, so a label can say that a limit cut its
// search short. Stop may be called from another goroutine at any time. The request
// stays until ClearStop, so it ends the running search and every later one.
// The caller clears it before starting a search, while none runs: a stop
// sent just after the search is started is then never lost, and one sent
// just after a search ends never reaches the next. Search itself never
// clears it, because only the caller knows when a search has begun.
//
// Limits.SoftNodes is the soft node limit that labels training positions:
// once a depth completes with at least that many nodes searched, no new
// depth starts, and Limits.Nodes stays the hard cap that interrupts one. A
// node limit, unlike a depth, keeps a label's cost and meaning when the
// search changes. Its zero value sets no soft limit, so every caller that
// leaves it out searches as before; uci never sets it.
//
// In a browser build (js/wasm) the search also pauses at those polls, once
// 16 ms have passed since its last pause. Go's wasm runtime returns to
// JavaScript only when no goroutine can run, so without the pause a running
// search would never see "stop". The search posts itself a wake-up and blocks
// until it arrives, and JavaScript first handles what was queued before it,
// such as the page's "stop". The wake-up is setImmediate where JavaScript has
// it, as Node does, because Node's event loop delivers a MessageChannel's
// messages ahead of its timers and input, and a MessageChannel elsewhere. A
// pause changes no node count. pause_wasm.go holds it, and pause_other.go
// gives every other target an empty pauser that compiles to nothing, so the
// native search's machine code is unchanged. A pause allocates a few objects
// inside syscall/js, to receive the wake-up; between pauses a wasm search
// allocates nothing, as a native one does.
//
// Limits.Time is a TimeControl. Its zero value is Untimed, for go depth,
// nodes and infinite: such a search never reads the clock. Clock, Increment
// and MoveTime searches get a soft and a hard limit, set once per search by
// the formulas of docs/roadmap.md, Phases 2 and 4. uci picks Increment for a
// clock with an increment and no movestogo, and Clock for every other clock:
//   - Move Overhead is subtracted from the clock or the movetime, leaving at
//     least 1 ms, so even a non-positive clock gets a move;
//   - for a clock, soft = left / moves left + 3/4 of the increment - Move
//     Overhead, at least 1 ms, where the moves left are movestogo capped at
//     50, or 30 to 50 from eval.Phase; hard = min(3 soft, 2/5 left), and soft
//     is capped at hard. Taking the overhead from every move's share and
//     expecting at least 30 more moves keep a game without increment from
//     flagging in a long ending, even when every move reaches the hard limit;
//   - Increment counts 1.5 times left / moves left in soft, and keeps the hard
//     limit Clock would give, so a game that reaches it every move is no
//     closer to flagging;
//   - for a movetime, both limits are the movetime less the overhead.
//
// The arithmetic saturates at both ends instead of overflowing, so a huge
// clock or increment still ends at two fifths of the clock, and the most
// negative clock, less Move Overhead, still leaves its 1 ms. The increment,
// movestogo and Move Overhead are never negative: uci validates them. Elapsed
// time is counted from TimeControl.Start, the arrival of go, read through the
// clock function given to NewSearcher, so tests drive time without sleeping. A
// timed search starts a new depth only before half the soft limit has passed,
// but searches a depth again whatever the soft limit says, and moves at once
// after a completed depth when the root has one legal move, or when the score
// is a mate for the side to move and the variation, played out on the board,
// ends in checkmate at exactly that distance. Table cutoffs make mate scores
// inexact, so only a mate the variation shows is trusted, and a score of being
// mated never ends the search early: a longer search may find a longer
// defence. A proven mate in N moves ends it only from depth 2N+L+1, the depth
// by which the mate suite finds every mate exactly: forward pruning can hide a
// shorter mate while a longer one is proven, so stopping sooner would play the
// longer mate. A mate in 1 ends it at once, since nothing is shorter.
//
// Each Searcher owns a transposition table, sized in MB by NewSearcher and
// ResizeHash: 16384 buckets of 64 bytes, one cache line, per MB, in one
// pointer-free allocation that the garbage collector never scans. Callers
// pass at least 1 MB; uci validates the Hash option. A bucket holds four
// entries of two 64-bit words: the full Zobrist key, and a record packing the
// move (bits 0-15), the score as an int16 (16-31), the depth (32-39), the
// bound (40-41) and the generation (42-63). The bound says whether the score
// is an upper bound, a lower bound, or both, which is exact. A key's bucket is
// the high word of the key times the bucket count (bits.Mul64), so the high
// bits of the key choose it, any count is uniform, and the size needs no
// power of two.
//
// The table is aged and cleared by generation. Search advances it, so entries
// from earlier searches stay live, and an entry's age is the number of
// advances since it was stored. NewGame advances it and raises the floor to
// it: an entry is live only when its generation is at least the floor, so
// every entry goes stale at once and the table is not touched. Phase 5 labels
// positions with many small searchers, and wiping even a 16 MB table costs
// more than a whole label. The generation is the top of the record, so
// liveness is one comparison of the record with the floor, and a zeroed entry
// is never live, because the first generation is 1. A stale entry is vacant:
// replacement must treat it exactly as an empty one, so that a cleared table
// searches like a new one; bench checks this. When the 22-bit generation
// would wrap, after about four million advances, the table is wiped once, so
// a stale entry never comes back to life.
//
// The main search uses the table at every node, the root included; quiescence
// neither probes nor stores. A miss reads as the zero record: no move, depth
// 0 and no bound, so it can neither cut nor order. The rules:
//   - a mate score is stored as its distance from the node and read back as
//     its distance from the root, by adding or taking away the ply;
//   - a node below the root, past its ply-limit and IsDraw checks, returns the
//     stored score when the entry is at least as deep, and the bound is exact,
//     a lower bound at or above beta, or an upper bound at or below alpha. The
//     root never cuts;
//   - the key leaves out the halfmove clock and the game history, so the table
//     is not trusted for a cutoff at a clock of 90 or more, for a mate further
//     away than the fifty-move rule allows from this clock, or when
//     board's Repeated says the position occurred before: its score may have
//     been found on a path where the repetition did not exist. Without this a
//     perpetual check scored as lost at depth 5, through the root's own entry
//     reached again in the tree. The entry's move is still ordered first;
//   - after the move loop the node stores its best move and score, with the
//     bound taken from the alpha it was called with: no move above that alpha
//     is an upper bound, one at or above beta a lower bound, and anything else
//     exact. An interrupted node returns before storing, so a draw from an
//     abort never enters the table;
//   - an entry for the same key is overwritten, keeping its move when the new
//     store has none (an upper bound), unless it is from this search, at least
//     4 plies deeper, and the new store is not exact. A new key evicts the
//     entry with the lowest depth less 8 times its age, a vacant one first,
//     and of equal ones the first.
//
// The table and the history are cleared only by NewGame, which uci calls on
// ucinewgame and bench before each position, never between the moves of a
// game.
//
// MaxPly is 128 so that 100 plies of game history plus the deepest search
// fit in board's history ring; a test checks the sum.
package search
