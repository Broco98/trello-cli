package cli

import (
	"reflect"
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
)

func TestParseFields(t *testing.T) {
	got := parseFields(" id , name ,, ")
	want := []string{"id", "name"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestParseFieldsEmpty(t *testing.T) {
	if got := parseFields(""); len(got) != 0 {
		t.Fatalf("got %v want empty", got)
	}
}

func TestExactArgsMapsToUsageExit(t *testing.T) {
	root := NewRootCmd("test")
	err := exactArgs(1)(root, []string{})
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitUsage {
		t.Fatalf("err = %v, want CLIError ExitUsage", err)
	}
}
