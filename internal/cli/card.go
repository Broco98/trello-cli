package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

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
	cmd.AddCommand(
		cardListCmd(), cardViewCmd(), cardCreateCmd(), cardEditCmd(), cardMoveCmd(),
		cardCommentCmd(), cardLabelCmd(), cardCloseCmd(),
	)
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

func (cc *CmdContext) listID(ctx context.Context, boardRef, listRef string) (string, error) {
	if resolve.LooksLikeID(listRef) {
		return listRef, nil
	}
	bid, err := cc.boardID(ctx, boardRef)
	if err != nil {
		return "", err
	}
	lists, err := cc.Client.GetLists(ctx, bid)
	if err != nil {
		return "", err
	}
	l, err := resolve.MatchList(lists, listRef)
	if err != nil {
		return "", err
	}
	return l.ID, nil
}

func (cc *CmdContext) resolveCardID(ctx context.Context, boardRef, ref string) (string, error) {
	if resolve.LooksLikeID(ref) {
		return ref, nil
	}
	bid, err := cc.boardID(ctx, boardRef)
	if err != nil {
		return "", err
	}
	cards, err := cc.Client.GetBoardCards(ctx, bid)
	if err != nil {
		return "", err
	}
	card, err := resolve.MatchCard(cards, ref)
	if err != nil {
		return "", err
	}
	return card.ID, nil
}

func resolveLabelIDs(boardLabels []trello.Label, refs []string) ([]string, error) {
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		if resolve.LooksLikeID(ref) {
			out = append(out, ref)
			continue
		}
		found := ""
		for _, l := range boardLabels {
			if strings.EqualFold(l.Name, ref) {
				found = l.ID
				break
			}
		}
		if found == "" {
			return nil, output.NewError(output.ExitNotFound, "label %q not found on board", ref)
		}
		out = append(out, found)
	}
	return out, nil
}

// renderCardCreated writes the create result: JSON to w, else a stderr-style
// confirmation (callers pass ErrOrStderr in non-JSON mode).
func renderCardCreated(w io.Writer, card trello.Card, o OutputOpts) {
	if o.JSON {
		_ = o.emitJSON(w, card)
		return
	}
	fmt.Fprintf(w, "created card %s (%s)\n", card.Name, card.ID)
}

func cardCreateCmd() *cobra.Command {
	var boardRef, listRef, name, desc, due string
	var labels []string
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a card",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			if name == "" || listRef == "" {
				return output.NewError(output.ExitUsage, "--name and --list are required")
			}
			ctx := context.Background()
			lid, err := cc.listID(ctx, boardRef, listRef)
			if err != nil {
				return err
			}
			in := trello.CardCreate{Name: name, Desc: desc, Due: due, IDList: lid}
			if len(labels) > 0 {
				bid, err := cc.boardID(ctx, boardRef)
				if err != nil {
					return err
				}
				bl, err := cc.Client.GetBoardLabels(ctx, bid)
				if err != nil {
					return err
				}
				ids, err := resolveLabelIDs(bl, labels)
				if err != nil {
					return err
				}
				in.LabelIDs = ids
			}
			card, err := cc.Client.CreateCard(ctx, in)
			if err != nil {
				return err
			}
			if cc.Out.JSON {
				renderCardCreated(cmd.OutOrStdout(), card, cc.Out)
			} else {
				renderCardCreated(cmd.ErrOrStderr(), card, cc.Out)
			}
			return nil
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board id or name")
	c.Flags().StringVar(&listRef, "list", "", "list id or name (required)")
	c.Flags().StringVar(&name, "name", "", "card name (required)")
	c.Flags().StringVar(&desc, "desc", "", "card description")
	c.Flags().StringVar(&due, "due", "", "due date (ISO 8601)")
	c.Flags().StringSliceVar(&labels, "label", nil, "label name or id (repeatable)")
	return c
}

