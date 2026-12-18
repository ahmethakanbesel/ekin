package crawl_test

import (
	"context"
	"errors"
	"fmt"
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
		var b strings.Builder
		for i := range 100 {
			fmt.Fprintf(&b, "<p>%s %d</p>", strings.Repeat("çok ", 49), i)
		}
		_, _ = w.Write([]byte("<html><body>" + b.String() + "</body></html>"))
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

func TestReadKeepsTheContentOnly(t *testing.T) {
	const prose = "Ruminasyon, zihinde tekrar eden olumsuz düşüncelerin döngüsüdür ve kişiyi yorar."
	tests := []struct {
		name    string
		body    string
		want    []string
		wantNot []string
		words   int
	}{
		{name: "main content only", body: `<body><div class="menu"><ul><li>Oyunlar</li><li>Programlar</li></ul></div>
			<ul><li>Ara</li><li>Üye Girişi</li></ul>
			<main><h1>Ruminasyon</h1><p>` + prose + `</p><ul><li>Uykusuzluk</li></ul></main>
			<div class="cookie-bar"><p>Çerezleri kabul edin ve devam edin lütfen.</p></div></body>`,
			want: []string{prose, "Uykusuzluk"}, wantNot: []string{"Oyunlar", "Üye Girişi", "Çerezleri"}, words: 11},
		{name: "article chosen by size", body: `<body><article><p>Kısa bir not buraya yazıldı ama.</p></article>
			<article><p>` + prose + `</p></article></body>`,
			want: []string{prose}, wantNot: []string{"Kısa bir not"}, words: 10},
		{name: "no main: short lines, noise classes and link lists are dropped", body: `<body>
			<ul><li>Ara</li><li>Blog</li><li>Üye Girişi</li></ul>
			<div class="cookie-notice"><p>Bu site çerez kullanır, devam ederek kabul edersiniz.</p></div>
			<div role="dialog"><p>Bültenimize abone olun ve fırsatları kaçırmayın hemen.</p></div>
			<p aria-hidden="true">Gizli bir metin burada duruyor aslında bak.</p>
			<ul><li><a href="/a">Birinci bağlantı metni burada</a></li></ul>
			<p>` + prose + `</p><div class="page-with-sidebar"><p>Sayfanın içinde yer alan gerçek bir paragraf burada.</p></div></body>`,
			want: []string{prose, "gerçek bir paragraf"}, wantNot: []string{"Üye Girişi", "çerez", "Bülten", "Gizli", "bağlantı"}, words: 18},
		{name: "text in bare divs, with a menu of divs beside it", body: `<body><div class="top"><div>Ana sayfa</div><div>Blog</div></div>
			<div id="content"><div>` + prose + `</div><div>Ruminasyon günlük hayatta <b>uyku düzenini</b> ve <a href="/x">odaklanmayı</a> bozabilir.</div>
			<div class="cookie-bar"><div>Çerezleri kabul ediyor musunuz, devam edin lütfen.</div></div></div></body>`,
			want: []string{prose, "uyku düzenini ve odaklanmayı bozabilir"}, wantNot: []string{"Ana sayfa", "Çerezleri"}, words: 18},
		{name: "a repeated line is kept once", body: `<body><p>` + prose + `</p><p>` + prose + `</p></body>`, want: []string{prose}, words: 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/robots.txt" {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html><head><title>T</title></head>" + tt.body + "</html>"))
			}))
			defer srv.Close()
			doc, err := crawl.New(true).Read(context.Background(), srv.URL+"/")
			if err != nil || doc.Title != "T" {
				t.Fatal(doc, err)
			}
			for _, w := range tt.want {
				if !strings.Contains(doc.Text, w) {
					t.Errorf("text lacks %q: %q", w, doc.Text)
				}
			}
			for _, w := range tt.wantNot {
				if strings.Contains(doc.Text, w) {
					t.Errorf("text has %q: %q", w, doc.Text)
				}
			}
			if doc.Words != tt.words {
				t.Errorf("words = %d, want %d (%q)", doc.Words, tt.words, doc.Text)
			}
		})
	}
}
