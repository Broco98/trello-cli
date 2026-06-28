package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/Broco98/trello-cli/internal/config"
	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/resolve"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

func renderBoards(w io.Writer, boards []trello.Board, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, boards)
	}
	rows := make([][]string, len(boards))
	for i, b := range boards {
		rows[i] = []string{b.ID, b.Name}
	}
	return output.PrintTable(w, []string{"ID", "NAME"}, rows)
}

func renderBoard(w io.Writer, b trello.Board, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, b)
	}
	return output.PrintTable(w, []string{"ID", "NAME"}, [][]string{{b.ID, b.Name}})
}

func newBoardCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "board", Short: "Work with boards"}

	list := &cobra.Command{
		Use:   "list",
		Short: "List your boards",
		RunE: func(c *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			boards, err := cc.Client.GetBoards(context.Background())
			if err != nil {
				return err
			}
			return renderBoards(c.OutOrStdout(), boards, cc.Out)
		},
	}

	view := &cobra.Command{
		Use:   "view <board>",
		Short: "View a board by id or name",
		Args:  exactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			if resolve.LooksLikeID(args[0]) {
				b, err := cc.Client.GetBoard(ctx, args[0])
				if err != nil {
					return err
				}
				return renderBoard(c.OutOrStdout(), b, cc.Out)
			}
			boards, err := cc.Client.GetBoards(ctx)
			if err != nil {
				return err
			}
			b, err := resolve.MatchBoard(boards, args[0])
			if err != nil {
				return err
			}
			return renderBoard(c.OutOrStdout(), b, cc.Out)
		},
	}

	setDefault := &cobra.Command{
		Use:   "set-default <board>",
		Short: "Set the default board",
		Args:  exactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			boards, err := cc.Client.GetBoards(context.Background())
			if err != nil {
				return err
			}
			b, err := resolve.MatchBoard(boards, args[0])
			if err != nil {
				return err
			}
			cfg := cc.Config
			cfg.DefaultBoard = b.ID
			if err := config.Save(cfg); err != nil {
				return err
			}
			fmt.Fprintf(c.ErrOrStderr(), "default board set to %s (%s)\n", b.Name, b.ID)
			return nil
		},
	}

	cmd.AddCommand(list, view, setDefault)
	return cmd
}
