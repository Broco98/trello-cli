package cli

import (
	"context"
	"io"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

func renderLists(w io.Writer, lists []trello.List, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, lists)
	}
	rows := make([][]string, len(lists))
	for i, l := range lists {
		rows[i] = []string{l.ID, l.Name}
	}
	return output.PrintTable(w, []string{"ID", "NAME"}, rows)
}

func newListCmd() *cobra.Command {
	var boardRef string
	cmd := &cobra.Command{Use: "list", Short: "Work with lists"}
	ls := &cobra.Command{
		Use:   "list",
		Short: "List the lists in a board",
		RunE: func(c *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			bid, err := cc.boardID(ctx, boardRef)
			if err != nil {
				return err
			}
			lists, err := cc.Client.GetLists(ctx, bid)
			if err != nil {
				return err
			}
			return renderLists(c.OutOrStdout(), lists, cc.Out)
		},
	}
	ls.Flags().StringVar(&boardRef, "board", "", "board id or name (defaults to configured board)")
	cmd.AddCommand(ls)
	return cmd
}
