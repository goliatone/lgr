package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExitCodeCommand(t *testing.T) {
	for _, key := range []string{"LGR_HEADING", "LGR_SHORT_HEADLINES", "LGR_NO_NEWLINE", "LGR_MAX_BUFFER"} {
		t.Setenv(key, "")
	}

	bin := filepath.Join(t.TempDir(), "lgr.exe")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build lgr: %v\n%s", err, out)
	}

	for _, tt := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"success", []string{"--exit-code", "0", "deployment"}, 0, "[✔] deployment successful\n"},
		{"failure", []string{"--exit-code", "134", "deployment"}, 134, "[FATAL] deployment failed with code 134\n"},
		{"custom heading", []string{"-H", "Result", "--exit-code", "0", "build"}, 0, "Result build successful\n"},
		{"short", []string{"-S", "--exit-code=255", "build", "docs"}, 255, "[F] build docs failed with code 255\n"},
		{"filtered", []string{"-f", "false", "--exit-code", "2", "build"}, 2, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{"test", "--no-timestamp", "--no-color"}, tt.args...)
			cmd := exec.Command(bin, args...)
			cmd.Stdin = strings.NewReader("unrelated input\n")
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil {
				t.Fatal(err)
			}
			if code := cmd.ProcessState.ExitCode(); code != tt.code || string(out) != tt.want {
				t.Errorf("got exit %d with %q, want exit %d with %q", code, out, tt.code, tt.want)
			}
		})
	}

	for _, args := range [][]string{
		{"test", "deployment"},
		{"test", "--exit-code", "0"},
		{"test", "--exit-code", "-1", "deployment"},
		{"test", "--exit-code", "256", "deployment"},
		{"test", "--exit-code", "bad", "deployment"},
	} {
		if out, err := exec.Command(bin, args...).CombinedOutput(); err == nil || !strings.Contains(string(out), "Error:") {
			t.Errorf("expected a usage error for %v, got %q", args, out)
		}
	}
}
