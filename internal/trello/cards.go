package trello

import (
	"context"
	"net/http"
	"net/url"
	"strings"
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

type CardCreate struct {
	Name     string
	Desc     string
	Due      string
	IDList   string
	LabelIDs []string
}

type CardUpdate struct {
	Name   *string
	Desc   *string
	Due    *string
	IDList *string
}

func (c *Client) CreateCard(ctx context.Context, in CardCreate) (Card, error) {
	q := url.Values{}
	q.Set("name", in.Name)
	q.Set("idList", in.IDList)
	if in.Desc != "" {
		q.Set("desc", in.Desc)
	}
	if in.Due != "" {
		q.Set("due", in.Due)
	}
	if len(in.LabelIDs) > 0 {
		q.Set("idLabels", strings.Join(in.LabelIDs, ","))
	}
	var out Card
	err := c.do(ctx, http.MethodPost, "/cards", q, nil, &out)
	return out, err
}

func (c *Client) UpdateCard(ctx context.Context, id string, in CardUpdate) (Card, error) {
	q := url.Values{}
	if in.Name != nil {
		q.Set("name", *in.Name)
	}
	if in.Desc != nil {
		q.Set("desc", *in.Desc)
	}
	if in.Due != nil {
		q.Set("due", *in.Due)
	}
	if in.IDList != nil {
		q.Set("idList", *in.IDList)
	}
	var out Card
	err := c.do(ctx, http.MethodPut, "/cards/"+id, q, nil, &out)
	return out, err
}

func (c *Client) ArchiveCard(ctx context.Context, id string) error {
	q := url.Values{}
	q.Set("closed", "true")
	return c.do(ctx, http.MethodPut, "/cards/"+id, q, nil, nil)
}

func (c *Client) AddComment(ctx context.Context, cardID, text string) (Comment, error) {
	q := url.Values{}
	q.Set("text", text)
	var out Comment
	err := c.do(ctx, http.MethodPost, "/cards/"+cardID+"/actions/comments", q, nil, &out)
	return out, err
}

func (c *Client) AddLabel(ctx context.Context, cardID, labelID string) error {
	q := url.Values{}
	q.Set("value", labelID)
	return c.do(ctx, http.MethodPost, "/cards/"+cardID+"/idLabels", q, nil, nil)
}

func (c *Client) RemoveLabel(ctx context.Context, cardID, labelID string) error {
	return c.do(ctx, http.MethodDelete, "/cards/"+cardID+"/idLabels/"+labelID, nil, nil, nil)
}

func (c *Client) GetBoardLabels(ctx context.Context, boardID string) ([]Label, error) {
	q := url.Values{}
	q.Set("limit", "1000")
	var out []Label
	err := c.do(ctx, http.MethodGet, "/boards/"+boardID+"/labels", q, nil, &out)
	return out, err
}
