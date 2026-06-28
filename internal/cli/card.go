package cli

import (
	"context"
	"io"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/resolve"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

func renderCards(w io.Writer, cards []trello.Card, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, cards)
	}
	rows := make([][]string, len(cards))
	for i, cd := range cards {
		rows[i] = []string{cd.ID, cd.Name}
	}
	return output.PrintTable(w, []string{"ID", "NAME"}, rows)
}

func renderCard(w io.Writer, card trello.Card, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, card)
	}
	rows := [][]string{
		{"ID", card.ID},
		{"NAME", card.Name},
		{"DESC", card.Desc},
		{"DUE", card.Due},
		{"LIST", card.IDList},
	}
	return output.PrintTable(w, nil, rows)
}

func newCardCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "card", Short: "Work with cards"}
	cmd.AddCommand(cardListCmd(), cardViewCmd())
	return cmd
}

func cardListCmd() *cobra.Command {
	var boardRef, listRef string
	c := &cobra.Command{
		Use:   "list",
		Short: "List cards in a board or list",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			bid, err := cc.boardID(ctx, boardRef)
			if err != nil {
				return err
			}
			if listRef != "" {
				lists, err := cc.Client.GetLists(ctx, bid)
				if err != nil {
					return err
				}
				l, err := resolve.MatchList(lists, listRef)
				if err != nil {
					return err
				}
				cards, err := cc.Client.GetListCards(ctx, l.ID)
				if err != nil {
					return err
				}
				return renderCards(cmd.OutOrStdout(), cards, cc.Out)
			}
			cards, err := cc.Client.GetBoardCards(ctx, bid)
			if err != nil {
				return err
			}
			return renderCards(cmd.OutOrStdout(), cards, cc.Out)
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board id or name")
	c.Flags().StringVar(&listRef, "list", "", "list id or name (filters to one list)")
	return c
}

func cardViewCmd() *cobra.Command {
	var boardRef string
	c := &cobra.Command{
		Use:   "view <card>",
		Short: "View a card by id (or name within a board)",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			if resolve.LooksLikeID(args[0]) {
				card, err := cc.Client.GetCard(ctx, args[0])
				if err != nil {
					return err
				}
				return renderCard(cmd.OutOrStdout(), card, cc.Out)
			}
			bid, err := cc.boardID(ctx, boardRef)
			if err != nil {
				return err
			}
			cards, err := cc.Client.GetBoardCards(ctx, bid)
			if err != nil {
				return err
			}
			card, err := resolve.MatchCard(cards, args[0])
			if err != nil {
				return err
			}
			return renderCard(cmd.OutOrStdout(), card, cc.Out)
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	return c
}
