package netdata

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const (
	testGames     = 400
	testGamePlies = 200
	testWalkSeed  = 7
	sharedPlies   = 60
	testDepth     = 9
	cutEvery      = 7
	flagEvery     = 11
	bookLines     = 40
	bookScanGames = 4000
	manyBookLines = 1 << 20
)

var (
	testRecipe = selfplay.Recipe{
		Seed: 1, Nodes: 4000, SoftNodes: 1000, RandomPlies: selfplay.PlyRange{Min: 8, Max: 8},
	}
	scorePattern = []int{0, 35, search.MateBound, -12, ScoreLimit + 1, -40, -search.MateBound, 120}
)

type kept struct {
	number uint64
	fen    string
	ply    int
	key    uint64
	label  selfplay.Label
	result selfplay.Result
	ending selfplay.Ending
}

func walkGame(number uint64, lead []chess.Move) selfplay.Game {
	source := chess.NumberedSplitMix(testWalkSeed, number)
	p := board.StartPosition()
	g := selfplay.Game{Number: number, Starts: 1, Ending: selfplay.Checkmate}
	for _, m := range lead {
		g.Moves = append(g.Moves, m)
		p.Make(m)
	}
	for len(g.Moves) < testGamePlies {
		var legal board.MoveList
		p.GenerateLegal(&legal)
		if legal.Len() == 0 {
			break
		}
		m := legal.Moves()[source.Below(legal.Len())]
		g.Moves = append(g.Moves, m)
		p.Make(m)
	}
	labelPlies(&g, testRecipe.RandomPlies.Min)
	return g
}

func labelPlies(g *selfplay.Game, prefix int) {
	g.Labels = nil
	for i := range max(len(g.Moves)-prefix, 0) {
		g.Labels = append(g.Labels, selfplay.Label{
			Score:      scorePattern[i%len(scorePattern)],
			Depth:      testDepth,
			Cut:        i%cutEvery == 0,
			Repetition: i%flagEvery == 0,
		})
	}
}

func walkGames() []selfplay.Game {
	games := make([]selfplay.Game, testGames)
	for i := range games {
		games[i] = walkGame(uint64(i), nil)
	}
	return games
}

