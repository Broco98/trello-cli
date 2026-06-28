package trello

import (
	"context"
	"net/http"
)

func (c *Client) GetBoards(ctx context.Context) ([]Board, error) {
	var out []Board
	err := c.do(ctx, http.MethodGet, "/members/me/boards", nil, nil, &out)
	return out, err
}

func (c *Client) GetBoard(ctx context.Context, id string) (Board, error) {
	var out Board
	err := c.do(ctx, http.MethodGet, "/boards/"+id, nil, nil, &out)
	return out, err
}

func (c *Client) GetLists(ctx context.Context, boardID string) ([]List, error) {
	var out []List
	err := c.do(ctx, http.MethodGet, "/boards/"+boardID+"/lists", nil, nil, &out)
	return out, err
}

func (c *Client) GetMe(ctx context.Context) (Member, error) {
	var out Member
	err := c.do(ctx, http.MethodGet, "/members/me", nil, nil, &out)
	return out, err
}
