package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	testCmd.Flags().String("exit-code", "", "exit status of the previous command (0-255)")
	testCmd.MarkFlagRequired("exit-code")
	rootCmd.AddCommand(testCmd)
}

var testCmd = &cobra.Command{
	Use:   "test --exit-code <code> <label>",
	Short: "Report success or failure and return the supplied exit code",
	Example: `
  status=0
  ./deploy || status=$?
  lgr test --exit-code "$status" deployment`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		value, err := cmd.Flags().GetString("exit-code")
		if err != nil {
			return err
		}
		code, err := strconv.ParseUint(value, 10, 8)
		if err != nil {
			return fmt.Errorf("invalid exit code %q: expected an integer from 0 to 255", value)
		}

		label := getBody(args)
		if code == 0 {
			opts.ShortHeading = true
			return handleReader("success", strings.NewReader(label+" successful"), 0)
		}

		message := fmt.Sprintf("%s failed with code %d", label, code)
		return handleReader("fatal", strings.NewReader(message), int(code))
	},
}
