package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type Client struct {
	base, repo, token, etag string
	http                    *http.Client
}

func NewClient(token, repo string) *Client {
	return &Client{
		base:  "https://api.github.com",
		repo:  repo,
		token: token,
		http:  &http.Client{Timeout: 20 * time.Second},
	}
}

func (c *Client) request(ctx context.Context, path, etag string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/repos/"+c.repo+"/"+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	return c.http.Do(req)
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	res, err := c.request(ctx, path, "")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("github %s: %s", path, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func (c *Client) events(ctx context.Context) ([]Event, time.Duration, error) {
	wait := time.Minute
	res, err := c.request(ctx, "events?per_page=100", c.etag)
	if err != nil {
		return nil, wait, err
	}
	defer res.Body.Close()
	if s, err := strconv.Atoi(res.Header.Get("X-Poll-Interval")); err == nil {
		wait = max(wait, time.Duration(s)*time.Second)
	}
	switch res.StatusCode {
	case http.StatusNotModified:
		return nil, wait, nil
	case http.StatusOK:
	default:
		return nil, wait, fmt.Errorf("github events: %s", res.Status)
	}
	var events []Event
	if err := json.NewDecoder(res.Body).Decode(&events); err != nil {
		return nil, wait, err
	}
	c.etag = res.Header.Get("ETag")
	return events, wait, nil
}
