---
name: shell-scripts
description: Shell traps met in scripts/ and its tests - Git Bash against Linux, awk, heredocs, signals, process lists
metadata:
  type: project
---

**Writing edits through the shell**
- A heredoc whose body contains its own delimiter ends early and bash runs the rest as commands. That once aimed git at the real worktree. Put edit scripts in a file with the Write tool.
- Backslashes and `\n` written through a heredoc, `sed` or `awk -v` arrive changed. Use the Edit or Write tool for text holding escapes, then read the line back.
- Python on Windows writes CRLF and cp1252 by default: every `open` gets `encoding='utf-8', newline=''`. A failed write empties the file first (a `±` truncated the roadmap). Non-ASCII has been mangled three times, once breaking the build (a `×` in a doc.go). Check `git diff --stat` after every scripted edit, and `iconv -f UTF-8 -t UTF-8` over each changed file before a commit.
- `file` or `tr -cd '\r' | wc -c` finds CRs; `grep -c $'\r'` in a loop counts every line.
- A shell command whose text holds a removal or a command substitution inside quotes, even as data for an edit script, trips the harness's removal check. Make such edits with Edit or Write.
- `GOOS=js go tool golangci-lint` builds the linter for js and fails. Run the native binary that `go tool -n golangci-lint` prints, with GOOS set on it.

**awk and grep**
- `print a > b` redirects; write `(a > b)`.
- Pass regexes and paths through the environment and `ENVIRON`, because `-v` eats backslashes.
- Git Bash's grep 3.0 aborts on `-i` with `-F`, which looks like "no match". Use awk with `tolower`.
- To approximate the mawk on CI, put an `awk` wrapper running `gawk --posix` first in PATH.

**Portability (CI runs dash)**
- Test under dash: copy Git Bash's `dash` as `sh` into a directory placed first in PATH. PATH entries must be `/c/...`, because `C:/...` splits on the colon.
- Dash dies on SIGINT and skips the EXIT trap; bash survives. To send Ctrl-C in a test, start the script via `perl -e 'setpgrp(0,0); $SIG{INT}="DEFAULT"; exec @ARGV'` and `kill -INT -$pid`.
- `VAR=x function` is unspecified in POSIX. `$?` after a pipe is the last stage's: `go test | grep -v ok; echo $?` printed grep's 1 for a pass (2026-12-26). In a string holding `$(...)` it is read too late. Save it on its own line.
- A git fixture needs `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1`, the author and committer variables, and `git init -b main`.

**Git Bash on Windows**
- MSYS rewrites any argument with a `/` after `=` or `:` as a path list, such as `git show origin/main:path` (fastchess's case is in fastchess.md). Set `MSYS_NO_PATHCONV=1`, also for `cmd /c "mklink /J ..."`. Node's `spawn` is unaffected.
- `A=x && cmd1 & cmd2` backgrounds the assignments with cmd1: cmd2 sees them empty (lost a run, 2026-12-21). Set variables on their own lines.
- `/proc/loadavg` is a stub; `/proc/stat` is real.
- `nproc` counts only the CPUs in the affinity mask, so never unpin a shell from it. Start a new shell.
- `ps -W` shows a program started from bash by its POSIX path without `.exe`, and one started by a native program as `C:\...`. Compare through `cygpath -m`, which aborts on an empty line.
- `$!` of a native program is not its Windows process id, so `kill $!` may leave it running.
- When an MSYS shell runs another MSYS program (`sh x.sh`), the Windows parent of the new process exits, so `taskkill /T` from a detached run never reaches its fastchess (2026-12-22). Stop a run by its command line instead: everything it starts names the run's folder.
