package cmd

import (
	"os"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestExecEnv(t *testing.T) {
	t.Setenv("LGR_TEST_VALUE", "parent")
	cmd := &cobra.Command{}
	addExecFlags(cmd)
	err := cmd.ParseFlags([]string{
		"--env", "LGR_TEST_VALUE=first", "--env", "LGR_TEST_VALUE=a,b=c",
		"--env", "LGR_TEST_EMPTY=", "--", "go", "test", "--", "--env",
	})
	if err != nil {
		t.Fatal(err)
	}
	label, run, err := prepareExec(cmd, cmd.Flags().Args())
	if err != nil {
		t.Fatal(err)
	}
	if label != "executing: go test -- --env" {
		t.Fatalf("unexpected label: %q", label)
	}
	if !reflect.DeepEqual(run.Args, []string{"go", "test", "--", "--env"}) {
		t.Fatalf("child arguments: %q", run.Args)
	}
	want := append(os.Environ(), "LGR_TEST_VALUE=first", "LGR_TEST_VALUE=a,b=c", "LGR_TEST_EMPTY=")
	if !reflect.DeepEqual(run.Env, want) || os.Getenv("LGR_TEST_VALUE") != "parent" {
		t.Fatal("expected overrides only in the child environment")
	}
}

func TestExecInvalidEnv(t *testing.T) {
	for _, value := range []string{"MISSING_EQUALS", "=missing_key"} {
		cmd := &cobra.Command{}
		addExecFlags(cmd)
		if err := cmd.ParseFlags([]string{"--env", value, "--", "go"}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := prepareExec(cmd, cmd.Flags().Args()); err == nil {
			t.Errorf("accepted invalid assignment %q", value)
		}
	}
}
