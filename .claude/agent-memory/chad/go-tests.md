---
name: go-tests
description: Go test, fuzz and mutation-testing traps that gave false passes or hangs
metadata:
  type: project
---

**go test**
- `-run` with no match exits 0. Guard a step that names one test with `go test -list`, as `make perft-deep` does.
- `-race` needs cgo, which the dev machine lacks. Race coverage comes only from CI; say so in the report.
- Don't assert wall-clock times: CI runs with `-race`, 5 to 10 times slower. Wait for an event, with a long bound, instead of sleeping.
- `t.Helper()` is slow in recursion over millions of nodes.
- A fake child process is a private mode of `TestMain`: return without calling `m.Run`, because `os.Exit` is banned. When the code under test takes only a path, choose the mode with `t.Setenv`.
- `flag.Func` hides the wrapped error from `errors.Is`. Collect the strings and validate after `Parse`.
- Engine options persist across `ucinewgame`. Test a protocol from the log of commands sent, not only from results, or a leaked option goes unseen.
- Golden-section search finds a maximum's position only to about 1e-8 relative, so give exact-fit tests a tolerance near 1e-6.

**Fuzzing**
- "0/sec" can be a hang (a lexer branch that doesn't advance) or just minimisation. Pass `-fuzzminimizetime 1x` for short runs.
- Seed each type's extremes. A clock of 65535 found a real defect before any mutation ran.

**Mutants**
- Run them on a copy of the tree, with `-timeout`. Count a timeout as a kill and a build failure as not run.
- Check with `cmp` that the mutant was applied. `sed` without `g`, or with `|` in the pattern, silently changes less than intended.
- `git checkout` does not restore an untracked file.
- A survivor can mean the input sits just inside the old behaviour. Choose inputs well past the boundary.
- Every condition in an approved rule needs its own mutant. SEE pruning's "captures only" had no test until a mutant survived.

**Bitboard loops**
- Loops pop the lowest square first. A test of "any of these pieces" that puts the deciding piece there passes even if the loop looks only at the first piece. Write one case with it lowest and one with it higher.
- A count can't show that make/unmake ran in perft. Compare a wrapping sum of the keys, not an XOR, which cancels transpositions.
