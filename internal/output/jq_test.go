package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunJQSelectsField(t *testing.T) {
	var buf bytes.Buffer
	in := []map[string]any{{"id": "1", "name": "A"}, {"id": "2", "name": "B"}}
	if err := RunJQ(&buf, in, ".[].name", false); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, `"A"`) || !strings.Contains(got, `"B"`) {
		t.Fatalf("got %q", got)
	}
}

func TestRunJQInvalidExpr(t *testing.T) {
	var buf bytes.Buffer
	if err := RunJQ(&buf, map[string]any{}, ".[", false); err == nil {
		t.Fatal("invalid jq expr should error")
	}
}
