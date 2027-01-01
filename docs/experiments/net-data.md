# Experiments that decide how Stone's nets are made

These experiments set how each later net's training data is made: how many nodes to search for a label, how many positions to use, and which positions. Their rules are fixed here before any of them runs. The [roadmap](../roadmap.md) (Phase 5) says where they fit in the plan, and [position-types.md](../position-types.md) defines the position types.

There are two main hypotheses:
- **Depth:** some positions gain far more from a deeper label than others, and a position's own swing (defined below) finds them.
- **Size and mix:** adding positions pays less and less, and some mix of position types trains a stronger net than the mix self-play gives.

Extra days of search are acceptable when they make a stronger net. So a deeper label or a larger set is judged by the strength it adds, not by its cost against another recipe.

`v2.0.0` shipped the first net. These experiments decide the data of the nets that compete for `v2.1.0`, which are trained on slices of one **master data set** (section 6).

## 1. What each experiment decides

Every experiment names the setting it decides and what we do for each result. One that changes no setting isn't run, unless it explains a result that does.

| Setting | Today | Evidence today | What decides it next | What we do with the result |
|---|---|---|---|---|
| **Nodes for a label** | 20,000 for every position | +47.72 nElo over 5,000 (95% interval +39.53 to +55.91, 12 seeds) | Stages A and B | More nodes for the positions with the largest swing. More nodes for all, if that is clearly best and affordable. Otherwise 20,000 stays. |
| **Nodes for a game's moves** | 20,000, where the first net's games used 5,000 | None from a test. They cost about twice as much as 5,000-node games whose kept positions are searched again at 20,000, because every ply is searched, and extra days are acceptable | Nothing for now | 20,000 stands until a later generation tests it. |
| **Number of positions** | 100 million for the first net | None yet from a controlled test | The size curve, then the bucketed net's own last doubling | Generate at least twice the size up to which a doubling pays, so that there is something to choose from. |
| **Mix of types** | What self-play gives | None yet | Stage C | Use the best mix tested, or keep the natural one. |
| **Weight of the game's result** | 0.25 | None yet from a controlled test | The result-weight test (section 6) | Use the winner. |

The answers hold for one size of net. A wider net can usually learn from more data, so the size curve is repeated when the net's hidden layer grows.

**Words used here:**
- **HCE:** the hand-written evaluation that played and labelled the first net's data.
- **The node-limit test:** nets trained on the same 48,985,510 positions with 5,000- and with 20,000-node HCE labels, for seeds 2 to 13.
- **The label-depth trial:** the roadmap's trial of 2026-12-28, on 2 million of those positions.
- **Swing:** the gap in win chance between a position's score and the score of the next search in its game, both from the same side's view. A position with no later search in its game counts as a swing of zero.
- **The swing's choice:** a set share of positions gets the deeper search. Nine tenths of them are the positions with the largest swing, and one tenth is drawn at random from the rest. The random tenth reaches positions whose score is steadily wrong, such as fortresses, which have no swing to give them away. It also keeps measuring what the swing misses. Ties at a cut, such as positions with a swing of zero, are broken by a fixed hash of the position, so every share and band is exact.
- **Cell:** one phase band × one men bucket × one material level, as position-types.md defines them. Positions in one cell share the same general context.
- **Fixed-node screen:** 1,000 pairs of games a match at 50,000 nodes a move, one thread and 16 MB of hash.

Stages A, B and C here are steps of this plan. They are not the stages of the net in the roadmap's P4.

## 2. Order and hours

The engine comes first, because the engine that plays and labels the master data set is then frozen. Hours are for the personal PC running alone and without a break, estimated from the logs of finished runs. The mini PC is assumed to be 0.5 to 0.7 as fast, which isn't measured yet. Long runs at a node limit go to the mini PC, so that the personal PC can be off, and the personal PC joins when it is free. GPU training needs the personal PC.

