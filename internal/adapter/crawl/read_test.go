package crawl_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahmethakanbesel/ekin/internal/adapter/crawl"
)

const article = `<!doctype html><html><head><title> Anksiyete  nedir? </title>
<meta name="description" content="Kısa özet."><script>var x = "not text";</script><style>p{}</style></head>
<body><nav><ul><li>Menu item</li></ul></nav><header><h1>Site banner</h1></header>
<main><h1>Anksiyete nedir?</h1><p>Anksiyete   bir
 duygudur.</p><h2>Belirtiler</h2><ul><li>Çarpıntı</li><li>Terleme</li></ul><h3>Ayrıntı</h3>
<form><p>Subscribe now</p></form><p>Son söz.</p></main><footer><p>Copyright</p></footer></body></html>`

func readSite(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		html := func(body string) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(body))
		}
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nDisallow: /private/\n"))
		case "/a":
			html(article)
		case "/private/a":
			html(article)
		case "/go":
			http.Redirect(w, r, "/a", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/pdf":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("%PDF"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRead(t *testing.T) {
	srv := readSite(t)
	tests := []struct {
		name    string
		path    string
		wantErr string
	}{
		{name: "a page", path: "/a"},
		{name: "a redirect is followed", path: "/go"},
		{name: "robots.txt keeps it out", path: "/private/a", wantErr: "robots.txt"},
		{name: "a missing page", path: "/nope", wantErr: "404"},
		{name: "not HTML", path: "/pdf", wantErr: "not an HTML page"},
		{name: "a redirect loop", path: "/loop", wantErr: "too many redirects"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := crawl.New(true).Read(context.Background(), srv.URL+tt.path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if doc.URL != srv.URL+"/a" || doc.Title != "Anksiyete nedir?" || doc.Description != "Kısa özet." {
				t.Fatalf("%+v", doc)
			}
			// Navigation, header, footer and form text are not content; headings are outlined.
			wantText := "Anksiyete bir duygudur.\nÇarpıntı\nTerleme\nSon söz."
			if doc.Text != wantText || doc.Words != 7 {
				t.Fatalf("text %q words %d", doc.Text, doc.Words)
			}
			want := []crawl.Heading{{1, "Anksiyete nedir?"}, {2, "Belirtiler"}, {3, "Ayrıntı"}}
			if len(doc.Headings) != len(want) {
				t.Fatalf("headings %+v", doc.Headings)
			}
			for i, h := range want {
				if doc.Headings[i] != h {
					t.Fatalf("headings %+v", doc.Headings)
				}
			}
		})
	}
}

func TestReadRefusesInternalAddresses(t *testing.T) {
	srv := readSite(t)
	_, err := crawl.New(false).Read(context.Background(), srv.URL+"/a")
	if !errors.Is(err, crawl.ErrPrivateAddress) {
		t.Fatalf("err = %v", err)
	}
	if _, err := crawl.New(true).Read(context.Background(), "file:///etc/passwd"); err == nil {
		t.Fatal("a non-web address was read")
	}
}

func TestReadCutsLongText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body>" + strings.Repeat("<p>"+strings.Repeat("çok ", 50)+"</p>", 100) + "</body></html>"))
	}))
	defer srv.Close()
	doc, err := crawl.New(true).Read(context.Background(), srv.URL+"/")
	if err != nil || len(doc.Text) > crawl.ReadTextMax+300 || doc.Words != 5000 {
		t.Fatalf("len %d words %d err %v", len(doc.Text), doc.Words, err)
	}
}

func TestProbe(t *testing.T) {
	srv := readSite(t)
	tests := []struct {
		name    string
		path    string
		want    int
		wantErr bool
	}{
		{name: "a page", path: "/a", want: 200},
		{name: "a redirect to a page", path: "/go", want: 200},
		{name: "a missing page", path: "/nope", want: 404},
		{name: "a file, not read", path: "/pdf", want: 200},
		{name: "a redirect loop", path: "/loop", wantErr: true},
		{name: "robots.txt does not matter to a link check", path: "/private/a", want: 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := crawl.New(true).Probe(context.Background(), srv.URL+tt.path)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("got %d, %v; want %d (error %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
	if _, err := crawl.New(false).Probe(context.Background(), srv.URL+"/a"); !errors.Is(err, crawl.ErrPrivateAddress) {
		t.Fatalf("an internal address was probed: %v", err)
	}
	if _, err := crawl.New(true).Probe(context.Background(), "ftp://x/y"); err == nil {
		t.Fatal("a non-web address was probed")
	}
}