func cardEditCmd() *cobra.Command {
	var boardRef, name, desc, due, listRef string
	c := &cobra.Command{
		Use:   "edit <card>",
		Short: "Edit a card's fields",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			var up trello.CardUpdate
			if cmd.Flags().Changed("name") {
				up.Name = &name
			}
			if cmd.Flags().Changed("desc") {
				up.Desc = &desc
			}
			if cmd.Flags().Changed("due") {
				up.Due = &due
			}
			if cmd.Flags().Changed("list") {
				lid, err := cc.listID(ctx, boardRef, listRef)
				if err != nil {
					return err
				}
				up.IDList = &lid
			}
			card, err := cc.Client.UpdateCard(ctx, cardID, up)
			if err != nil {
				return err
			}
			return renderCard(cmd.OutOrStdout(), card, cc.Out)
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	c.Flags().StringVar(&name, "name", "", "new name")
	c.Flags().StringVar(&desc, "desc", "", "new description")
	c.Flags().StringVar(&due, "due", "", "new due date")
	c.Flags().StringVar(&listRef, "list", "", "move to this list")
	return c
}

func cardMoveCmd() *cobra.Command {
	var boardRef, listRef string
	c := &cobra.Command{
		Use:   "move <card>",
		Short: "Move a card to another list",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			if listRef == "" {
				return output.NewError(output.ExitUsage, "--list is required")
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			lid, err := cc.listID(ctx, boardRef, listRef)
			if err != nil {
				return err
			}
			card, err := cc.Client.UpdateCard(ctx, cardID, trello.CardUpdate{IDList: &lid})
			if err != nil {
				return err
			}
			return renderCard(cmd.OutOrStdout(), card, cc.Out)
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	c.Flags().StringVar(&listRef, "list", "", "destination list id or name (required)")
	return c
}

func labelXOR(add, remove string) error {
	if (add == "") == (remove == "") {
		return output.NewError(output.ExitUsage, "exactly one of --add or --remove is required")
	}
	return nil
}

func cardCommentCmd() *cobra.Command {
	var boardRef, message string
	c := &cobra.Command{
		Use:   "comment <card>",
		Short: "Add a comment to a card",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			if message == "" {
				return output.NewError(output.ExitUsage, "--message is required")
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			com, err := cc.Client.AddComment(ctx, cardID, message)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "added comment %s\n", com.ID)
			return nil
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	c.Flags().StringVar(&message, "message", "", "comment text (required)")
	return c
}

func cardLabelCmd() *cobra.Command {
	var boardRef, add, remove string
	c := &cobra.Command{
		Use:   "label <card>",
		Short: "Add or remove a label on a card",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			if err := labelXOR(add, remove); err != nil {
				return err
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			bid, err := cc.boardID(ctx, boardRef)
			if err != nil {
				return err
			}
			labels, err := cc.Client.GetBoardLabels(ctx, bid)
			if err != nil {
				return err
			}
			ref := add
			if remove != "" {
				ref = remove
			}
			ids, err := resolveLabelIDs(labels, []string{ref})
			if err != nil {
				return err
			}
			if add != "" {
				if err := cc.Client.AddLabel(ctx, cardID, ids[0]); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "added label to %s\n", cardID)
			} else {
				if err := cc.Client.RemoveLabel(ctx, cardID, ids[0]); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "removed label from %s\n", cardID)
			}
			return nil
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	c.Flags().StringVar(&add, "add", "", "label name or id to add")
	c.Flags().StringVar(&remove, "remove", "", "label name or id to remove")
	return c
}

func cardCloseCmd() *cobra.Command {
	var boardRef string
	c := &cobra.Command{
		Use:   "close <card>",
		Short: "Archive (close) a card",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			ctx := context.Background()
			cardID, err := cc.resolveCardID(ctx, boardRef, args[0])
			if err != nil {
				return err
			}
			if err := cc.Client.ArchiveCard(ctx, cardID); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "archived card %s\n", cardID)
			return nil
		},
	}
	c.Flags().StringVar(&boardRef, "board", "", "board to search when card given by name")
	return c
}
