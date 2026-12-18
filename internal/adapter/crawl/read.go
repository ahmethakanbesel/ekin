package crawl

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const (
	// ReadTextMax is the most visible text a read page keeps, in bytes.
	ReadTextMax = 6000
	maxHeadings = 40
	maxRedirect = 3
)

// Heading is one h1–h3 of a read page.
type Heading struct {
	Level int
	Text  string
}

// Document is one page read for its content rather than crawled for its links.
type Document struct {
	URL         string
	Title       string
	Description string
	Headings    []Heading
	// Words counts the page's visible words.
	Words int
	// Text is the page's body text, paragraph by paragraph, cut to ReadTextMax.
	Text string
}

// ErrDisallowed is a page robots.txt keeps EkinBot off.
var ErrDisallowed = fmt.Errorf("crawl: robots.txt disallows the page")

// Read fetches one web page, as EkinBot and within its robots.txt, and returns
// its outline and text. It follows up to three redirects, each checked the same
// way, and never reads an internal address unless the crawler allows them. Only
// HTML pages that answer 200 are read.
func (c *Crawler) Read(ctx context.Context, rawURL string) (Document, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Document{}, fmt.Errorf("crawl: invalid page URL %q", rawURL)
	}
	for hop := 0; hop <= maxRedirect; hop++ {
		origin := &url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/"}
		rob, err := c.robots(ctx, origin)
		if err != nil {
			return Document{}, err
		}
		if !rob.Allowed(agentToken, requestPath(u)) {
			return Document{}, ErrDisallowed
		}
		r, err := c.get(ctx, u.String(), func(h http.Header) bool {
			mt := mediaType(h)
			return mt == "text/html" || mt == "application/xhtml+xml"
		}, maxPageBytes)
		if err != nil {
			return Document{}, err
		}
		switch {
		case r.status >= 300 && r.status < 400 && r.location != "":
			next, err := u.Parse(r.location)
			if err != nil || (next.Scheme != "http" && next.Scheme != "https") || next.Host == "" {
				return Document{}, fmt.Errorf("crawl: bad redirect from %s", u)
			}
			u = next
		case r.status != http.StatusOK:
			return Document{}, fmt.Errorf("crawl: %s answered %d", u, r.status)
		case len(r.body) == 0:
			return Document{}, fmt.Errorf("crawl: %s is not an HTML page", u)
		default:
			doc := readable(r.body)
			doc.URL = u.String()
			return doc, nil
		}
	}
	return Document{}, fmt.Errorf("crawl: too many redirects from %s", rawURL)
}

// readable extracts the outline and body text of an HTML page. Navigation,
// headers, footers, asides, forms and scripts are not content.
func readable(body []byte) Document {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return Document{}
	}
	var (
		doc   Document
		text  strings.Builder
		words int
	)
	addText := func(s string) {
		s = collapse(s)
		if s == "" {
			return
		}
		words += len(strings.Fields(s))
		if text.Len() < ReadTextMax {
			if text.Len() > 0 {
				text.WriteByte('\n')
			}
			text.WriteString(s)
		}
	}
	var walk func(n *html.Node, skip bool)
	walk = func(n *html.Node, skip bool) {
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.Title:
				if doc.Title == "" && !insideSVG(n) {
					doc.Title = collapse(textOf(n))
				}
				return
			case atom.Meta:
				if strings.EqualFold(attr(n, "name"), "description") && doc.Description == "" {
					doc.Description = collapse(attr(n, "content"))
				}
			case atom.Script, atom.Style, atom.Noscript, atom.Template, atom.Svg, atom.Iframe, atom.Head:
				if n.DataAtom == atom.Head {
					for c := n.FirstChild; c != nil; c = c.NextSibling {
						walk(c, skip)
					}
				}
				return
			case atom.Nav, atom.Header, atom.Footer, atom.Aside, atom.Form, atom.Button, atom.Select:
				skip = true
			case atom.H1, atom.H2, atom.H3:
				if !skip && len(doc.Headings) < maxHeadings {
					if t := collapse(textOf(n)); t != "" {
						doc.Headings = append(doc.Headings, Heading{Level: int(n.Data[1] - '0'), Text: t})
					}
				}
				return
			case atom.P, atom.Li, atom.Blockquote, atom.Td:
				if !skip {
					addText(textOf(n))
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, skip)
		}
	}
	walk(root, false)
	doc.Words, doc.Text = words, text.String()
	if len(doc.Text) > ReadTextMax {
		doc.Text = strings.ToValidUTF8(doc.Text[:ReadTextMax], "")
	}
	return doc
}

// Probe reports the status a web address finally answers, following up to three
// redirects, without reading its body or consulting robots.txt: it checks that
// a link someone cites exists. A page that fails to answer returns the error.
func (c *Crawler) Probe(ctx context.Context, rawURL string) (int, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return 0, fmt.Errorf("crawl: invalid address %q", rawURL)
	}
	for hop := 0; hop <= maxRedirect; hop++ {
		r, err := c.get(ctx, u.String(), func(http.Header) bool { return false }, 0)
		if err != nil {
			return 0, err
		}
		if r.status < 300 || r.status >= 400 || r.location == "" {
			return r.status, nil
		}
		next, err := u.Parse(r.location)
		if err != nil || (next.Scheme != "http" && next.Scheme != "https") || next.Host == "" {
			return r.status, nil
		}
		u = next
	}
	return 0, fmt.Errorf("crawl: too many redirects from %s", rawURL)
}
