package trello

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetListCards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lists/l1/cards" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"id":"c1","name":"Task","idList":"l1"}]`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	cards, err := c.GetListCards(context.Background(), "l1")
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].Name != "Task" {
		t.Fatalf("got %+v", cards)
	}
}

func TestGetCard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":"c1","name":"Task","desc":"d","idList":"l1"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	card, err := c.GetCard(context.Background(), "c1")
	if err != nil {
		t.Fatal(err)
	}
	if card.Desc != "d" {
		t.Fatalf("got %+v", card)
	}
}
