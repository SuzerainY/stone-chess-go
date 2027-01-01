---
name: shell-scripts
description: Shell traps met in scripts/ and its tests - Git Bash against Linux, awk, heredocs, signals, shellcheck, process lists
metadata:
  type: project
---

**Writing edits through the shell**
- A heredoc whose body holds its own delimiter ends early and bash runs the rest (once aimed git at the real worktree). Nest with a distinct delimiter, or use Write.
- Backslashes and `\n` through a heredoc, `sed`, `awk -v` or a Python plain string arrive changed. Use Edit or Write for text with escapes, then read the line back.
- Python on Windows: every `open` gets `encoding='utf-8', newline=''`; a failed write empties the file first. Check `git diff --stat` after each scripted edit and `iconv -f UTF-8 -t UTF-8` before a commit.
- A command whose text holds a removal or a quoted command substitution, even as edit data, trips the harness's removal check: use Edit or Write.

**awk, grep, shellcheck**
- `print a > b` redirects; write `(a > b)`. Pass regexes and paths through `ENVIRON`: `-v` eats backslashes.
- Git Bash's grep 3.0 aborts on `-i` with `-F`, which looks like "no match": use awk with `tolower`. For CI's mawk, put a `gawk --posix` wrapper first in PATH.
- SC2016 is exempt only when awk is the command itself; an awk program passed to a test helper is flagged. Wrap it in a named function.
- `--external-sources` follows an absolute `# shellcheck source=` to the installed copy, so a new lib's variables read as unused (SC2034). Check an uninstalled tree by rewriting the directive with sed and piping to `shellcheck -`.

**Portability (CI runs dash)**
- Test under dash: Git Bash's `dash` copied as `sh` into a PATH dir first in PATH, written `/c/...` (`C:/...` splits on the colon).
- Dash dies on SIGINT and skips the EXIT trap. To send Ctrl-C, start via `perl -e 'setpgrp(0,0); $SIG{INT}="DEFAULT"; exec @ARGV'` and `kill -INT -$pid`.
- `$?` after a pipe is the last stage's; in a string holding `$(...)` it is read too late; `trap 'rm ...; log $?' EXIT` logs rm's. Save it on its own line.
- Shells read a script as it runs: editing a test during its run gave a false syntax error.
- A git fixture needs `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1`, author and committer variables, `git init -b main`.
- `git update-index --chmod` alone leaves a Linux tree dirty (fileMode is on): chmod the file too.

**Git Bash on Windows**
- MSYS rewrites an argument with a `/` after `=` or `:` as a path list (`git show origin/main:path`): set `MSYS_NO_PATHCONV=1`. That also stops converting exported POSIX paths: export them with `cygpath -m`. A path saved by `git config` is converted too: compare such values only on Linux.
- `mkdir -m 700` fails: mkdir, then chmod. `id -gn` can fail: chown to `user:$(id -g user)`. No `flock`: fake it in tests.
- `A=x && cmd1 & cmd2` backgrounds the assignments with cmd1. Set variables on their own lines.
- `/proc/loadavg` is a stub; `/proc/stat` is real, but `exec` gives the pid a new start time: a process-identity test must not exec.
- `nproc` counts only the affinity mask: never unpin a shell from it, start a new one.
- `ps -W` shows a program started from bash by its POSIX path without `.exe`, one started natively as `C:\...`: compare through `cygpath -m` (aborts on an empty line). `$!` of a native program is not its Windows pid.
- When an MSYS shell runs another MSYS program its Windows parent exits, so `taskkill /T` misses a detached fastchess. Stop a run by its command line, which names its folder.
