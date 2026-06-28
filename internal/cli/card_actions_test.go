package cli

import (
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
)

func TestLabelXOR(t *testing.T) {
	if err := labelXOR("a", ""); err != nil {
		t.Fatalf("add-only should be valid: %v", err)
	}
	if err := labelXOR("", "b"); err != nil {
		t.Fatalf("remove-only should be valid: %v", err)
	}
	for _, bad := range [][2]string{{"", ""}, {"a", "b"}} {
		err := labelXOR(bad[0], bad[1])
		ce, ok := err.(*output.CLIError)
		if !ok || ce.Code != output.ExitUsage {
			t.Fatalf("labelXOR(%q,%q) = %v, want ExitUsage", bad[0], bad[1], err)
		}
	}
}

func TestCardActionsRegistered(t *testing.T) {
	cmd := newCardCmd()
	want := map[string]bool{"comment": false, "label": false, "close": false}
	for _, sub := range cmd.Commands() {
		if _, ok := want[sub.Name()]; ok {
			want[sub.Name()] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Fatalf("card subcommand %q not registered", name)
		}
	}
}