| | Step | CPU time | Decides |
|---|---|---|---|
| 1 | First proof, step 1: the gain by type | done on 30 December 2026 | Whether types or the swing choose the deeper searches: the swing does |
| 2 | The bare-king rule, the rule for a queen against a lone piece, then a short search tuning (roadmap) | about 1 week of matches | The engine that plays and labels the master data set |
| 3 | Size curve | 16 hours for the first look, up to about 40 more if steps aren't settled | How big the master data set must be |
| 4 | First proof, step 2 | about 23 hours | Whether the swing chooses better than chance |
| 5 | The repeat check | minutes | Whether the frozen engine gives every label again, on both machines |
| 6 | The master data set | for 200 million positions: about 17 days, or 24 to 33 on the mini PC alone, or 10 to 11 on both. For 400 million, twice that | Nothing: every later step draws from it |
| 7 | The result-weight test | about 1 day | How much the game's result counts |
| 8 | Stage A | about 30 hours | Whether the swing still finds the gain above 20,000 nodes, and how deep each band of it goes |
| 9 | Stage B | 11 to 14 days, or about 8 on both machines | The label depth of `v2.1.0`'s nets |
| 10 | Stage B's limit for each band of the swing | about 5 days, or 3 on both machines | The final answer to "how many nodes?" |
| 11 | Stage C: the mix | 30 to 50 hours | Which positions the nets train on |
| 12 | The two nets and the whole recipe | about 2 days, plus deepening their labels: about 1.5 days for each tenth of 200 million positions at 160,000 nodes | What `v2.1.0` ships |

Steps 3 and 4 use data we already have, so their games can run on the mini PC during the tuning, but never on a machine that is playing a timed match. With both machines running all the time, the whole plan takes about 5 to 6 weeks for 200 million positions and about 7 for 400 million. It takes longer when the personal PC is off. Before the mini PC makes any data or plays any screen game, it must give the same bench count, the same self-play chunk, byte for byte, and the same screen games as the personal PC.

## 3. The size curve: how many positions?

**Question:** what does each doubling of the data add, and where does it stop paying?

- **At 5,000 nodes:** 12.5, 25, 49 and 100 million positions, from the first net's 108.6 million.
- **At 20,000 nodes:** the same 12.5, 25 and 49 million positions.
- **98 million at 20,000 nodes** only if the last step at 5,000 pays or isn't settled. The rest of the first net's set, 59.6 million positions, is then labelled again at 20,000 nodes in about 17.5 hours.
- **Subsets:** whole games, drawn anew for each seed, with each size nested inside the next. The interval therefore includes the luck of the draw. The sets up to 49 million come from the relabelled positions. So the last step at 5,000 is a little over a doubling (2.2 times), and it adds back the 1.4 million positions that the relabel's filters dropped.
- **Training:** every net trains for the same number of steps, set by the largest size, and plays from its last checkpoint. A few seeds of the largest size also train for twice the steps, in case it is undertrained, and a few of the smallest for half, in case it is overtrained. The late held-out loss is reported for every size.
- **Matches,** in the fixed-node screen: each size against the next one up at the same depth, and **100 million at 5,000 against 49 million at 20,000.** Those two cost about the same to make, so that match says whether the next day is better spent on more positions or on deeper labels.
- **Seeds:** looks at 12, 24 and 36 seeds for the middle steps, and at 12, 24 and 48 for the last step at each depth and for the match across depths.
- **Reading a step:**
  - **It pays** if its mean gain is at least +5 nElo and is above 0 by a one-sided t-test, at the level below.
  - **It doesn't pay** if the upper end of its 95% interval is below +5.
  - **It isn't settled** otherwise, and seeds are added up to the limit.
  - The test for "pays" is a 95% test over all the looks together, so each look uses 2.2% and not 5%. A simulation, at a spread of 12.89 nElo between seeds or of 18, confirms that this keeps the chance of a false "pays" at 5%. A true +10 is found at least 96% of the time, and a true +5 about half to two thirds of the time.
- **Action:** the last size that pays is the **target**. If the last doubling still pays, the target is twice the largest size tested. If a step isn't settled at the limit, it counts as paying here, because too much data costs only time and too little can't be seen later. The master data set holds at least twice the target (section 6).
- **Limit:** the HCE made these labels, and the net is the plain 256 wide one. A net with king buckets has several times the input weights and may want more, and a net's own labels may move the curve either way. So the bucketed net's last doubling is tested again on the master data set itself (section 6).

