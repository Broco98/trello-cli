package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/auth"
	"github.com/Broco98/trello-cli/internal/trello"
)

func TestRenderAuthStatus(t *testing.T) {
	var buf bytes.Buffer
	renderAuthStatus(&buf, auth.Creds{Key: "k", Token: "secrettoken", Source: "env"}, trello.Member{Username: "alice"})
	out := buf.String()
	if !strings.Contains(out, "env") || !strings.Contains(out, "alice") {
		t.Fatalf("want source and account, got %q", out)
	}
	if strings.Contains(out, "secrettoken") {
		t.Fatalf("status must not print the token: %q", out)
	}
}
