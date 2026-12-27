package cmd

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/goliatone/lgr/pkg/widgets/spinner"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func init() {
	addExecFlags(execCmd)
	rootCmd.AddCommand(execCmd)
}

func addExecFlags(cmd *cobra.Command) {
	cmd.Flags().StringArray("env", nil, "set KEY=VALUE for the child process (repeatable)")
}

const defaultExecHeading = "executing"

var execCmd = &cobra.Command{
	Use:     "exec [heading] -- command [args...]",
	Aliases: []string{"cmd"},
	Short:   "Execute command and show either success or failure notice",
	Long: `Execute command and show either success or failure notice.
If the process exits without error (exit code 0) then we
print a success message, any other exit code will print a
failure message.
	`,
	Example: `
  lgr exec --env CLDR_CORE_DIR="./data" -- go generate ./...
	`,
	RunE: func(cmd *cobra.Command, args []string) error {
		label, run, err := prepareExec(cmd, args)
		if err != nil {
			return err
		}

		var out bytes.Buffer
		run.Stdout = &out
		run.Stderr = &out

		//TODO: make configurable via flags
		widget := spinner.New(
			spinner.WithLabel(label),
			spinner.WithMaxWidth(getMaxScreenWidth(3)),
			spinner.WithFrames(spinner.FramesBarHorizontal),
			spinner.WithOutput(os.Stdout),
		)

		widget.Start()

		err = run.Run()

		if err != nil {
			widget.Stop()
			handleInput("failure", []string{"error " + label})

			opts.WithIndent()
			content := indentOutput(err.Error()+"\n"+out.String(), opts.ShortHeading)
			handleInput("error", []string{content})

			if exitError, ok := err.(*exec.ExitError); ok {
				os.Exit(exitError.ExitCode())
			} else {
				os.Exit(1)
			}
		}

		widget.Stop()

		handleInput("success", []string{"success " + label})

		content := indentOutput(out.String(), opts.ShortHeading)

		if content == "" {
			return nil
		}

		opts.
			WithIndent().
			WithHeadingSuffix("")

		handleInput("info", []string{content})
		return nil
	},
}

func prepareExec(cmd *cobra.Command, args []string) (string, *exec.Cmd, error) {
	heading := defaultExecHeading
	if dash := cmd.ArgsLenAtDash(); dash > 0 {
		heading = strings.Join(args[:dash], " ")
		args = args[dash:]
	}
	if len(args) == 0 {
		return "", nil, fmt.Errorf("exec requires a command")
	}

	env, err := cmd.Flags().GetStringArray("env")
	if err != nil {
		return "", nil, err
	}
	for _, entry := range env {
		if strings.IndexByte(entry, '=') <= 0 {
			return "", nil, fmt.Errorf("--env requires KEY=VALUE")
		}
	}

	run := exec.Command(args[0], args[1:]...)
	run.Env = append(os.Environ(), env...)
	return heading + ": " + strings.Join(args, " "), run, nil
}

func indentOutput(input string, short bool) string {
	out := []string{}

	lines := strings.Split(strings.TrimRight(input, "\n"), "\n")

	lineDigits := countDigits(len(lines))
	for i, l := range lines {
		l = strings.TrimLeft(l, " ")
		out = append(out, fmt.Sprintf("[%0*d] %s", lineDigits, i+1, l))
	}

	return strings.Join(out, "\n")
}

func countDigits(i int) int {
	if i < 10 {
		return 1
	}
	return 1 + countDigits(i/10)
}

func getMaxScreenWidth(padding int) int {
	maxLineWidth := 80

	if term.IsTerminal(0) {
		maxLineWidth, _, _ = term.GetSize(0)
	}

	return maxLineWidth - padding
}