## 4. Before any look by type

- The runs use version 2.0.0 of the [position types](../position-types.md), frozen on 30 December 2026 with fingerprint `85c48c56ed92`, in place of 1.0.0, which this plan first named. Only kings-uncastled tags differently, so that it works for Chess960. It changed before any gain or error had been measured by type. Every type that needs a reader's judgment has passed its blind check, and the rest are defined by their code.
- The gain by number of men, by number of legal moves and by size of the score was seen on 28 December, before the types were written. Types that follow those groups are marked "partly known" in the results, from a list written before the run, and don't count as new findings.
- The halves of the data, the selection rule, the yardsticks and two independent forecasts are written and hashed. Neither forecaster reads the other's forecast until the analysis has run.
- Every look at gain by type is entered in a register, which is published with the results.

## 5. First proof: the labels we already have

48,985,510 positions already carry a 5,000- and a 20,000-node HCE label and their game's result. Nets trained on all-5,000 and on all-20,000 labels exist for 12 seeds.

**Claim tested:** deeper labels on the positions with the largest swing make a stronger net than deeper labels on as many random positions.

**What changed on 31 December 2026:** this plan first tested position types: a chosen set of them against random positions, with a second judge for the set. Step 1 then showed that the swing finds far more of the gain than the chosen types do in as many positions. So the swing now chooses, and its match against random replaces the tests by type here and in stages A and B. The change was made after step 1's result and before any net of step 2 was trained.

**Not claimed:** this sets no recipe for Stone. The teacher is the retired evaluation, and 5,000 nodes is below today's limit. Stages A and B ask again with the first net's labels, from 20,000 nodes up.

### Step 1: the gain by type, on all 49 million positions

It ran once, on 30 December 2026, under these rules:

- **Error of a label:** the squared gap between its win chance (scale 145) and the game's result, as in the label-depth trial. **Gain:** the 5,000-node label's error minus the 20,000-node label's.
- **Gain beyond context:** a type's mean gain minus the mean gain of the positions in the same cells that are not of this type, weighted by the type's own count in each cell. Leaving the type out of its own comparison keeps a type that fills its cells from looking like zero.
- **Share of its cells:** reported for each type. A type that holds more than half of the positions in its cells, weighted the same way, is "not separable from its context". It isn't tested and can't be chosen.
- **Halves:** whole games, by a fixed seed. The finding half ranks and chooses. The confirming half reports once.
- **Margin:** 20% of the mean gain over all positions, because with 49 million positions almost any difference is significant.
- **If there is no mean gain to measure against,** no type is judged or chosen. That is so when the 95% interval of the mean gain over all positions doesn't lie entirely above zero. The gains are still reported.
- **Selection rule (finding half):** rank the separable specific types that hold at least 0.5% of positions by gain beyond context. Take types from the top while each one's gain is above the margin, and stop before the first type that would take the set past 25% of positions. The set may cover less than 25%. A position counts once.
- **Test (confirming half):** intervals from whole games, with a Holm correction across the types tested, at a familywise error of 5%.
  - **Gains more:** the interval's lower end is above the margin.
  - **Gains less:** its upper end is below minus the margin.
  - **Like its context:** the whole interval lies between the two.
  - **Not settled:** anything else.
- **Also reported, deciding nothing:** each type's gain without the context adjustment, its mean label change and its gain for that much change, its gain within fifths of the swing, and the types that can't be chosen.
- **The old results' bias:** results of 5,000-node games punish the deeper label wherever that player errs, as in tactical positions and conversions. So the ranking may miss the types that gain most. The swing is ranked by the same results, so it has the same limit.

### Step 2: strength

- **Two sides,** each with 20,000-node labels on 25% of positions and 5,000-node labels on the rest:
  - **S:** the swing's choice, with the swing measured from the 5,000-node scores;
  - **R:** random positions.
