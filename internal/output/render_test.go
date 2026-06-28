package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintJSONAllFields(t *testing.T) {
	var buf bytes.Buffer
	in := map[string]any{"id": "1", "name": "A"}
	if err := PrintJSON(&buf, in, nil, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"name":"A"`) || !strings.Contains(buf.String(), `"id":"1"`) {
		t.Fatalf("got %q", buf.String())
	}
}

func TestPrintJSONFieldProjection(t *testing.T) {
	var buf bytes.Buffer
	in := []map[string]any{{"id": "1", "name": "A", "extra": "x"}}
	if err := PrintJSON(&buf, in, []string{"id", "name"}, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "extra") {
		t.Fatalf("projection leaked field: %q", buf.String())
	}
	if !strings.Contains(buf.String(), `"name":"A"`) {
		t.Fatalf("got %q", buf.String())
	}
}

func TestPrintJSONPrettyIndents(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintJSON(&buf, map[string]any{"id": "1"}, nil, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "\n  ") {
		t.Fatalf("pretty output should be indented: %q", buf.String())
	}
}

func TestPrintTableBorderless(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintTable(&buf, []string{"ID", "NAME"}, [][]string{{"1", "A"}}); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if strings.ContainsAny(got, "|+") {
		t.Fatalf("table must be borderless, got %q", got)
	}
	if !strings.Contains(got, "ID") || !strings.Contains(got, "A") {
		t.Fatalf("got %q", got)
	}
}
