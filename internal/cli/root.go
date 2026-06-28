package cli

import "github.com/spf13/cobra"

// NewRootCmd builds the root `trello` command tree.
func NewRootCmd(version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "trello",
		Short:         "AI-agent-first CLI for Trello, modeled on gh",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	return root
}