- Both choose from all positions, not cell by cell, because that is how a data set would be made. Before any training, the share of each side's deeper labels in every cell is reported, so that a reader can see where the swing sends them.
- **S against R** is the test, played directly on **48 seeds** in the fixed-node screen. At the node-limit test's spread of 12.89 nElo between seeds, a true gap of +5 passes about 84% of the time.
- **Each side against its seed's 5,000-node net** uses seeds 2 to 13 and gives its share of the full gain.
- **Also reported, deciding nothing:**
  - the drawn-endings check of the S and R nets of seeds 2 to 13, because games in the screen rarely reach the endings where a steadily wrong score hides;
  - which position types the swing's choice is made of;
  - the slope of label on net for each depth inside S and R.
- **Pins:** the node-limit test's trainer, engine, book and settings, by hash, with toolchain versions recorded. If any can't be reproduced, the all-20,000 nets play their twins again first.
- **Pass rule:** the mean over the 48 seeds is above 0 by a one-sided 95% t-test. It is read once, at the end. There is no minimum effect, because this is a claim of proof and not an adoption. The estimate and its interval are always published.
- **Share of the full gain:** the mean of a side's 12 results against the 5,000-node nets, divided by the mean of the node-limit test's 12, with a Fieller interval on the paired seeds. The full gain's own standard error, 3.72 nElo, is given beside it.
- **Limit:** in the pinned trainer every seed has the same starting weights, so the interval covers data order and games, not starting weights. Stage B varies them.

### What each outcome means

| Result | Reading |
|---|---|
| S beats R | On the HCE's labels from 5,000 to 20,000 nodes, the swing chooses positions whose deeper labels make a stronger net at fixed nodes than as many random ones. Stage B tests it for Stone. |
| S doesn't beat R | The swing finds labels that move closer to the results of 5,000-node games, but any gain in strength is smaller than this test can see. The interval says how large it could still be. Stage A still asks the question again with Stone's own labels, and nothing is adopted without stage B. |

## 6. The master data set

**One set, labelled once,** from which every net and every mix is drawn. The first net plays and labels it.

**What changed on 1 January 2027:** this plan had a second net's data test, games at 5,000 nodes against games at 20,000, before any large run. It is dropped, before it ran. Games at 20,000 nodes give the label and a better played result in one search, extra days are acceptable, and 20,000 is now the baseline for both. The test would have kept the shallower games unless the deeper ones clearly won. So nothing here shows that deeper games train a stronger net, and we don't claim it.

- **The engine is frozen first.** One pinned build plays and labels the whole set. It has the bare-king rule, the rule for a queen against a lone rook, bishop or knight, and the tuned search (roadmap). Without the bare-king rule `v2.0.0` fails to win some endings with a queen or a rook against a bare king at these node limits, and the 50-move rule would then store won positions as draws. A queen against a rook has the same fault: about 9,600 of net 1's 4.1 million games were won positions stored as draws.
- **Games and labels at 20,000 nodes.** Starts, filters and the draw of positions follow the first net's run (roadmap), with at most 30 positions a game. Every searched ply is stored, with its score, its depth and whether a limit cut it, so the swing and any new filter need no new game. The run's header names the engine, its bench count and the net's SHA-256.
- **A game's own search is the label.** The engine clears its hash table and history before every search, so a label from a game and a later search of the same position at the same limit are identical. Deeper labels can therefore stand beside them in one net. The repeat check shows it on the frozen engine: a sample is searched again, and every label must come back the same.
- **Size:** at least twice the size curve's target: 200 million positions if the target is 100 million. The spare half is what lets a filter or a mix choose.
- **The bucketed net's last doubling:** once the set is made, the net with king buckets trains on its planned draw and on half of it, and the step is read as in section 3. If it pays, generation goes on.
- **Draws are seeded and made of whole games,** with a weight for each type and a manifest of what was drawn and of each deeper label's node limit. A type is doubled by drawing other positions of that type from the spare half, never by copying one.
- **The result-weight test:** 0 and 0.5 against 0.25, on one draw of 50 million positions, 24 seeds a side. Another weight is adopted only if its mean is at least +5 nElo and is above 0 by a one-sided t-test at 2.5% for each of the two. The winner is checked once more in the whole recipe, because deeper labels may need the result less.

## 7. Stage A: does the swing still work above 20,000 nodes?

