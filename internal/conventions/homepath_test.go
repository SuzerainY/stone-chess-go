package conventions

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var homePath = regexp.MustCompile(strings.Join([]string{
	`~(?:[A-Za-z_][\w.-]*)?[\\/]`,
	`(?i:\b[a-z]:[\\/]+users)`,
	`(?i:/[a-z]/users)`,
	`(?:^|[^\w.])/home/\w`,
	`(?:^|[^\w.])/Users/\w`,
	`(?i:[\\/]appdata)`,
}, "|"))

type homePathMatch struct {
	line int
	text string
}

func TestNoTrackedFileHoldsAHomeDirectoryPath(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, name := range trackedFiles(t, root) {
		for _, m := range homePathsIn(t, filepath.Join(root, name)) {
			t.Errorf("%s:%d: home-directory path %q; pass the location as an argument or environment variable "+
				"(AGENTS.md, Layout)", name, m.line, m.text)
		}
	}
}

func trackedFiles(t *testing.T, root string) []string {
	t.Helper()
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
}

func homePathsIn(t *testing.T, file string) []homePathMatch {
	t.Helper()
	src, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	if isBinary(src) {
		return nil
	}
	return homePaths(string(src))
}

func isBinary(src []byte) bool {
	return bytes.IndexByte(src, 0) >= 0
}

func homePaths(src string) []homePathMatch {
	var found []homePathMatch
	n := 0
	for line := range strings.Lines(src) {
		n++
		if m := homePath.FindString(line); m != "" {
			found = append(found, homePathMatch{n, m})
		}
	}
	return found
}

func joined(sep string, parts ...string) string {
	return strings.Join(parts, sep)
}

func TestHomeDirectoryPathsAreFound(t *testing.T) {
	tests := []struct{ name, line string }{
		{"a tilde home", "cd " + joined("/", "~", "src")},
		{"a named tilde home", joined("/", "~name", "src")},
		{"a tilde home with a backslash", joined(`\`, "~", "src")},
		{"a Windows profile", joined(`\`, "C:", "Users", "name")},
		{"a Windows profile with forward slashes", joined("/", "C:", "Users", "name")},
		{"an escaped lower-case Windows profile", `"` + joined(`\\`, "d:", "users", "name") + `"`},
		{"a Git Bash profile", joined("/", "", "c", "Users", "name")},
		{"a WSL profile", joined("/", "", "mnt", "c", "users", "name")},
		{"a Linux home", "ls " + joined("/", "", "home", "name")},
		{"a macOS home", joined("/", "", "Users", "name", "src")},
		{"an application data folder", joined(`\`, "..", "AppData", "Local")},
		{"a lower-case application data folder", joined("/", "x", "appdata", "local")},
	}
	for _, tt := range tests {
		if got := homePaths(tt.line + "\n"); len(got) != 1 || got[0].line != 1 {
			t.Errorf("%s: %q gives %v, want one match on line 1", tt.name, tt.line, got)
		}
	}
}

func TestLinesWithoutAHomeDirectoryPathPass(t *testing.T) {
	tests := []struct{ name, line string }{
		{"a git ancestor", "git diff main~1 HEAD"},
		{"an approximate fraction", "about ~1/3 of the games"},
		{"a home directory variable", `cp stone "$HOME/.cache/stone"`},
		{"a lower-case API path", "/api/users/status?ids=x"},
		{"a home page in a URL", "https://example.com/home/page"},
		{"a Users page in a URL", "https://example.com/Users/list"},
		{"a relative folder named home", "./home/page.md"},
		{"a remote path", "scp stone host:/users/shared"},
		{"the home roots alone", "user folders live under /home/ and /Users/"},
		{"a program folder", `C:\Program Files\Go\bin`},
		{"a Git Bash drive path", "/c/engines/alpha"},
		{"a system path", "/usr/bin/python3"},
		{"folder names in prose", "the Users and AppData folders"},
	}
	for _, tt := range tests {
		if got := homePaths(tt.line); len(got) != 0 {
			t.Errorf("%s: %q gives %v, want no match", tt.name, tt.line, got)
		}
	}
}

func TestHomeDirectoryPathsAreReportedByLine(t *testing.T) {
	src := "first\n" + joined("/", "~", "a") + "\nthird\n" + joined("/", "", "home", "b") + "\n"
	got := homePaths(src)
	if len(got) != 2 || got[0].line != 2 || got[1].line != 4 {
		t.Errorf("homePaths gives %v, want lines 2 and 4", got)
	}
}

func TestABinaryTrackedFileIsSkipped(t *testing.T) {
	file := filepath.Join(t.TempDir(), "data.bin")
	if err := os.WriteFile(file, []byte("\x00"+joined("/", "~", "src")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := homePathsIn(t, file); got != nil {
		t.Errorf("a binary file gives %v, want nothing", got)
	}
}

func TestADeletedTrackedFileIsSkipped(t *testing.T) {
	if got := homePathsIn(t, filepath.Join(t.TempDir(), "deleted.md")); got != nil {
		t.Errorf("a missing file gives %v, want nothing", got)
	}
}
