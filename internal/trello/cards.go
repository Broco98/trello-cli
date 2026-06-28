package trello

import (
	"context"
	"net/http"
)

func (c *Client) GetBoardCards(ctx context.Context, boardID string) ([]Card, error) {
	var out []Card
	err := c.do(ctx, http.MethodGet, "/boards/"+boardID+"/cards", nil, nil, &out)
	return out, err
}

func (c *Client) GetListCards(ctx context.Context, listID string) ([]Card, error) {
	var out []Card
	err := c.do(ctx, http.MethodGet, "/lists/"+listID+"/cards", nil, nil, &out)
	return out, err
}

func (c *Client) GetCard(ctx context.Context, id string) (Card, error) {
	var out Card
	err := c.do(ctx, http.MethodGet, "/cards/"+id, nil, nil, &out)
	return out, err
}
