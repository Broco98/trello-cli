package resolve

import (
	"regexp"
	"strings"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
)

var idRe = regexp.MustCompile(`^[0-9a-fA-F]{24}$`)

func LooksLikeID(s string) bool { return idRe.MatchString(s) }

type named struct{ id, name string }

func match(items []named, ref, kind string) (string, error) {
	if LooksLikeID(ref) {
		for _, it := range items {
			if it.id == ref {
				return it.id, nil
			}
		}
		return "", output.NewError(output.ExitNotFound, "%s with id %q not found", kind, ref)
	}
	var hits []named
	for _, it := range items {
		if strings.EqualFold(it.name, ref) {
			hits = append(hits, it)
		}
	}
	switch len(hits) {
	case 0:
		return "", output.NewError(output.ExitNotFound, "%s %q not found", kind, ref)
	case 1:
		return hits[0].id, nil
	default:
		var b strings.Builder
		b.WriteString("ambiguous " + kind + " " + ref + "; candidates:")
		for _, h := range hits {
			b.WriteString("\n  " + h.id + "\t" + h.name)
		}
		return "", &output.CLIError{Code: output.ExitAmbiguous, Message: b.String()}
	}
}

func find(items []named, id string) string {
	for _, it := range items {
		if it.id == id {
			return it.id
		}
	}
	return ""
}

func MatchBoard(boards []trello.Board, ref string) (trello.Board, error) {
	items := make([]named, len(boards))
	for i, b := range boards {
		items[i] = named{b.ID, b.Name}
	}
	id, err := match(items, ref, "board")
	if err != nil {
		return trello.Board{}, err
	}
	for _, b := range boards {
		if b.ID == id {
			return b, nil
		}
	}
	return trello.Board{}, output.NewError(output.ExitNotFound, "board %q not found", ref)
}

func MatchList(lists []trello.List, ref string) (trello.List, error) {
	items := make([]named, len(lists))
	for i, l := range lists {
		items[i] = named{l.ID, l.Name}
	}
	id, err := match(items, ref, "list")
	if err != nil {
		return trello.List{}, err
	}
	for _, l := range lists {
		if l.ID == id {
			return l, nil
		}
	}
	return trello.List{}, output.NewError(output.ExitNotFound, "list %q not found", ref)
}

func MatchCard(cards []trello.Card, ref string) (trello.Card, error) {
	items := make([]named, len(cards))
	for i, cd := range cards {
		items[i] = named{cd.ID, cd.Name}
	}
	id, err := match(items, ref, "card")
	if err != nil {
		return trello.Card{}, err
	}
	for _, cd := range cards {
		if cd.ID == id {
			return cd, nil
		}
	}
	return trello.Card{}, output.NewError(output.ExitNotFound, "card %q not found", ref)
}

var _ = find // reserved for future direct id lookups
