package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderBoardsTable(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBoards(&buf, []trello.Board{{ID: "b1", Name: "Work"}}, OutputOpts{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "b1") || !strings.Contains(buf.String(), "Work") {
		t.Fatalf("got %q", buf.String())
	}
}

func TestRenderBoardsJSONProjection(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBoards(&buf, []trello.Board{{ID: "b1", Name: "Work"}}, OutputOpts{JSON: true, Fields: []string{"id"}}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "Work") || !strings.Contains(buf.String(), `"id":"b1"`) {
		t.Fatalf("got %q", buf.String())
	}
}
