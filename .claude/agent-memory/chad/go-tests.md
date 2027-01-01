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
- CI's `-race` run takes 10 to 80 times a package's local plain time, and go test's 10-minute limit is per package binary. Profile the plain tests for repeated fixed work: an oracle's `stack.Reset` per leaf (31% of internal/search); cmd/training's tests running the full bench 16 times (43%; now one shared `sync.OnceValues` run); depthgain's bootstrap summing every type and cell to read two (6.3x, #323). A binned tally costs the same at any sample size.
- Time tests at the GOAMD64 CI uses: with the net, v1's scalar kernels make evaluating tests about 3x slower than v3 (cmd/training 148 s against 45 s).
- cmd/training per command run on the labelled fixture: a replay 0.18 s (ParseChunk formats every legal move per token), positiontags.Fingerprint 0.3 s. Count runs before adding a command test.
- A fake child process is a private mode of `TestMain`: return without calling `m.Run`, because `os.Exit` is banned. When the code under test takes only a path, choose the mode with `t.Setenv`.
- `flag.Func` hides the wrapped error from `errors.Is`. Collect the strings and validate after `Parse`.
- Engine options persist across `ucinewgame`. Test a protocol from the log of commands sent, not only from results, or a leaked option goes unseen.

**Fuzzing**
- "0/sec" can be a hang (a lexer branch that doesn't advance) or just minimisation. Pass `-fuzzminimizetime 1x` for short runs.
- Seed each type's extremes. A clock of 65535 found a real defect before any mutation ran.
- A round-trip fuzz (parse, format, parse again) passes a parser that accepts partial records. Require the input to equal what Format writes: it found a lone `version` line accepted (2026-12-28).

**Mutants**
- Run them on a copy of the tree, with `-timeout`. Count a timeout as a kill and a build failure as not run.
- Check with `cmp` that the mutant was applied. `sed` without `g`, or with `|` or `[` in the pattern, silently changes less than intended. Replace literal text with a small script that fails on no match, and grep for "build failed" apart from "--- FAIL": a mutant that leaves a variable unused reads as a survivor.
- `git checkout` does not restore an untracked file. Restore only the mutated file (`git restore -- <file>`): restoring a directory wipes the uncommitted tests being checked.
- A uci test that fails under a mutant must stop `go infinite` before waiting on it (`finishSearch`, not `await`), or the mutant hangs and reads as a survivor.
- A survivor can mean the input sits just inside the old behaviour. Choose inputs well past the boundary.
- Every condition in an approved rule needs its own mutant. SEE pruning's "captures only" had no test until a mutant survived.

**Bitboard loops**
- Loops pop the lowest square first. A test of "any of these pieces" that puts the deciding piece there passes even if the loop looks only at the first piece. Write one case with it lowest and one with it higher.
- A count can't show that make/unmake ran in perft. Compare a wrapping sum of the keys, not an XOR, which cancels transpositions.

**Child processes**
- `cmd.StdinPipe()`'s pipe is closed by `Wait`. Never close it yourself once the child may exit: the two closes race and one fails ("file already closed"). 2,300 idle local runs missed it, but CI hit it. Force the interleaving in a test with a stdin wrapper that blocks until exit.
