package auth

import (
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
)

func TestResolveFlagBeatsEnv(t *testing.T) {
	t.Setenv("TRELLO_API_KEY", "envkey")
	t.Setenv("TRELLO_TOKEN", "envtoken")
	c, err := Resolve("flagkey", "flagtoken")
	if err != nil {
		t.Fatal(err)
	}
	if c.Key != "flagkey" || c.Token != "flagtoken" || c.Source != "flag" {
		t.Fatalf("got %+v", c)
	}
}

func TestResolveEnvWhenNoFlag(t *testing.T) {
	t.Setenv("TRELLO_API_KEY", "envkey")
	t.Setenv("TRELLO_TOKEN", "envtoken")
	c, err := Resolve("", "")
	if err != nil {
		t.Fatal(err)
	}
	if c.Key != "envkey" || c.Source != "env" {
		t.Fatalf("got %+v", c)
	}
}

func TestResolveMissingIsAuthError(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("TRELLO_API_KEY", "")
	t.Setenv("TRELLO_TOKEN", "")
	UseMockKeychain()
	_, err := Resolve("", "")
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitAuth {
		t.Fatalf("err = %v, want CLIError ExitAuth", err)
	}
}
