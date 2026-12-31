# Experiments that decide how Stone's nets are made

These experiments set how each later net's training data is made: how many nodes to search for a label, how many positions to use, and which positions. Their rules are fixed here before any of them runs. The [roadmap](../roadmap.md) (Phase 5) says where they fit in the plan, and [position-types.md](../position-types.md) defines the position types.

There are two main hypotheses:
- **Depth:** the right number of nodes for a label depends on the type of position.
- **Size and mix:** adding positions pays less and less, and some mix of position types trains a stronger net than the mix self-play gives.

Extra days of search are acceptable when they make a stronger net. So a deeper label or a larger set is judged by the strength it adds, not by its cost against another recipe.

`v2.0.0` ships the first net and waits for none of this.

## 1. What each experiment decides

Every experiment names the setting it decides and what we do for each result. One that changes no setting isn't run, unless it explains a result that does.

| Setting | Today | Evidence today | What decides it next | What we do with the result |
|---|---|---|---|---|
| **Nodes for a label** | 20,000 for every position | +47.72 nElo over 5,000 (95% interval +39.53 to +55.91, 12 seeds) | The first proof, then stages A and B | More nodes for the types that gain, or for the positions with the largest swing. More nodes for all, if that is clearly best and affordable. Otherwise 20,000 stays. |
| **Nodes for a game's moves** | 5,000 | None yet | The second net's data test (roadmap) | The winner makes the second net's data. |
| **Number of positions** | 100 million for the first net | None yet from a controlled test | The size curve | Generate up to the point where a doubling no longer pays, and spend the rest of the time on depth or mix. |
| **Mix of types** | What self-play gives | None yet | Stage C | Reweight the types that help, or keep the natural mix. |
| **Weight of the game's result** | 0.25 | None yet from a controlled test | The result-weight test (roadmap) | Use the winner. |

The answers hold for one size of net. A wider net can usually learn from more data, so the size curve is repeated when the net grows in Phase 6.

**Words used here:**
- **HCE:** the hand-written evaluation that played and labelled the first net's data.
- **The node-limit test:** nets trained on the same 48,985,510 positions with 5,000- and with 20,000-node HCE labels, for seeds 2 to 13.
- **The label-depth trial:** the roadmap's trial of 2026-12-28, on 2 million of those positions.
- **Swing:** the gap in win chance between a position's score and the score of the next search in its game, both from the same side's view.
- **Cell:** one phase band × one men bucket × one material level, as position-types.md defines them. Positions in one cell share the same general context.
- **Fixed-node screen:** 1,000 pairs of games a match at 50,000 nodes a move, one thread and 16 MB of hash.

Stages A, B and C here are steps of this plan. They are not the stages of the net in the roadmap's P4.

## 2. Order and hours

Release work for `v2.0.0` goes first on the main PC. After it, the short tests run there while the mini PC starts the second net's long data run, and the main PC then joins that run. Hours are for the main PC alone, estimated from the logs of finished runs. The mini PC is assumed to be 0.7 as fast, which isn't measured yet. GPU training fits beside the CPU work.

| | Step | CPU time | Decides |
|---|---|---|---|
| 1 | First proof, step 1: the gain by type | about 1 hour | Which types gain; feeds everything below |
| 2 | Size curve | 16 hours for the first look, up to about 40 more if steps aren't settled | How much data the second and third nets get. The first result that changes the second net |
| 3 | First proof, steps 2 and 3 | about 46 hours | Whether stage B's deep search goes to types, to the swing or to neither |
| 4 | The second net's data test | about 12 days, or 7 on both machines | How the second net's games are played |
| 5 | The result-weight test | about 1 day | How much the game's result counts |
| 6 | Stage A | about 30 hours | Each type's node limit |
| 7 | Stage B | 11 to 14 days, or about 8 on both machines | The third net's label depth |
| 8 | Stage B's limit for each type | about 5 days, or 3 on both machines | The final answer to "how many nodes?" |
| 9 | Stage C and the mix | about 40 hours | The mix of types |
| 10 | The whole recipe | about 2 days, plus making its data | What we ship |

On both machines that is about a month. Before the mini PC makes any data, it must give the same chunk hash and the same screen games as the main PC.

