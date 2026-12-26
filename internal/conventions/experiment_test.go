package conventions

import (
	"strings"
	"testing"
)

const (
	experimentEnv     = "GOEXPERIMENT"
	shippedExperiment = "simd"
	makefile          = "Makefile"
	makeExport        = "export GOEXPERIMENT := simd"
)

func TestWorkflowsThatSetUpGoBuildWithTheSIMDExperiment(t *testing.T) {
	for _, name := range workflowsSettingUpGo(t) {
		workflow := readRepoFile(t, name)
		if got := topLevelEnv(workflow)[experimentEnv]; got != shippedExperiment {
			t.Errorf("%s: its top-level env sets %s to %q, want %q", name, experimentEnv, got, shippedExperiment)
		}
		if n := strings.Count(workflow, experimentEnv); n != 1 {
			t.Errorf("%s names %s %d times; only its top-level env may set it", name, experimentEnv, n)
		}
	}
}

func TestTheMakefileExportsTheSIMDExperimentToEveryTarget(t *testing.T) {
	text := readRepoFile(t, makefile)
	exported := false
	for line := range strings.Lines(text) {
		exported = exported || strings.TrimRight(line, "\r\n") == makeExport
	}
	if !exported {
		t.Errorf("%s lacks the line %q", makefile, makeExport)
	}
	if n := strings.Count(text, experimentEnv); n != 1 {
		t.Errorf("%s names %s %d times; only its export may set it", makefile, experimentEnv, n)
	}
}
