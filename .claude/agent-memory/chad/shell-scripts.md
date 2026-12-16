---
name: shell-scripts
description: Shell traps met in scripts/ and its tests - Git Bash against Linux, awk, heredocs, signals, process lists
metadata:
  type: project
---

**Writing edits through the shell**
- A heredoc whose body contains its own delimiter ends early and bash runs the rest as commands. That once aimed git at the real worktree. Put edit scripts in a file with the Write tool.
- Backslashes and `\n` written through a heredoc, `sed` or `awk -v` arrive changed. Use the Edit or Write tool for text holding escapes, then read the line back.
- Python on Windows writes CRLF and cp1252 by default. Pass `encoding='utf-8', newline=''`; one write without it emptied a file.
- `file` finds CRLF; `grep $'\r'` under Git Bash does not, reliably.
- A `cat > file` with no heredoc waits for ever.

**awk and grep**
- `print a > b` redirects; write `(a > b)`.
- Pass regexes and paths through the environment and `ENVIRON`, because `-v` eats backslashes.
- Git Bash's grep 3.0 aborts on `-i` with `-F`, which looks like "no match". Use awk with `tolower`.
- To approximate the mawk on CI, put an `awk` wrapper running `gawk --posix` first in PATH.

**Portability (CI runs dash)**
- Test under dash: copy Git Bash's `dash` as `sh` into a directory placed first in PATH. PATH entries must be `/c/...`, because `C:/...` splits on the colon.
- Bash survives SIGINT while waiting for a child; dash dies and skips the EXIT trap. To send Ctrl-C in a test, start the script through `perl -e 'setpgrp(0,0); $SIG{INT}="DEFAULT"; exec @ARGV'` and `kill -INT -$pid`: a plain background job ignores SIGINT.
- `VAR=x function` is unspecified in POSIX. `$?` inside a string that also holds `$(...)` is read too late.
- Our `refuse()` prints only its first argument, so quote the whole message.
- A git fixture needs `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1`, the author and committer variables, and `git init -b main`.

**Git Bash on Windows**
- `git show origin/main:path` is rewritten into a Windows path; set `MSYS_NO_PATHCONV=1`.
- `/proc/loadavg` is a stub; `/proc/stat` is real.
- `nproc` counts only the CPUs in the affinity mask, so never unpin a shell from it. Start a new shell.
- `ps -W` shows a program started from bash by its POSIX path without `.exe`, and one started by a native program as `C:\...`. Compare through `cygpath -m`, which aborts on an empty line.
- On Linux, `ps -o comm=` cuts names to 15 characters. Use `args=`.
- `$!` of a native program is not its Windows process id, so `kill $!` may leave it running.
- The shell suites run about 10 times slower here than on CI. `gauntlet_test.sh` takes about 10 minutes and is not hung.
- `record_profile` needs an absolute output path.
