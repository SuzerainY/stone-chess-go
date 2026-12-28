package conventions

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	versionLine     = "VERSION ?= $(shell git describe "
	versionFallback = " 2>/dev/null"
	releaseTag      = "v1.0.0"
	otherTag        = "position-types-v1.0.0"
)

func makefileDescribeArgs(t *testing.T) []string {
	t.Helper()
	for line := range strings.Lines(readRepoFile(t, makefile)) {
		rest, found := strings.CutPrefix(strings.TrimRight(line, "\r\n"), versionLine)
		if !found {
			continue
		}
		flags, _, cut := strings.Cut(rest, versionFallback)
		if !cut {
			t.Fatalf("%s's VERSION line %q no longer falls back when git fails", makefile, line)
		}
		args := []string{"describe"}
		for f := range strings.FieldsSeq(flags) {
			args = append(args, strings.Trim(f, "'"))
		}
		return args
	}
	t.Fatalf("%s has no line starting %q", makefile, versionLine)
	return nil
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	identity := []string{"-c", "user.name=test", "-c", "user.email=test@example.com"}
	cmd := exec.Command("git", append(identity, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+filepath.Join(dir, ".no-global"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestTheMakefileNamesABuildAfterItsNearestReleaseTagOnly(t *testing.T) {
	args := makefileDescribeArgs(t)
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "released")
	gitIn(t, dir, "tag", "-a", releaseTag, "-m", releaseTag)
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "after the release")
	gitIn(t, dir, "tag", "-a", otherTag, "-m", otherTag)
	if got := gitIn(t, dir, args...); !strings.HasPrefix(got, releaseTag+"-1-g") {
		t.Fatalf("git %s names the build %q, want %s-1-g<hash>; a tag such as %s must not name a build",
			strings.Join(args, " "), got, releaseTag, otherTag)
	}
}
