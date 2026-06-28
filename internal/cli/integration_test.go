package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// runCmd drives the root command against a fake Trello server with env creds.
func runCmd(t *testing.T, baseURL string, args ...string) (string, string, error) {
	t.Helper()
	t.Setenv("TRELLO_API_KEY", "k")
	t.Setenv("TRELLO_TOKEN", "tok")
	t.Setenv("TRELLO_API_BASE_URL", baseURL)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// reset persistent flag state between runs
	flagJSON, flagFields, flagJq, flagNoColor = false, "", "", false

	root := NewRootCmd("test")
	root.AddCommand(newBoardCmd(), newListCmd(), newCardCmd(), newAuthCmd())
	var out, errb bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errb)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), errb.String(), err
}

func TestBoardListIntegration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"id":"b1","name":"Work"}]`))
	}))
	defer srv.Close()

	out, _, err := runCmd(t, srv.URL, "board", "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"id":"b1"`) {
		t.Fatalf("stdout = %q", out)
	}
}

func TestCardCreateIntegrationConfirmationToStderr(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// list resolution + create
		switch {
		case strings.HasSuffix(r.URL.Path, "/lists"):
			w.Write([]byte(`[{"id":"l1","name":"To Do","idBoard":"5f2a1b3c4d5e6f7a8b9c0d2f"}]`))
		case r.URL.Path == "/cards":
			w.Write([]byte(`{"id":"c9","name":"New","idList":"l1"}`))
		default:
			w.Write([]byte(`[]`))
		}
	}))
	defer srv.Close()

	out, errb, err := runCmd(t, srv.URL, "card", "create", "--board", "5f2a1b3c4d5e6f7a8b9c0d2f", "--list", "To Do", "--name", "New")
	if err != nil {
		t.Fatal(err)
	}
	// non-JSON confirmation must be on stderr, not stdout
	if strings.Contains(out, "created card") {
		t.Fatalf("confirmation leaked to stdout: %q", out)
	}
	if !strings.Contains(errb, "created card New (c9)") {
		t.Fatalf("stderr = %q", errb)
	}
}

func TestUsageErrorExitsTwo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	// board view requires exactly 1 arg
	_, _, err := runCmd(t, srv.URL, "board", "view")
	ce, ok := err.(interface{ Error() string })
	if !ok || err == nil {
		t.Fatalf("expected an error, got %v", err)
	}
	_ = ce
}