- The labels of a sample of the master data set, at 20,000 nodes against 160,000. Whole games are split into a finding half and a confirming half. The swing is measured from the 20,000-node scores.
- **Yardsticks:**
  - a reference search by Stone at 2 to 10 million nodes. It flatters any deeper label, because deeper searches share more of their path with it, and it repeats errors that Stone makes at every depth;
  - playouts of about 5,000 positions from the top and bottom bands of the swing, 10 to 20 games each at about 80,000 nodes, which catch those errors, such as fortresses.
- **Shown to work** if, on the confirming half, the lower 95% bound of the share of the gain held by the swing's choice, its random tenth included, is above the upper bound of a random share of the same size. If it isn't, stage B's arm S isn't trained. This is expected to pass, because the swing and the gain both measure how unsettled a position's score is. So a pass is a safeguard and not evidence: only stage B's matches are.
- The random tenth's gain is reported beside it: that is what the swing leaves behind.
- The label-depth trial's repeat with the first net's labels, 5,000 against 20,000, uses 10 million positions of the master data set, searched again at 5,000 nodes.

### A limit for each band of the swing

- A position that stops gaining at 40,000 nodes shouldn't be searched to 160,000. So the deep searches also record, at no extra cost, two scores around 40,000 and two around 80,000 nodes: the last iteration completed before the limit and the first completed after it. A real search finishes the iteration it is in, so the second should be closer. 10,000 positions are also searched for real at those limits, and that check chooses which score stands in for them.
- The bands are tenths of the positions by swing. On the finding half, each gets the smallest limit among 20,000, 40,000, 80,000 and 160,000 after which the next doubling adds less than the margin: 20% of this sample's own mean gain, from 20,000 to 160,000 nodes. If that mean gain isn't clearly above zero, every band stays at 20,000. The confirming half reports these limits and changes nothing.

## 8. Stage B: does it make a stronger net?

Every arm has the same positions, and only the labels differ. The deeper limit is 160,000 nodes.

| Arm | Labels |
|---|---|
| F, flat | every position at 20,000 |
| R, random | as many random positions at 160,000, the rest at 20,000 |
| D, all | every position at 160,000 |
| S, swing | the swing's choice, 25% of positions, at 160,000, the rest at 20,000 |

- **S against F** is the main question.
- **S against R** says whether choosing by the swing matters, or only the extra search. If S doesn't beat R, the swing gets no credit. The seed of R's draw, and of S's random tenth, is fixed before the run.
- **D against F** is the full gain. S's share of D's gain, beside S's share of D's search, is the headline.
- **P, a limit for each band of the swing,** follows if S or D beats F: every position at its band's limit, with a random tenth of the deeper searches as in S. P plays F, D and U, where U is the same positions at one limit with P's mean nodes. P against U says whether depth by swing pays, or only more search. If P is adopted, it is the answer to "how many nodes?".
- **What Stone uses:** D, if it is clearly best and every generation can afford it. Otherwise a chosen share, if it matches D or lets those positions go deeper than D could.
- If D doesn't beat F, the test doesn't stop. Deeper labels may help some positions and hurt others, and then S could beat both.
- Each side trains at one fixed scale. The slope of label on net is reported for each depth inside a mixed side, and labels are never rescaled.
- A deeper search that fails a filter keeps the 20,000-node label. These fallbacks are counted for each arm.
- The 160,000-node labels come from one search of every position, so R and S add no search of their own. The 20,000-node labels come from their own separate searches, not from inside the deeper one.
- **Cost:** about 13.3 trillion nodes for both label sets on 50 million positions. The run is committed only after stage A and the first proof have reported.

## 9. Stage C: which positions should we train on?

