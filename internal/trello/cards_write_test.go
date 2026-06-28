package trello

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateCardSendsParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cards" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("name") != "New" || q.Get("idList") != "l1" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		if q.Get("idLabels") != "la,lb" {
			t.Errorf("idLabels = %q, want comma-joined la,lb", q.Get("idLabels"))
		}
		w.Write([]byte(`{"id":"c9","name":"New","idList":"l1"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	card, err := c.CreateCard(context.Background(), CardCreate{Name: "New", IDList: "l1", LabelIDs: []string{"la", "lb"}})
	if err != nil {
		t.Fatal(err)
	}
	if card.ID != "c9" {
		t.Fatalf("got %+v", card)
	}
}

func TestUpdateCardSendsOnlySetFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodPut || r.URL.Path != "/cards/c1" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if _, ok := q["name"]; ok {
			t.Errorf("name should not be sent when nil: %s", r.URL.RawQuery)
		}
		if q.Get("idList") != "l2" {
			t.Errorf("idList = %q", q.Get("idList"))
		}
		w.Write([]byte(`{"id":"c1","name":"Old","idList":"l2"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	l2 := "l2"
	if _, err := c.UpdateCard(context.Background(), "c1", CardUpdate{IDList: &l2}); err != nil {
		t.Fatal(err)
	}
}

func TestArchiveCardUsesClosedParam(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Query().Get("closed") != "true" {
			t.Errorf("got %s closed=%s", r.Method, r.URL.Query().Get("closed"))
		}
		w.Write([]byte(`{"id":"c9"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	if err := c.ArchiveCard(context.Background(), "c9"); err != nil {
		t.Fatal(err)
	}
}

func TestAddCommentPostsText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cards/c1/actions/comments" || r.URL.Query().Get("text") != "hi" {
			t.Errorf("got %s %s text=%s", r.Method, r.URL.Path, r.URL.Query().Get("text"))
		}
		w.Write([]byte(`{"id":"a1","text":"hi"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	com, err := c.AddComment(context.Background(), "c1", "hi")
	if err != nil || com.ID != "a1" {
		t.Fatalf("com=%+v err=%v", com, err)
	}
}

func TestAddAndRemoveLabel(t *testing.T) {
	add := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cards/c1/idLabels" || r.URL.Query().Get("value") != "lz" {
			t.Errorf("add: got %s %s value=%s", r.Method, r.URL.Path, r.URL.Query().Get("value"))
		}
	}))
	defer add.Close()
	rm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/cards/c1/idLabels/lz" {
			t.Errorf("rm: got %s %s", r.Method, r.URL.Path)
		}
	}))
	defer rm.Close()

	if err := New("K", "T").WithBaseURL(add.URL).AddLabel(context.Background(), "c1", "lz"); err != nil {
		t.Fatal(err)
	}
	if err := New("K", "T").WithBaseURL(rm.URL).RemoveLabel(context.Background(), "c1", "lz"); err != nil {
		t.Fatal(err)
	}
}

func TestGetBoardLabelsUsesLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/boards/b1/labels" || r.URL.Query().Get("limit") != "1000" {
			t.Errorf("got %s limit=%s", r.URL.Path, r.URL.Query().Get("limit"))
		}
		w.Write([]byte(`[{"id":"lz","name":"bug","color":"red"}]`))
	}))
	defer srv.Close()

	labels, err := New("K", "T").WithBaseURL(srv.URL).GetBoardLabels(context.Background(), "b1")
	if err != nil || len(labels) != 1 || labels[0].Name != "bug" {
		t.Fatalf("labels=%+v err=%v", labels, err)
	}
}