Steps 4 and 5 keep their rules in the roadmap. Stages A to C use games made by the winner of step 4.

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
- **Action:** if the last doubling pays, the next net's data doubles again and the test follows it up. If it doesn't, we stop there and put the time into depth and mix. If it isn't settled at the limit, the size stays as it is.
- **Limit:** the HCE made these labels, and the net's hidden layer is 256 wide. The last step is repeated on the first net's own data, and the whole curve when the net grows.

## 4. Before any look by type

- The runs use version 2.0.0 of the [position types](../position-types.md), frozen on 30 December 2026 with fingerprint `85c48c56ed92`, in place of 1.0.0, which this plan first named. Only kings-uncastled tags differently, so that it works for Chess960. It changed before any gain or error had been measured by type. Every type that needs a reader's judgment has passed its blind check, and the rest are defined by their code.
- The gain by number of men, by number of legal moves and by size of the score was seen on 28 December, before the types were written. Types that follow those groups are marked "partly known" in the results, from a list written before the run, and don't count as new findings.
- The halves of the data, the selection rule, the yardsticks and two independent forecasts are written and hashed. Neither forecaster reads the other's forecast until the analysis has run.
- Every look at gain by type is entered in a register, which is published with the results.

## 5. First proof: the labels we already have

48,985,510 positions already carry a 5,000- and a 20,000-node HCE label and their game's result. Nets trained on all-5,000 and on all-20,000 labels exist for 12 seeds.

**Claim tested:** some position types gain more from deeper search than their stage, men and material alone would predict, and deeper labels on those types make a stronger net than deeper labels on random positions of the same context.

**Not claimed:** this sets no recipe for Stone. The teacher is the retired evaluation, and 5,000 nodes is below today's limit. Stages A and B ask again with the first net's labels, from 20,000 nodes up.

### Step 1: the gain by type, on all 49 million positions

- **Error of a label:** the squared gap between its win chance (scale 145) and the game's result, as in the label-depth trial. **Gain:** the 5,000-node label's error minus the 20,000-node label's.
- **Gain beyond context:** a type's mean gain minus the mean gain of the positions in the same cells that are not of this type, weighted by the type's own count in each cell. Leaving the type out of its own comparison keeps a type that fills its cells from looking like zero.
- **Share of its cells:** reported for each type. A type that holds more than half of the positions in its cells, weighted the same way, is "not separable from its context". It isn't tested and can't be chosen.
- **Halves:** whole games, by a fixed seed. The finding half ranks and chooses. The confirming half reports once.
- **Margin:** 20% of the mean gain over all positions, because with 49 million positions almost any difference is significant.
- **If there is no mean gain to measure against,** no type is judged or chosen. That is so when the 95% interval of the mean gain over all positions doesn't lie entirely above zero. The gains are still reported, and step 3 compares S and R alone, as for an empty set.
- **Selection rule (finding half):** rank the separable specific types that hold at least 0.5% of positions by gain beyond context. Take types from the top while each one's gain is above the margin, and stop before the first type that would take the set past 25% of positions. The set may cover less than 25%. A position counts once.
- **Test (confirming half):** intervals from whole games, with a Holm correction across the types tested, at a familywise error of 5%.
  - **Gains more:** the interval's lower end is above the margin.
  - **Gains less:** its upper end is below minus the margin.
  - **Like its context:** the whole interval lies between the two.
  - **Not settled:** anything else.
- **Also reported, deciding nothing:** each type's gain without the context adjustment, its mean label change and its gain for that much change, its gain within fifths of the swing, and the types that can't be chosen.
- **The old results' bias:** results of 5,000-node games punish the deeper label wherever that player errs, as in tactical positions and conversions. So the ranking may miss the types that gain most.

### Step 2: does a stronger judge agree?

- **Positions:** from the confirming half, 30,000 in the chosen set and 30,000 outside it, with the same count in every cell. No two come from one game, and none come from the label-depth trial's sample or the blind check.
- **Games:** 4 from each position, by the first net at 20,000 nodes or more a move. Stone is deterministic, so a pilot first measures how often a node limit varied by up to 2% gives different games. If it rarely does, the first move is drawn by a fixed seed from the moves within 20 centipawns of the best, in the same way for both groups.
- **Power** counts distinct games only. The final count is set after step 1, for at least 90% power if the gap is as large as there. With 30,000 positions a group and one result each, that needs a gap of 0.00084, against a mean gain of 0.0019. Distinct games lower the bar.
- **Test:** the chosen set's gain, judged by these games, is above the matched group's (one-sided 95%). The gain of each type in the set is reported and doesn't change the set.
- **Limit:** the first net isn't independent of the labels. It learned from the HCE's 5,000-node labels and results, so it may share their errors. A bias common to both groups cancels, because they share the judge. Only a bias that differs by type can mislead, such as in drawn endings, so each group's share of endgame cells is reported.
- If a set was chosen, step 3's matches run whatever this step shows.

