package trello

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetBoards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/members/me/boards" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"id":"b1","name":"One"},{"id":"b2","name":"Two"}]`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	boards, err := c.GetBoards(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != 2 || boards[1].Name != "Two" {
		t.Fatalf("got %+v", boards)
	}
}

func TestGetBoardByID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/boards/b1" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`{"id":"b1","name":"One"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	b, err := c.GetBoard(context.Background(), "b1")
	if err != nil || b.Name != "One" {
		t.Fatalf("b=%+v err=%v", b, err)
	}
}

func TestGetLists(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/boards/b1/lists" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`[{"id":"l1","name":"To Do","idBoard":"b1"}]`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	lists, err := c.GetLists(context.Background(), "b1")
	if err != nil {
		t.Fatal(err)
	}
	if len(lists) != 1 || lists[0].Name != "To Do" {
		t.Fatalf("got %+v", lists)
	}
}

func TestGetMe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/members/me" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Write([]byte(`{"id":"m1","username":"alice","fullName":"Alice"}`))
	}))
	defer srv.Close()

	c := New("K", "T").WithBaseURL(srv.URL)
	me, err := c.GetMe(context.Background())
	if err != nil || me.Username != "alice" {
		t.Fatalf("me=%+v err=%v", me, err)
	}
}
