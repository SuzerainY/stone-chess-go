---
name: search-pruning-lessons
description: Lessons from PVS, LMR, RFP, LMP and the check extension; read before ruling on a search feature or a failed contract row
metadata:
  type: feedback
---

The rules and the mate contract are in the roadmap (Phase 4) and `internal/search/doc.go`.

**Mates**
- 2N + L + 1 is shown for the suite's mates, N up to 3, and nothing longer. Reductions add up in longer mates. Never quote it as a general law.
- Forward pruning delays a mate in a way a reduction doesn't: nothing re-searches the cut node. It can hide a mate at the winner's node or at a defender's who is ahead on material.
- A proof that appears or vanishes with one change is usually luck of the path. The mate in `8/8/p1p5/1p5p/1P5p/8/PPP2K1p/4R1rk w - - 0 1` (".001") flips with almost every search change. I credited RFP with it, then had to withdraw that. Judge such a row by a play-out at fixed nodes, and don't hold a merge for one hand-picked zugzwang.

**Costs**
- Runaway chains are not the only cost of an extension. Ordinary one-sided queen checks took 2 plies off the mean depth at 10M nodes.
- Ask for mean depth over the bench positions at 10M nodes, not just bench nodes at depth 5.

**Reading a regression-suite change**
- Compare the builds at equal depth before suspecting a bug. The entries are mistakes made at game depth, so a faster search can reach that depth and repeat them: the table's "losses" were all this.
- Check depth by depth before saying an entry "oscillates". C8q75t3s 82 does. 1BtPfTHE 32 doesn't: RFP delays it 2.7x in nodes, cause unknown.
- **Replay every relayed line for legality first.** I built a king-safety explanation on an illegal 17.Kxf3, and it is now in RFP's commit message (638169c says the attack "relies on quiet moves"). The real line is 16...Nxf3 17.gxf3 Qh4+, a check.

**Guards**
- Rules built on the static evaluation fail where it is blind: king attacks (its only king safety is a bonus by file in the king's table, which sees neither pawns nor attackers), an enemy pawn on the 7th, pawn endings.
- RFP also fires at the defender's node: in m2-10 (1.O-O mates) every pruning was Black's node after 1.O-O, whose bar came from 1.Rxh7+. Mate at d8, d3 without RFP (08949bc trace).
- The same node is rarely cut by two rules, but a child may be. Before forecasting a pruning rule, ask what its child would cost anyway.
- History only orders moves so far, so a bug there costs speed. Once it steers reductions or pruning it costs Elo: check its ageing first.

**Small items, not planned**
- Mate distance pruning: sound, about 0 Elo, a non-regression STC and the LTC guard.
- Pin-aware SEE: a few Elo, changes quiescence too. Pins caused 14% of SEE pruning's wrong skips.
- IIR: the one standard search feature Stone lacks with no slot in the roadmap (aposeij review, 2026-12-18). Forecast +3-12, centre 6, 55%.

**Margins at the frontier (2026-12-22)**
- Our quiescence has no quiet checks, so a zero RFP margin at depth 1 (100 x (d - improving)) turns the frontier into a stand-pat and hides quiet mates: KRK m3-08 played a mate in 4. Engines whose qsearch adds quiet checks can afford the standard zero; we floor it at one ply.

**Rival engines**
- A rival's search that "looks the same" is usually a looser copy of ours. Read the scale of each term: aposeij's history term in LMR and LMP is under 0.01 ply. Its edge was its evaluation (Texel-tuned PSTs and mobility), not its search.

Agreed designs not yet built are kept outside the repository: ask Angela.
Related: [[positions-outside-the-suites]], [[reading-sprt-results]].
- Improving's uses, isolated on main (2026-12-22): LMP's non-improving count hid the rook-ending mate in 10 (off: found at depth 20); RFP's smaller margin cost WAC.128. Flat evals while a mating net builds read as not improving.
- Net 1 in search (2026-12-27): m3-07 KQK mate in 3 at depth 9 not 5; I blamed improving, wrong: LMR reduces the quiet mating move (no LMR: depth 5).
