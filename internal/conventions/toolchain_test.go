package conventions

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

const (
	mainModule      = "go.mod"
	toolsModule     = "tools/go.mod"
	workflowPattern = ".github/workflows/*.yml"
	setupGoAction   = "actions/setup-go@"
	toolchainEnv    = "GOTOOLCHAIN"
	topLevelEnvKey  = "env:"
)

func readRepoFile(t *testing.T, name string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func toolchainOf(module string) (string, bool) {
	for line := range strings.Lines(module) {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "toolchain "); ok {
			return strings.TrimSpace(name), true
		}
	}
	return "", false
}

func moduleToolchain(t *testing.T, name string) string {
	t.Helper()
	toolchain, ok := toolchainOf(readRepoFile(t, name))
	if !ok {
		t.Fatalf("%s has no toolchain line; the roadmap (P8) pins the exact Go version there", name)
	}
	return toolchain
}

func topLevelEnv(workflow string) map[string]string {
	env := map[string]string{}
	inEnv := false
	for line := range strings.Lines(workflow) {
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if !strings.HasPrefix(line, " ") {
			inEnv = line == topLevelEnvKey
			continue
		}
		if key, value, ok := strings.Cut(strings.TrimSpace(line), ":"); inEnv && ok {
			env[key] = strings.TrimSpace(value)
		}
	}
	return env
}

func workflowsSettingUpGo(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", filepath.FromSlash(workflowPattern)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range paths {
		name := path.Join(path.Dir(workflowPattern), filepath.Base(p))
		if strings.Contains(readRepoFile(t, name), setupGoAction) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		t.Fatalf("no workflow under %s sets up Go, so there is no pin to check", workflowPattern)
	}
	return names
}

func TestWorkflowsThatSetUpGoPinGoModsToolchain(t *testing.T) {
	want := moduleToolchain(t, mainModule)
	for _, name := range workflowsSettingUpGo(t) {
		workflow := readRepoFile(t, name)
		if got := topLevelEnv(workflow)[toolchainEnv]; got != want {
			t.Errorf("%s: its top-level env sets %s to %q, not go.mod's toolchain %q", name, toolchainEnv, got, want)
		}
		if n := strings.Count(workflow, toolchainEnv); n != 1 {
			t.Errorf("%s names %s %d times; only its top-level env may set it", name, toolchainEnv, n)
		}
	}
}

func TestToolsModuleNamesGoModsToolchain(t *testing.T) {
	if got, want := moduleToolchain(t, toolsModule), moduleToolchain(t, mainModule); got != want {
		t.Errorf("%s names toolchain %q, %s names %q", toolsModule, got, mainModule, want)
	}
}

func TestToolchainOfReadsTheToolchainLine(t *testing.T) {
	tests := []struct {
		name   string
		module string
		want   string
		found  bool
	}{
		{"a toolchain line", "module m\n\ngo 1.27\n\ntoolchain go1.27.4\n", "go1.27.4", true},
		{"Windows line endings", "module m\r\n\r\ngo 1.27\r\n\r\ntoolchain go1.27.4\r\n", "go1.27.4", true},
		{"no toolchain line", "module m\n\ngo 1.27\n", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, found := toolchainOf(tt.module); got != tt.want || found != tt.found {
				t.Errorf("toolchainOf = %q, %v, want %q, %v", got, found, tt.want, tt.found)
			}
		})
	}
}

func TestTopLevelEnvReadsOnlyTheWorkflowsOwnEnv(t *testing.T) {
	workflow := strings.Join([]string{
		"# A workflow.",
		"name: ci",
		"",
		"env:",
		"  # The pin.",
		"  GOTOOLCHAIN: go1.27.4",
		"",
		"  LANE: full",
		"jobs:",
		"  test:",
		"    env:",
		"      GOTOOLCHAIN: go1.27.5",
		"      STEP: one",
		"",
	}, "\r\n")
	env := topLevelEnv(workflow)
	if len(env) != 2 || env[toolchainEnv] != "go1.27.4" || env["LANE"] != "full" {
		t.Errorf("topLevelEnv = %v, want GOTOOLCHAIN go1.27.4 and LANE full only", env)
	}
}

func TestAWorkflowWithoutATopLevelEnvHasNone(t *testing.T) {
	workflow := "name: ci\njobs:\n  test:\n    env:\n      GOTOOLCHAIN: go1.27.4\n"
	if env := topLevelEnv(workflow); len(env) != 0 {
		t.Errorf("topLevelEnv = %v, want none", env)
	}
}
