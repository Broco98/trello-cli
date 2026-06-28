package trello

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Broco98/trello-cli/internal/output"
)

const defaultBaseURL = "https://api.trello.com/1"

type Client struct {
	key, token string
	baseURL    string
	http       *http.Client
}

func New(key, token string) *Client {
	return &Client{key: key, token: token, baseURL: defaultBaseURL, http: http.DefaultClient}
}

func (c *Client) WithBaseURL(u string) *Client         { c.baseURL = strings.TrimRight(u, "/"); return c }
func (c *Client) WithHTTPClient(h *http.Client) *Client { c.http = h; return c }

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	if query == nil {
		query = url.Values{}
	}
	query.Set("key", c.key)
	query.Set("token", c.token)

	var reqBody io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(raw)
	}

	u := c.baseURL + path + "?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return output.NewError(output.ExitError, "request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return mapStatus(resp.StatusCode, path)
	}
	if out == nil {
		return nil
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

func mapStatus(status int, path string) error {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return output.NewError(output.ExitAuth, "authentication failed (HTTP %d); run `trello auth login` or check TRELLO_API_KEY/TRELLO_TOKEN", status)
	case http.StatusNotFound:
		return output.NewError(output.ExitNotFound, "resource not found: %s", path)
	default:
		return output.NewError(output.ExitError, "trello API error: HTTP %d on %s", status, path)
	}
}