### Step 3: strength

- **Three sides,** each with 20,000-node labels on the same share of positions, the chosen set's share, and 5,000-node labels on the rest. In every cell, R and S deepen exactly as many positions as T:
  - **T:** the chosen types;
  - **R:** random positions of the whole cell, T's included;
  - **S:** the positions with the largest swing in the cell, measured from the 5,000-node score.
- **If the chosen set covers less than 5% of all positions, or is empty,** T isn't trained and the claim about types isn't tested in strength. S and R are then compared alone, on 25% of positions, with the same count in every cell, and on the 96 seeds.
- **Before any training,** the overlaps of T with R and with S are reported, overall and for each cell.
- **T against R** is the main test, played directly on **96 seeds** in the fixed-node screen. At the node-limit test's spread of 12.89 nElo between seeds, a true gap of +4 passes about 91% of the time on 96 seeds, 79% on 64 and 27% on 12.
- **S against R, S against T,** and each side against its seed's 5,000-node net use seeds 2 to 13. S against T is reported and has no pass rule.
- **Pins:** the node-limit test's trainer, engine, book and settings, by hash, with toolchain versions recorded. If any can't be reproduced, the all-20,000 nets play their twins again first.
- **Pass rule,** for T against R and for S against R: the mean over seeds is above 0 by a one-sided 95% t-test. There is no minimum effect, because this is a claim of proof and not an adoption. The estimate and its interval are always published.
- **Share of the full gain:** the mean of a side's 12 results against the 5,000-node nets, divided by the mean of the node-limit test's 12, with a Fieller interval on the paired seeds. The full gain's own standard error, 3.72 nElo, is given beside it.
- **Limit:** in the pinned trainer every seed has the same starting weights, so the interval covers data order and games, not starting weights. Stage B varies them.

### What each outcome means

| Result | Reading |
|---|---|
| A type gains more in step 1, step 2 agrees, and T beats R | On the HCE's labels from 5,000 to 20,000 nodes, certain types gain more than their context, and deepening them makes a stronger net at fixed nodes than deepening random positions of the same context. Stage B tests it for Stone. |
| T beats R, but step 2 doesn't agree | The strength gain is real, but why these types were chosen may rest on the bias of the 5,000-node judge. |
| A type gains more, but T doesn't beat R | Labels move closer to the results of 5,000-node games by type, but any strength gain is smaller than this test can see. The interval says how large it could still be. |
| No type gains more | No type is shown to gain more than its context by a margin that matters. Types describe positions but don't choose depth. |
| S beats R, and its result against T is above 0 (reported, not tested) | A position's own swing probably chooses better than its type. Stage B keeps S as the main selector. |

## 6. Stage A: which types gain from more search?

- The first net's labels at 20,000 nodes against 160,000, on a sample. Whole games are split into a finding half and a confirming half.
- **Yardsticks:**
  - a reference search by Stone at 2 to 10 million nodes, which ranks the types. It flatters any deeper label, because deeper searches share more of their path with it, and it repeats errors that Stone makes at every depth;
  - playouts of about 5,000 positions from the top and bottom types, 10 to 20 games each at about 80,000 nodes, which catch those errors, such as fortresses.
- **Selection rule:** the first proof's, with the margin at 20% of this sample's own mean gain, from 20,000 to 160,000 nodes. If that mean gain isn't clearly above zero, no type is chosen, as in the first proof. Below 5% of positions, stage B's arms M and R aren't trained. The confirming half reports the set's share of the gain and chooses nothing.
- **Proved for types** if, on the confirming half, the lower 95% bound of the set's share of the gain is above the upper bound of a random share of the same size, with the same count in every cell.
- The 25% of positions with the largest swing are reported beside it by the same measure.
- The label-depth trial's repeat with the first net's labels, 5,000 against 20,000, comes from side A of the second net's data test.

### A limit for each type

