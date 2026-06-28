package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderCardCreatedConfirmation(t *testing.T) {
	var buf bytes.Buffer
	renderCardCreated(&buf, trello.Card{ID: "c9", Name: "New", IDList: "l1"}, OutputOpts{})
	if !strings.Contains(buf.String(), "c9") {
		t.Fatalf("got %q", buf.String())
	}
}

func TestResolveLabelIDs(t *testing.T) {
	labels := []trello.Label{{ID: "lz", Name: "bug"}}
	ids, err := resolveLabelIDs(labels, []string{"bug"})
	if err != nil || len(ids) != 1 || ids[0] != "lz" {
		t.Fatalf("ids=%v err=%v", ids, err)
	}
	_, err = resolveLabelIDs(labels, []string{"nope"})
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitNotFound {
		t.Fatalf("err=%v want ExitNotFound", err)
	}
}
