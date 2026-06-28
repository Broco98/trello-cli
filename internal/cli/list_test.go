package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderListsTable(t *testing.T) {
	var buf bytes.Buffer
	if err := renderLists(&buf, []trello.List{{ID: "l1", Name: "To Do", IDBoard: "b1"}}, OutputOpts{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "To Do") {
		t.Fatalf("got %q", buf.String())
	}
}