- Every mix has the same number of positions and the same label recipe, and is drawn from the master data set.
- **The mixes,** six to eight, fixed before the first one trains:
  1. **natural:** what self-play gives;
  2. **rare types doubled, chosen by the data:** the 2 to 4 rare types with the widest gap, on the finding half, between their 20,000-node labels and stage A's reference search;
  3. **rare types doubled, chosen by a chess player:** imb-queen-v-two-rooks, imb-rook-v-bishop-and-knight, imb-piece-for-pawns and queen-ending. The grandmaster consultant named them on 1 January 2027 for chess reasons: a net sees them seldom, and judging them takes more than counting material. It is a forecast. Step 1 of the first proof had already reported the gain from deeper labels by type, which is a different question and isn't a reason here;
  4. **random types doubled** by the same amount, as the control for both;
  5. **more endgames:** 1.5 times their natural share;
  6. **more middlegames:** 1.5 times their natural share;
  7. **quiet only:** positions whose quiescence score differs from their static score by more than 80 centipawns are left out.
- **Not doubled by choice,** in the same consultant's judgment: types too rare to change the net, such as imb-queen-v-three-minors (about 1 position in 10,000); types the search settles in a move or two, such as safe-checks and few-moves; and the endings where the labeller's score is most often steadily wrong, such as edge-few-pawns and extra-piece-ending, because doubling those would double wrong labels.
- The share of positions that a mix reweights is at most 20%, except in the two that change the balance of stages. Whole types are reweighted, and no single position is chosen by its error.
- The danger is a mix unlike the positions the search meets, so phase and material are reported for each mix.
- **First a screen by loss,** on one fixed set of positions from the search trees of fixed-node games, because that is where the net is used. It only discards mixes that are clearly worse, since a lower loss doesn't always play better.
- **Then matches:** the best 2 or 3 play natural in the fixed-node screen, on 64 seeds each. A mix is adopted if its mean is at least +5 nElo and is above 0 by a one-sided 95% t-test, corrected for the number of mixes that play. If more than one passes, the highest mean wins. The mix with more endgames also gets the drawn-endings check first, because it raises the share of endings whose labels are least trusted, and a loss measured on labels can't show that.
- **The winner is checked again on the net with king buckets,** on 24 seeds. It is dropped there if its mean is below 0.
- With about 30 overlapping types, this finds the best mix tested and not the best possible one, and the results say so.

## 10. Two nets for `v2.1.0`

- **Plain:** `(768→256)×2→1`, as in `v2.0.0`.
- **Bucketed:** 256 wide, with about 4 mirrored king buckets and 8 output buckets.
- Each trains on its own draw of the master data set with the adopted label depth, result weight and mix. The bucketed net's draw is the larger one.
- **They play each other at STC and then LTC,** because buckets cost speed and fixed nodes would hide that. If the two tests disagree, LTC decides, because the cost in speed matters less with more time. The stronger one goes on to the release. If neither is shown to be stronger, the plain net ships, because it is simpler and faster. The bucketed net still takes part in the next generation's tests if its LTC result is at least even.
- **Both get the drawn-endings check** (roadmap) before that choice, and its result is published with it. The labels come from the first net, so they carry its mistakes in drawn endings into the next one.
- A wider hidden layer waits for a size curve on the new data.
- **Position types as extra inputs** are a separate experiment with its own plan, published before its first run. It delays nothing here.

## 11. The whole recipe

- Settings found one at a time may not add up. So one net trained with every adopted setting plays one trained with today's settings, by the net's normal STC and LTC tests ([CONTRIBUTING.md](../../CONTRIBUTING.md), section 4).
- The first net trained with an adopted recipe also plays its twin trained without it, by the same two tests.
- Beside them, in the fixed-node screen on 12 seeds, the new recipe plays itself with one adopted setting removed at a time. A setting is dropped only if the upper end of the interval on what it adds is below +5 nElo. Otherwise it stays, and the results say whether its value is shown or not settled.
- A rating gain between releases is context only, because a release changes more than its net's data.

## 12. Rules for every match test

- Starting weights are shared inside a group of arms and differ between groups. The number of groups comes from a power simulation written before the run. The one exception is the first proof, which is compared with the node-limit test's nets, whose trainer gives every seed the same starting weights.
- All arms of a test use one pinned `training` binary and one pinned trainer binary.
- No arm is given fewer nodes or positions to match another arm's total cost. The one match of that kind is the size curve's, 100 million positions at 5,000 nodes against 49 million at 20,000.
- Tablebases and other engines judge nothing here.
- The result is published whichever way it goes.
