package resolve

import (
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/trello"
)

var boards = []trello.Board{
	{ID: "5f2a1b3c4d5e6f7a8b9c0d1e", Name: "Work"},
	{ID: "5f2a1b3c4d5e6f7a8b9c0d2f", Name: "Personal"},
	{ID: "5f2a1b3c4d5e6f7a8b9c0d3a", Name: "Work"},
}

func TestMatchBoardByID(t *testing.T) {
	b, err := MatchBoard(boards, "5f2a1b3c4d5e6f7a8b9c0d2f")
	if err != nil || b.Name != "Personal" {
		t.Fatalf("b=%+v err=%v", b, err)
	}
}

func TestMatchBoardByNameCaseInsensitive(t *testing.T) {
	b, err := MatchBoard(boards, "personal")
	if err != nil || b.ID != "5f2a1b3c4d5e6f7a8b9c0d2f" {
		t.Fatalf("b=%+v err=%v", b, err)
	}
}

func TestMatchBoardNotFound(t *testing.T) {
	_, err := MatchBoard(boards, "Nope")
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitNotFound {
		t.Fatalf("err=%v", err)
	}
}

func TestMatchBoardAmbiguous(t *testing.T) {
	_, err := MatchBoard(boards, "Work")
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitAmbiguous {
		t.Fatalf("err=%v", err)
	}
}

func TestLooksLikeID(t *testing.T) {
	if !LooksLikeID("5f2a1b3c4d5e6f7a8b9c0d1e") {
		t.Fatal("24-hex should look like an id")
	}
	if LooksLikeID("Work") {
		t.Fatal("a name is not an id")
	}
}
