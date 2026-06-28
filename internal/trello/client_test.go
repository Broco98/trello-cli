package trello

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Broco98/trello-cli/internal/output"
)

func TestDoInjectsAuthAndDecodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "K" || r.URL.Query().Get("token") != "T" {
			t.Errorf("missing auth params: %s", r.URL.RawQuery)
		}
		w.Write([]byte(`{"id":"b1","name":"Board One"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	var b Board
	if err := c.do(context.Background(), http.MethodGet, "/boards/b1", url.Values{}, nil, &b); err != nil {
		t.Fatal(err)
	}
	if b.Name != "Board One" {
		t.Fatalf("name = %q", b.Name)
	}
}

func TestDoMapsAuthError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	err := c.do(context.Background(), http.MethodGet, "/members/me", url.Values{}, nil, nil)
	ce, ok := err.(*output.CLIError)
	if !ok || ce.Code != output.ExitAuth {
		t.Fatalf("err = %v, want CLIError ExitAuth", err)
	}
}
