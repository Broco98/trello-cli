package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderCardsTable(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCards(&buf, []trello.Card{{ID: "c1", Name: "Task", IDList: "l1"}}, OutputOpts{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Task") {
		t.Fatalf("got %q", buf.String())
	}
}

func TestRenderCardJSONAllFields(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCard(&buf, trello.Card{ID: "c1", Name: "Task", Desc: "d"}, OutputOpts{JSON: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"desc":"d"`) {
		t.Fatalf("got %q", buf.String())
	}
}
