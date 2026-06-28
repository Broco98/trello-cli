package cli

import (
	"github.com/Broco98/trello-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	flagJSON    bool
	flagFields  string
	flagJq      string
	flagNoColor bool
)

// JSONMode reports whether --json was requested (used by main for error format).
func JSONMode() bool { return flagJSON }

func NewRootCmd(version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "trello",
		Short:         "AI-agent-first CLI for Trello, modeled on gh",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return &output.CLIError{Code: output.ExitUsage, Message: err.Error()}
	})
	pf := root.PersistentFlags()
	pf.BoolVar(&flagJSON, "json", false, "output as JSON (all fields unless --fields given)")
	pf.StringVar(&flagFields, "fields", "", "comma-separated fields to include with --json")
	pf.StringVar(&flagJq, "jq", "", "filter JSON output with a jq expression")
	pf.BoolVar(&flagNoColor, "no-color", false, "disable color output")
	root.AddCommand(newBoardCmd())
	root.AddCommand(newListCmd())
	root.AddCommand(newCardCmd())
	root.AddCommand(newAuthCmd())
	root.AddCommand(newSkillCmd())
	return root
}
