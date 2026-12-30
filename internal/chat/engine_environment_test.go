package chat

import (
	"os/exec"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
)

func TestTheChosenEffortWinsOverTheOneOfTheEnvironment(t *testing.T) {
	t.Setenv("CLAUDE_CODE_EFFORT_LEVEL", "max")
	for effort, want := range map[string]string{"": "max", "low": "low"} {
		spec, err := launchSpec(launch{id: "id", engine: Engine{Effort: effort}}, claudecode.Programs{CLI: "/bin/claude"}, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		// exec keeps the last value of a variable.
		if got := (&exec.Cmd{Env: spec.env}).Environ(); !slices.Contains(got, "CLAUDE_CODE_EFFORT_LEVEL="+want) {
			t.Errorf("effort %q: the environment does not have %q", effort, want)
		}
	}
}
