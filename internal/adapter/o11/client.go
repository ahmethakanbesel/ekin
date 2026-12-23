// Package o11 calls the hosted o11 wallet. Each client belongs to one connection.
package o11

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	APIKey string
	CardID string
	HTTP   *http.Client
}

type Balance struct {
	Available int64  `json:"availableMicros,string"`
	Reserved  int64  `json:"reservedMicros,string"`
	Status    string `json:"status"`
}

func (c Client) Balance(ctx context.Context) (Balance, error) {
	var b Balance
	err := c.post(ctx, "balance", map[string]any{}, &b)
	if err == nil && b.Status == "" {
		err = errors.New("o11: missing wallet status")
	}
	return b, err
}

// Receipt may still be pending on HTTP success. A missing charge is not zero.
type Receipt struct {
	Key    string          `json:"idempotencyKey"`
	ID     string          `json:"id"`
	State  string          `json:"state"`
	Billed *int64          `json:"billedMicros,string"`
	Result json.RawMessage `json:"result"`
}

// Call quotes and executes through o11. Persist key and ceiling before submitting.
// On a lost response retry only with the identical key and parameters.
func (c Client) Call(ctx context.Context, tool, key string, params map[string]any, ceiling int64) (Receipt, error) {
	if strings.TrimSpace(tool) == "" || strings.TrimSpace(key) == "" || ceiling <= 0 {
		return Receipt{}, errors.New("o11: tool, idempotency key and positive spending cap required")
	}
	return c.receipt(ctx, "call", map[string]any{"tool": tool, "params": params, "idempotencyKey": key, "maxCostMicros": fmt.Sprint(ceiling), "credentialMode": "platform"})
}

func (c Client) Poll(ctx context.Context, id string) (Receipt, error) {
	if id == "" {
		return Receipt{}, errors.New("o11: missing invocation id")
	}
	return c.receipt(ctx, "get_invocation", map[string]any{"id": id, "waitSeconds": 25})
}

func (c Client) receipt(ctx context.Context, op string, body map[string]any) (Receipt, error) {
	var r Receipt
	if err := c.post(ctx, op, body, &r); err != nil {
		return Receipt{}, err
	}
	if r.ID == "" || r.State == "" || (op == "get_invocation" && r.ID != body["id"]) {
		return Receipt{}, errors.New("o11: invalid invocation receipt")
	}
	return r, nil
}

func (c Client) post(ctx context.Context, op string, body map[string]any, out any) error {
	if strings.TrimSpace(c.APIKey) == "" {
		return errors.New("o11: missing API key")
	}
	if c.CardID != "" {
		body["cardId"] = c.CardID
	}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://go.o11.ai/v1/"+op, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{}
	if c.HTTP != nil {
		client = *c.HTTP
	}
	if client.Timeout == 0 {
		client.Timeout = 60 * time.Second
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("o11: %s returned HTTP %d", op, resp.StatusCode)
	}
	const maxBytes = 16 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > maxBytes || json.Unmarshal(raw, out) != nil {
		return errors.New("o11: invalid or oversized response")
	}
	return nil
}
