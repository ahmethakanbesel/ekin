package posthog

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQuery(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth = r.URL.Path, r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"columns":["day","n"],"results":[["2026-12-10",3],["2026-12-11",4]]}`))
	}))
	defer srv.Close()

	c := Client{BaseURL: srv.URL, ProjectID: "123", APIKey: "phx_secret"}
	res, err := c.Query(t.Context(), "SELECT 1")
	if err != nil || len(res.Rows) != 2 || res.Columns[1] != "n" {
		t.Fatalf("%+v %v", res, err)
	}
	q := gotBody["query"].(map[string]any)
	if gotPath != "/api/projects/123/query/" || gotAuth != "Bearer phx_secret" || q["kind"] != "HogQLQuery" || q["query"] != "SELECT 1" {
		t.Fatal(gotPath, gotAuth, gotBody)
	}
}

func TestQueryErrors(t *testing.T) {
	status := http.StatusForbidden
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"type":"authentication_error","detail":"API key missing the query:read scope"}`))
	}))
	defer srv.Close()

	var apiErr *Error
	_, err := Client{BaseURL: srv.URL, ProjectID: "1", APIKey: "k"}.Query(t.Context(), "SELECT 1")
	if !errors.As(err, &apiErr) || apiErr.Status != 403 || apiErr.Detail != "API key missing the query:read scope" {
		t.Fatal(err)
	}
	status = http.StatusFound // a redirect is never followed, with the key in it
	if _, err := (Client{BaseURL: srv.URL, ProjectID: "1", APIKey: "k"}).Query(t.Context(), "SELECT 1"); err == nil {
		t.Fatal("a redirect was treated as success")
	}
	for name, c := range map[string]Client{
		"unknown region": {Region: "asia", ProjectID: "1", APIKey: "k"},
		"no region":      {ProjectID: "1", APIKey: "k"},
		"no key":         {Region: "eu", ProjectID: "1"},
		"no project":     {Region: "eu", APIKey: "k"},
	} {
		if _, err := c.Query(t.Context(), "SELECT 1"); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
