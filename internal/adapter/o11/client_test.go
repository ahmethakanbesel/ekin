package o11

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestWallet(t *testing.T) {
	calls := 0
	c := Client{APIKey: "secret", CardID: "card", HTTP: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil || r.Header.Get("Authorization") != "Bearer secret" || body["cardId"] != "card" || r.Method != "POST" || r.URL.Host != "go.o11.ai" {
			t.Fatal("invalid request")
		}
		var result string
		switch r.URL.Path {
		case "/v1/balance":
			result = `{"status":"active","availableMicros":"123","reservedMicros":"3"}`
		case "/v1/call":
			if body["tool"] != "search" || body["idempotencyKey"] != "stable" || body["maxCostMicros"] != "30" || body["credentialMode"] != "platform" {
				t.Fatal(body)
			}
			result = `{"id":"abc","state":"queued"}`
		case "/v1/get_invocation":
			if body["id"] != "abc" {
				t.Fatal(body)
			}
			result = `{"id":"abc","state":"succeeded","billedMicros":"20","result":{"ok":true}}`
		default:
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(result))}, nil
	})}}
	ctx := t.Context()
	b, err := c.Balance(ctx)
	if err != nil || b.Available != 123 || b.Reserved != 3 {
		t.Fatal(b, err)
	}
	for _, cap := range []int64{0, -1} {
		if _, err := c.Call(ctx, "search", "stable", nil, cap); err == nil {
			t.Fatal("invalid cap accepted")
		}
	}
	if _, err := c.Call(ctx, "search", "", nil, 30); err == nil {
		t.Fatal("missing key accepted")
	}
	r, err := c.Call(ctx, "search", "stable", map[string]any{"q": "test"}, 30)
	if err != nil || r.State != "queued" || r.Billed != nil {
		t.Fatal(r, err)
	}
	r, err = c.Poll(ctx, r.ID)
	if err != nil || r.Billed == nil || *r.Billed != 20 || calls != 3 {
		t.Fatal(r, err)
	}
}

func TestInvalidReceipt(t *testing.T) {
	for _, status := range []int{200, 401, 429, 500} {
		c := Client{APIKey: "token", HTTP: &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"error":"private"}`))}, nil
		})}}
		if _, err := c.Poll(t.Context(), "abc"); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal(err)
		}
	}
}