- A type that stops gaining at 40,000 nodes shouldn't be searched to 160,000. So the deep searches also record, at no extra cost, two scores around 40,000 and two around 80,000 nodes: the last iteration completed before the limit and the first completed after it. A real search finishes the iteration it is in, so the second should be closer. 10,000 positions are also searched for real at those limits, and that check chooses which score stands in for them.
- On the finding half, each type that can be chosen gets the smallest limit among 20,000, 40,000, 80,000 and 160,000 after which the next doubling adds less than the margin. The confirming half reports these limits and changes nothing.

## 7. Stage B: does it make a stronger net?

Every arm has the same positions, and only the labels differ. The deeper limit is 160,000 nodes.

| Arm | Labels |
|---|---|
| F, flat | every position at 20,000 |
| M, types | the chosen types at 160,000, the rest at 20,000 |
| R, random | as many random positions at 160,000, the rest at 20,000 |
| D, all | every position at 160,000 |
| S, swing | the 25% with the largest swing at 160,000, the rest at 20,000 |

- **M against F** is the main question. S against F is tested beside it, with a Holm correction for the two.
- **M against R** says whether choosing by type matters, or only the extra search. If M doesn't beat R, types get no credit. R deepens as many positions as M in every cell, and the seed of its draw is fixed before the run.
- **D against F** is the full gain. M's share of D's gain, beside M's share of D's search, is the headline.
- **P, a limit for each type,** follows if M or D beats F: every position at its type's limit, and the deepest one where several types hold. P plays F, D and U, where U is the same positions at one limit with P's mean nodes. P against U says whether depth by type pays, or only more search. If P is adopted, it is the answer to "how many nodes?".
- **What Stone uses:** D, if it is clearly best and every generation can afford it. Otherwise a chosen share, if it matches D or lets those positions go deeper than D could.
- If D doesn't beat F, the test doesn't stop. Deeper labels may help some types and hurt others, and then M could beat both.
- Each side trains at one fixed scale. The slope of label on net is reported for each depth inside a mixed side, and labels are never rescaled.
- A deeper search that fails a filter keeps the 20,000-node label. These fallbacks are counted for each arm.
- The 160,000-node labels come from one search of every position, so M, R and S add no search of their own. The 20,000-node labels come from their own separate searches, not from inside the deeper one.
- **Cost:** about 13.3 trillion nodes for both label sets on 50 million positions. The run is committed only after stage A and the first proof have reported.

## 8. Stage C: which positions should we train on?

- Every arm has the same number of positions and the same label recipe.
- **C:** the natural mix with 2 to 4 rare types doubled, chosen on the finding half by the gap between their 20,000-node labels and stage A's reference search. The reweighted share is at most 20%.
- **Controls:** the natural mix, and random types doubled by the same amount.
- Whole types are reweighted. No single position is chosen by its error.
- The danger is a mix unlike the positions the search meets, so phase and material are reported for each arm.
- **What comes after C.** With about 30 overlapping types, matches can't find the best possible mix, only the best one tested, and the results say so. If C helps, the next test changes the balance of stages: natural, 1.5 times the endgames, 1.5 times the middlegames. Each is screened by its loss on positions from the search tree of fixed-node games, because that is where the net is used, and then by matches. Two levels of the helpful types follow, inside the best balance.

## 9. The whole recipe

- Settings found one at a time may not add up. So one net trained with every adopted setting plays one trained with today's settings, by the net's normal STC and LTC tests ([CONTRIBUTING.md](../../CONTRIBUTING.md), section 4).
- The first net trained with an adopted recipe also plays its twin trained without it, by the same two tests.
- Beside them, in the fixed-node screen on 12 seeds, the new recipe plays itself with one adopted setting removed at a time. A setting is dropped only if the upper end of the interval on what it adds is below +5 nElo. Otherwise it stays, and the results say whether its value is shown or not settled.
- A rating gain between releases is context only, because a release changes more than its net's data.

## 10. Rules for every match test

- Starting weights are shared inside a group of arms and differ between groups. The number of groups comes from a power simulation written before the run. The one exception is the first proof, which is compared with the node-limit test's nets, whose trainer gives every seed the same starting weights.
- All arms of a test use one pinned `training` binary and one pinned trainer binary.
- No arm is given fewer nodes or positions to match another arm's total cost. The one match of that kind is the size curve's, 100 million positions at 5,000 nodes against 49 million at 20,000.
- Tablebases and other engines judge nothing here.
- The result is published whichever way it goes.