func newTestSelector(t *testing.T, r *selfplay.Recipe) *Selector {
	t.Helper()
	s, err := NewSelector(r)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func selectAll(s *Selector, games []selfplay.Game) []kept {
	var out []kept
	for i := range games {
		s.Select(&games[i], func(r *Record) {
			out = append(out, kept{
				number: games[i].Number,
				fen:    r.Position.FEN(),
				ply:    r.Ply,
				key:    keyBySide[r.Position.Side()](r.Position),
				label:  r.Label,
				result: r.Result,
				ending: r.Ending,
			})
		})
	}
	return out
}

func numberIn(t *testing.T, set Set) uint64 {
	t.Helper()
	for g := range uint64(testGames) {
		if SetOf(g) == set {
			return g
		}
	}
	t.Fatalf("no game below %d is in %v", testGames, set)
	return 0
}

func nextTrainNumber(after uint64) uint64 {
	n := after + 1
	for SetOf(n) != Train {
		n++
	}
	return n
}

func TestASelectorRefusesARunWithoutLabels(t *testing.T) {
	r := testRecipe
	r.SoftNodes = 0
	if _, err := NewSelector(&r); !errors.Is(err, ErrUnlabelled) {
		t.Fatalf("err = %v, want %v", err, ErrUnlabelled)
	}
}

func TestEveryRecordIsAPassedPositionWithItsPlyAndItsGamesLabelResultAndEnding(t *testing.T) {
	games := walkGames()
	records := selectAll(newTestSelector(t, &testRecipe), games)
	if len(records) == 0 {
		t.Fatal("no positions kept")
	}
	for _, k := range records {
		g := &games[k.number]
		ply := plyOf(t, g, k.fen)
		x := playedAt(g, ply)
		if k.ply != ply {
			t.Fatalf("game %d: the record says ply %d, but its position is at ply %d", g.Number, k.ply, ply)
		}
		if ply < OpeningPlies || verdictOf(&x) != Passed {
			t.Fatalf("game %d: kept ply %d, which is in the opening or refused", g.Number, ply)
		}
		if k.label != g.Labels[ply-g.Prefix()] || k.result != g.Result() || k.ending != g.Ending {
			t.Fatalf("game %d ply %d: kept %+v, %v, %v", g.Number, ply, k.label, k.result, k.ending)
		}
		if SetOf(g.Number) != Train {
			t.Fatalf("game %d is held out, but the training selector kept its positions", g.Number)
		}
	}
}

func plyOf(t *testing.T, g *selfplay.Game, fen string) int {
	t.Helper()
	p := board.StartPosition()
	for ply, m := range g.Moves {
		if p.FEN() == fen {
			return ply
		}
		p.Make(m)
	}
	t.Fatalf("game %d never reached %s", g.Number, fen)
	return 0
}

func playedAt(g *selfplay.Game, ply int) played {
	p := board.StartPosition()
	for _, m := range g.Moves[:ply] {
		p.Make(m)
	}
	return played{position: &p, move: g.Moves[ply], score: g.Labels[ply-g.Prefix()].Score}
}

func TestEachGameKeepsAtMostPerGamePositionsAtLeastTheGapApart(t *testing.T) {
	games := walkGames()
	byGame := map[uint64][]int{}
	for _, k := range selectAll(newTestSelector(t, &testRecipe), games) {
		byGame[k.number] = append(byGame[k.number], plyOf(t, &games[k.number], k.fen))
	}
	for number, plies := range byGame {
		if len(plies) > PerGame {
			t.Fatalf("game %d: %d positions kept", number, len(plies))
		}
		for i := 1; i < len(plies); i++ {
			if plies[i]-plies[i-1] < MinPlyGap {
				t.Fatalf("game %d: kept plies %d and %d", number, plies[i-1], plies[i])
			}
		}
	}
}

func drawnPlies(s *Selector, plies ...int) []int {
	return drawnFrom(s, &selfplay.Game{}, plies)
}

func drawnFrom(s *Selector, g *selfplay.Game, plies []int) []int {
	s.candidates = s.candidates[:0]
	s.kept = newKeySet()
	for _, ply := range plies {
		s.candidates = append(s.candidates, candidate{ply: ply, key: uint64(ply) << 1})
	}
	s.draw(s.sourceOf(g), testGamePlies)
	var drawn []int
	for slot, taken := range s.taken {
		if taken {
			drawn = append(drawn, slot-MinPlyGap)
		}
	}
	return drawn
}

func TestPositionsTheGapApartAreBothDrawn(t *testing.T) {
	s := newTestSelector(t, &testRecipe)
	if drawn := drawnPlies(s, 20, 20+MinPlyGap); !slices.Equal(drawn, []int{20, 20 + MinPlyGap}) {
		t.Fatalf("drew plies %v, want both", drawn)
	}
}

func TestOfTwoPositionsCloserThanTheGapOneIsDrawn(t *testing.T) {
	s := newTestSelector(t, &testRecipe)
	if drawn := drawnPlies(s, 20, 20+MinPlyGap-1); len(drawn) != 1 {
		t.Fatalf("drew plies %v, want one", drawn)
	}
}

func TestAGameWithManyCandidatesFillsEverySlot(t *testing.T) {
	s := newTestSelector(t, &testRecipe)
	var plies []int
	for ply := OpeningPlies; ply < testGamePlies; ply++ {
		plies = append(plies, ply)
	}
	if drawn := drawnPlies(s, plies...); len(drawn) != PerGame {
		t.Fatalf("drew %d of %d candidates, want %d", len(drawn), len(plies), PerGame)
	}
}

func TestOfTwoCandidatesWithOneKeyOneIsDrawn(t *testing.T) {
	s := newTestSelector(t, &testRecipe)
	s.candidates = []candidate{{ply: 20, key: 6}, {ply: 30, key: 6}}
	s.draw(s.sourceOf(&selfplay.Game{}), testGamePlies)
	if s.kept.count != 1 || s.Counts.Duplicates != 1 {
		t.Fatalf("%d kept and %d duplicates, want 1 and 1", s.kept.count, s.Counts.Duplicates)
	}
}

func TestTheSelectionIsAPureFunctionOfTheGames(t *testing.T) {
	games := walkGames()
	first := selectAll(newTestSelector(t, &testRecipe), games)
	second := selectAll(newTestSelector(t, &testRecipe), games)
	if len(first) == 0 || !slices.Equal(first, second) {
		t.Fatalf("%d and %d positions from the same games, or none", len(first), len(second))
	}
}

func TestTheRunsSeedChoosesTheDraw(t *testing.T) {
	games := walkGames()
	other := testRecipe
	other.Seed++
	first := selectAll(newTestSelector(t, &testRecipe), games)
	second := selectAll(newTestSelector(t, &other), games)
	if slices.Equal(first, second) {
		t.Fatal("two seeds drew the same positions")
	}
}

func TestNoPositionOrColourFlipIsKeptTwice(t *testing.T) {
	games := walkGames()
	games = append(games, walkGame(nextTrainNumber(testGames), games[numberIn(t, Train)].Moves))
	s := newTestSelector(t, &testRecipe)
	seen := map[uint64]bool{}
	for _, k := range selectAll(s, games) {
		if seen[k.key] {
			t.Fatalf("game %d: kept %s twice", k.number, k.fen)
		}
		seen[k.key] = true
	}
	if s.Counts.Duplicates == 0 {
		t.Fatal("a copy of a training game met no position kept before")
	}
}

func TestEveryCandidateKeptBeforeCountsAsADuplicate(t *testing.T) {
	original := walkGame(numberIn(t, Train), nil)
	repeat := original
	repeat.Number = nextTrainNumber(original.Number)
	s := newTestSelector(t, &testRecipe)
	first := len(selectAll(s, []selfplay.Game{original}))
	selectAll(s, []selfplay.Game{repeat})
	if first == 0 || s.Counts.Duplicates != first {
		t.Fatalf("%d duplicates in a copy of a game that kept %d positions", s.Counts.Duplicates, first)
	}
}

func TestAPositionAndItsColourFlipHaveOneKey(t *testing.T) {
	white := positionOf(t, "r3k2r/1pp2ppp/8/3pP3/8/2N5/PPP2PPP/R3K2R w KQkq d6 0 12")
	black := positionOf(t, "r3k2r/ppp2ppp/2n5/8/3Pp3/8/1PP2PPP/R3K2R b KQkq d3 0 12")
	if keyBySide[chess.White](&white) != keyBySide[chess.Black](&black) {
		t.Fatal("a position and its colour flip have two keys")
	}
}

func TestAGameWithNoResultGivesNoPositions(t *testing.T) {
	g := walkGame(numberIn(t, Train), nil)
	g.Ending = selfplay.PlyCap
	s := newTestSelector(t, &testRecipe)
	if records := selectAll(s, []selfplay.Game{g}); len(records) != 0 {
		t.Fatalf("%d positions from a game with no result", len(records))
	}
	if s.Counts.Games[selfplay.PlyCap] != 1 || s.Counts.Verdicts != [NumVerdicts]int{} {
		t.Fatalf("counts %+v, want one ply-cap game and no verdicts", s.Counts)
	}
}

func TestAGameFromTheStandardPositionIsJudgedFromPly16(t *testing.T) {
	for _, randomPlies := range []int{0, 8, OpeningPlies, OpeningPlies + 4} {
		r := testRecipe
		r.RandomPlies = selfplay.PlyRange{Min: randomPlies, Max: randomPlies}
		g := walkGame(numberIn(t, Train), nil)
		labelPlies(&g, randomPlies)
		s := newTestSelector(t, &r)
		selectAll(s, []selfplay.Game{g})
		if want := max(OpeningPlies, randomPlies); s.Counts.Verdicts[Opening] != want {
			t.Errorf("%d random plies: %d refused as the opening, want %d", randomPlies,
				s.Counts.Verdicts[Opening], want)
		}
	}
}

func TestAnAttackingGameIsJudgedFromTheEndOfItsStart(t *testing.T) {
	const startPlies = 6
	r := testRecipe
	r.Starts = selfplay.StartSet{Count: testGames}
	number := uint64(selfplay.HalfBlock)
	for SetOf(number) != Train || !r.Attacking(number) {
		number++
	}
	g := walkGame(number, nil)
	labelPlies(&g, startPlies)
	s := newTestSelector(t, &r)
	selectAll(s, []selfplay.Game{g})
	if s.Counts.Verdicts[Opening] != startPlies {
		t.Fatalf("%d plies refused as the opening, want %d", s.Counts.Verdicts[Opening], startPlies)
	}
}

func bookRecipe() selfplay.Recipe {
	r := testRecipe
	r.Book = selfplay.StartSet{Count: bookLines}
	return r
}

func setOfGame(s *Selector, number uint64) Set {
	return SetOf(s.groupOf(&selfplay.Game{Number: number}))
}

func bookNumberIn(t *testing.T, s *Selector, set Set) uint64 {
	t.Helper()
	for number := range uint64(bookScanGames) {
		if _, _, fromBook := s.recipe.BookStart(number); fromBook && setOfGame(s, number) == set {
			return number
		}
	}
	t.Fatalf("no book game below %d is in %v", bookScanGames, set)
	return 0
}

func TestABookGameIsJudgedFromTheEndOfItsStart(t *testing.T) {
	const startPlies = 6
	r := bookRecipe()
	s := newTestSelector(t, &r)
	g := walkGame(bookNumberIn(t, s, Train), nil)
	labelPlies(&g, startPlies)
	selectAll(s, []selfplay.Game{g})
	if s.Counts.Verdicts[Opening] != startPlies {
		t.Fatalf("%d plies refused as the opening, want %d", s.Counts.Verdicts[Opening], startPlies)
	}
}

func TestABranchLeavesItsParentAfterTheOpening(t *testing.T) {
	if selfplay.FirstForkPly < OpeningPlies {
		t.Fatalf("a branch may fork at ply %d, before ply %d", selfplay.FirstForkPly, OpeningPlies)
	}
}

func TestBookGamesOfOneLineShareASet(t *testing.T) {
	r := bookRecipe()
	s := newTestSelector(t, &r)
	sets := map[int]Set{}
	shared, heldOut := 0, 0
	for number := range uint64(bookScanGames) {
		line, _, fromBook := r.BookStart(number)
		if !fromBook {
			continue
		}
		set, seen := sets[line]
		switch {
		case !seen:
			sets[line] = setOfGame(s, number)
		case set != setOfGame(s, number):
			t.Fatalf("game %d of line %d is in %v, an earlier one in %v", number, line, setOfGame(s, number), set)
		default:
			shared++
		}
		if SetOf(number) != Train {
			heldOut++
		}
	}
	if shared == 0 || heldOut == 0 {
		t.Fatalf("%d games shared a line and %d had a held-out number, want some of each", shared, heldOut)
	}
}

func TestALinesSetIsDrawnApartFromTheGameOfItsIndex(t *testing.T) {
	r := testRecipe
	r.Book = selfplay.StartSet{Count: manyBookLines}
	s := newTestSelector(t, &r)
	apart := 0
	for number := range uint64(bookScanGames) {
		if line, _, fromBook := r.BookStart(number); fromBook && setOfGame(s, number) != SetOf(uint64(line)) {
			apart++
		}
	}
	if apart == 0 {
		t.Fatal("every book line is in the set of the game its index numbers")
	}
}

func TestAParentAndEachOfItsBranchesDrawApart(t *testing.T) {
	s := newTestSelector(t, &testRecipe)
	var plies []int
	for ply := OpeningPlies; ply < testGamePlies; ply++ {
		plies = append(plies, ply)
	}
	games := []selfplay.Game{
		{Number: 3},
		{Number: 3, Kind: startkinds.Attacking, Fork: selfplay.FirstForkPly},
		{Number: 3, Kind: startkinds.Locked, Fork: selfplay.FirstForkPly},
		{Number: 3, Kind: startkinds.Attacking, Fork: selfplay.FirstForkPly + 1},
	}
	var draws [][]int
	for i := range games {
		drawn := drawnFrom(s, &games[i], plies)
		for j, earlier := range draws {
			if slices.Equal(drawn, earlier) {
				t.Errorf("games %+v and %+v drew the same plies", games[j], games[i])
			}
		}
		draws = append(draws, drawn)
	}
}

func TestTheCountsAddUp(t *testing.T) {
	games := walkGames()
	s := newTestSelector(t, &testRecipe)
	records := selectAll(s, games)
	c := &s.Counts
	plies := trainingPlies(s, games)
	cut := marked(records, func(l *selfplay.Label) bool { return l.Cut })
	flagged := marked(records, func(l *selfplay.Label) bool { return l.Repetition })
	if sum(c.Verdicts[:]) != plies || sum(c.Kept[:]) != len(records) || sum(c.Phases[:]) != len(records) {
		t.Fatalf("%d verdicts for %d plies, %d kept and %d phases for %d records", sum(c.Verdicts[:]), plies,
			sum(c.Kept[:]), sum(c.Phases[:]), len(records))
	}
	if cut != 0 || c.Verdicts[Cut] == 0 {
		t.Fatalf("%d cut labels kept, %d refused", cut, c.Verdicts[Cut])
	}
	if c.Repetition != flagged || flagged == 0 {
		t.Fatalf("%d flagged counted, %d kept", c.Repetition, flagged)
	}
}

func trainingPlies(s *Selector, games []selfplay.Game) int {
	plies := 0
	for i := range games {
		if set, _ := s.setOf(&games[i]); set == Train {
			plies += len(games[i].Moves)
		}
	}
	return plies
}

func marked(records []kept, mark func(*selfplay.Label) bool) int {
	n := 0
	for i := range records {
		n += indicator(mark(&records[i].label))
	}
	return n
}

func sum(counts []int) int {
	total := 0
	for _, n := range counts {
		total += n
	}
	return total
}

func TestTheValidationSetReadsOnlyHeldOutGamesAndNoPositionTrainingKept(t *testing.T) {
	games := walkGames()
	held := numberIn(t, Validation)
	games = append(games, walkGame(held, games[numberIn(t, Train)].Moves[:sharedPlies]))
	train := newTestSelector(t, &testRecipe)
	trainKeys := map[uint64]bool{}
	for _, k := range selectAll(train, games) {
		trainKeys[k.key] = true
	}
	validation := train.Validation()
	records := selectAll(validation, games)
	setOfNumber := map[uint64]Set{}
	for i := range games {
		setOfNumber[games[i].Number], _ = train.setOf(&games[i])
	}
	if len(records) == 0 || validation.Counts.InTraining == 0 {
		t.Fatalf("%d validation positions, %d refused as in training", len(records), validation.Counts.InTraining)
	}
	for _, k := range records {
		if setOfNumber[k.number] != Validation || trainKeys[k.key] {
			t.Fatalf("game %d: validation kept %s, from a training game or kept in training", k.number, k.fen)
		}
	}
	if sum(validation.Counts.Games[:]) != len(games)-sum(train.Counts.Games[:]) {
		t.Fatalf("%d validation and %d training games of %d", sum(validation.Counts.Games[:]),
			sum(train.Counts.Games[:]), len(games))
	}
}

func TestASelectorKnowsEachPositionItKeptAndItsColourFlip(t *testing.T) {
	s := newTestSelector(t, &testRecipe)
	records := selectAll(s, walkGames())
	if len(records) == 0 {
		t.Fatal("the walks kept nothing")
	}
	for _, k := range records {
		p := positionOf(t, k.fen)
		flipped := positionOf(t, colourFlipped(k.fen))
		if !s.Kept(&p) || !s.Kept(&flipped) {
			t.Fatalf("kept %s, but Kept says %v and %v for its colour flip", k.fen, s.Kept(&p), s.Kept(&flipped))
		}
	}
	start := board.StartPosition()
	if s.Kept(&start) {
		t.Fatal("the standard position, never a candidate, is reported kept")
	}
}

func colourFlipped(fen string) string {
	fields := strings.Fields(fen)
	ranks := strings.Split(fields[0], "/")
	slices.Reverse(ranks)
	fields[0] = swapCase(strings.Join(ranks, "/"))
	fields[1] = map[string]string{"w": "b", "b": "w"}[fields[1]]
	if fields[2] != "-" {
		rights := swapCase(fields[2])
		fields[2] = ""
		for _, r := range "KQkq" {
			if strings.ContainsRune(rights, r) {
				fields[2] += string(r)
			}
		}
	}
	if fields[3] != "-" {
		fields[3] = fields[3][:1] + map[byte]string{'3': "6", '6': "3"}[fields[3][1]]
	}
	return strings.Join(fields, " ")
}
