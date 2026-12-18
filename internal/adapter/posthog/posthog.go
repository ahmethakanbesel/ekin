// Package posthog reads a project's event aggregates from PostHog Cloud through
// its HogQL query API. It needs a personal API key with the query:read scope.
package posthog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Regions are the PostHog Cloud hosts. Self-hosted instances are not supported.
var Regions = map[string]string{"eu": "https://eu.posthog.com", "us": "https://us.posthog.com"}

// Error is an answer PostHog refused with a 4xx status.
type Error struct {
	Status int
	Detail string
}

func (e *Error) Error() string { return fmt.Sprintf("posthog: HTTP %d: %s", e.Status, e.Detail) }

// Client queries one PostHog project.
type Client struct {
	Region    string // eu | us
	ProjectID string
	APIKey    string //nolint:gosec // a request credential, never serialised
	HTTP      *http.Client
	// BaseURL replaces the region's host, for tests.
	BaseURL string
}

// Result is a query's rows; every cell is raw JSON.
type Result struct {
	Columns []string
	Rows    [][]json.RawMessage
}

const maxResponse = 16 << 20

// Query runs one HogQL statement.
func (c Client) Query(ctx context.Context, hogql string) (Result, error) {
	base := c.BaseURL
	if base == "" {
		var ok bool
		if base, ok = Regions[c.Region]; !ok {
			return Result{}, fmt.Errorf("posthog: unknown region %q", c.Region)
		}
	}
	if strings.TrimSpace(c.APIKey) == "" || strings.TrimSpace(c.ProjectID) == "" {
		return Result{}, errors.New("posthog: project ID and API key required")
	}
	body, err := json.Marshal(map[string]any{"name": "ekin", "query": map[string]any{"kind": "HogQLQuery", "query": hogql}})
	if err != nil {
		return Result{}, err
	}
	endpoint := strings.TrimRight(base, "/") + "/api/projects/" + url.PathEscape(c.ProjectID) + "/query/"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	hc := http.Client{Timeout: 90 * time.Second}
	if c.HTTP != nil {
		hc = *c.HTTP
	}
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := hc.Do(req) //nolint:gosec // fixed PostHog Cloud hosts
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if err != nil {
		return Result{}, err
	}
	if len(raw) > maxResponse {
		return Result{}, errors.New("posthog: response too large")
	}
	if res.StatusCode != http.StatusOK {
		var e struct {
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(raw, &e)
		if e.Detail == "" {
			e.Detail = string(raw[:min(len(raw), 200)])
		}
		return Result{}, &Error{Status: res.StatusCode, Detail: e.Detail}
	}
	var out struct {
		Columns []string            `json:"columns"`
		Results [][]json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return Result{}, fmt.Errorf("posthog: invalid response: %w", err)
	}
	return Result{Columns: out.Columns, Rows: out.Results}, nil
}
