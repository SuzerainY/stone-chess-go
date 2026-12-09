---
name: shell-measurement-pitfalls
description: Pitfalls met writing scripts/perft-baseline.sh — awk printf redirection, here-doc substitution, pinning on Windows from Git Bash, commit-hook scopes
metadata:
  type: project
---

- In awk, `printf "...", a, b > limit` parses `>` as output redirection: it wrote a file named "20" and printed nothing. Parenthesise comparisons inside print/printf: `(spread > limit)`.
- A `$(cmd | sed 's/x$//')` inside an unquoted here-document lost the text that followed it on Git Bash. Compute such values into variables before the here-doc.
- Windows CPU pinning from Git Bash: set `(Get-Process -Id $(cat /proc/$$/winpid)).ProcessorAffinity` from powershell.exe, with stdin from /dev/null. Children of the shell, including forked subshells, inherit the mask (verified: stone.exe showed affinity 4). On Linux, `taskset -cp N $$` does the same.
- `cmd //c ver` and `powercfg //getactivescheme` need the doubled slash under MSYS. Strip `\r` from their output.
- The commit-msg hook only allows the scopes chess board movegen search eval nnue tt time uci bench datagen train bot lint release deps. There is no `scripts` scope; use none.

**Why:** each of these cost a failed trial run on 2026-12-07.
**How to apply:** check this list before writing or editing measurement or CI shell scripts. See [[go-test-pitfalls]].
- When writing a script that contains its own `cat << EOF ... EOF` through a here-doc, use a different outer delimiter. The outer `<<'EOF'` ends at the inner `EOF` line, silently truncating the file.
- Run-length noise on the 5800X (Angela's run, 2026-12-07, High performance plan, pinned to CPU 2): runs of 3.6 to 6 s spread 0.4 to 0.9%. Every sub-1 s run spread 2 to 4%, with the slow run last, which fits boost drift after the long blocks. The fix adopted: interleave cases in rounds, a 3 s pause, and 2 bulk perfts per process. Don't loosen the 2% gate.
- Python on Windows writes `\r\n` in text mode (`open(path, "w")`). Rewriting a Go file with it gives a whole-file gofumpt diff. Open with `newline="\n"` or strip `\r` afterwards (`sed -i 's/\r$//'`), and check with `file` or `grep -l $'\r'` (2026-12-07, PR 7).
- Git Bash rewrites `origin/main:path` in `git show origin/main:.golangci.yml` into a Windows path, and git fails with "ambiguous argument". Prefix with `MSYS_NO_PATHCONV=1` (2026-12-07, PR 8).
- sed in a here-doc: inside the replacement, `\.` becomes `.`. Patterns containing `\.` (YAML regexes, for example) came out unescaped twice. Check with `git diff` after any sed edit of a regex, or use the Edit tool.
- In GNU sed, `\r` in the replacement writes a literal CR, and `awk -v var=...` expands `\r\n` escapes. Both silently put control characters into scripts. Use the Edit tool for lines that contain escapes, then `grep -c $'\r'`.
- `gawk --posix` through a wrapper `awk` placed first in PATH approximates the mawk on CI (ubuntu-latest). mawk itself isn't installed locally.
- **dash is in Git Bash** at `/usr/bin/dash`. To run a shell test the way CI's ubuntu `sh` does, copy it as `sh.exe` into a scratch directory and put that first in PATH. That is needed because the tests call `sh "$script"`. Bash and dash differ on signals: a bash script waiting on a child survives SIGINT without a trap, while dash dies with 130 and skips the EXIT trap. A missing `trap ':' INT` is therefore caught only under dash (PR 12, 2026-12-07).
- **PATH entries must be `/c/...`, never `C:/...`:** PATH splits on the drive colon, the directory is silently skipped, and the real command runs instead of the fake.
- **`git tag -a -m/-F` strips lines starting with `#`** (default cleanup `strip`), so a Keep a Changelog section loses its `## [X.Y.Z]` and `### Added` headings. Use `--cleanup=verbatim` (git 2.52, 2026-12-07; scripts/ci/check-release.sh fails such a tag).
- **`node -e '...'` breaks on any apostrophe in the code** ("server's", "doesn't"): bash ends the quote and reports a syntax error, and nothing runs. For edits containing prose, write a .mjs script with the Write tool or use the Edit tool (2026-12-08, twice).
- **Hermetic git fixtures in shell tests:** export `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1` and the four author/committer variables, and run `git init -q -b main`. This works under Git Bash and dash.
