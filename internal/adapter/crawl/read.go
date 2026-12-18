package crawl

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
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

// noiseHints are class and id names of page furniture that sits outside the
// navigation elements: cookie notices, share bars, comment threads, menus.
var noiseHints = []string{"cookie", "consent", "gdpr", "banner", "sidebar", "widget", "comment", "share", "social", "breadcrumb", "popup", "modal", "newsletter", "related", "advert", "promo", "menu", "navbar", "toast", "subscribe", "skip"}

// noiseRoles are ARIA landmarks that are not the page's content.
var noiseRoles = []string{"navigation", "banner", "contentinfo", "complementary", "dialog", "alertdialog", "search", "form"}

// minLoose is the fewest words a line must have when the page marks no main
// content: a lone "Login" or "Contact" is a menu item, not prose.
const minLoose = 4

// isNoise reports whether an element is page furniture: hidden, an ARIA
// landmark other than main content, or named like a cookie notice or sidebar. A
// class counts when it is a hint or starts with one ("cookie-bar"), so a wrapper
// such as "page-with-sidebar" does not hide the page.
func isNoise(n *html.Node) bool {
	for _, a := range n.Attr {
		switch a.Key {
		case "hidden":
			return true
		case "aria-hidden":
			if a.Val == "true" {
				return true
			}
		case "role":
			if slices.Contains(noiseRoles, strings.ToLower(a.Val)) {
				return true
			}
		case "class", "id":
			for _, name := range strings.Fields(strings.ToLower(a.Val)) {
				for _, h := range noiseHints {
					if name == h || strings.HasPrefix(name, h+"-") || strings.HasPrefix(name, h+"_") {
						return true
					}
				}
			}
		}
	}
	return false
}

// mainContent finds the element that holds the page's own content: <main>, a
// role="main" element, or the <article> with the most text. It returns nil when
// the page marks none.
func mainContent(root *html.Node) *html.Node {
	var main, article *html.Node
	best := 0
	var find func(n *html.Node)
	find = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch {
			case main == nil && (n.DataAtom == atom.Main || strings.EqualFold(attr(n, "role"), "main")):
				main = n
			case n.DataAtom == atom.Article:
				if l := len(textOf(n)); l > best {
					article, best = n, l
				}
			}
		}
		for c := n.FirstChild; c != nil && main == nil; c = c.NextSibling {
			find(c)
		}
	}
	find(root)
	if main != nil {
		return main
	}
	return article
}

// blockAtoms are the elements that start a block of their own.
var blockAtoms = map[atom.Atom]bool{
	atom.Div: true, atom.Section: true, atom.P: true, atom.Ul: true, atom.Ol: true, atom.Li: true, atom.Table: true,
	atom.Tr: true, atom.Td: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Blockquote: true, atom.Article: true, atom.Main: true, atom.Nav: true, atom.Header: true, atom.Footer: true,
	atom.Aside: true, atom.Form: true, atom.Dl: true, atom.Dd: true, atom.Dt: true, atom.Pre: true, atom.Figure: true,
}

// hasBlock reports whether a block element has another block inside it.
func hasBlock(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (blockAtoms[c.DataAtom] || hasBlock(c)) {
			return true
		}
	}
	return false
}

// linkShare is the fraction of a node's text that sits inside links.
func linkShare(n *html.Node) float64 {
	total, linked := 0, 0
	var walk func(n *html.Node, inLink bool)
	walk = func(n *html.Node, inLink bool) {
		if n.Type == html.TextNode {
			l := len(strings.TrimSpace(n.Data))
			total += l
			if inLink {
				linked += l
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, inLink || (n.Type == html.ElementNode && n.DataAtom == atom.A))
		}
	}
	walk(n, false)
	if total == 0 {
		return 0
	}
	return float64(linked) / float64(total)
}

// readable extracts the outline and body text of an HTML page. It reads the
// page's marked main content when there is one, else the whole body; either way
// navigation, headers, footers, asides, forms, scripts, cookie notices and the
// like are not content, nor are lines made mostly of links.
func readable(body []byte) Document {
	root, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return Document{}
	}
	var (
		doc   Document
		text  strings.Builder
		words int
		seen  = map[string]bool{}
	)
	scope := mainContent(root)
	minWords := 1
	if scope == nil {
		scope, minWords = root, minLoose
	}
	addText := func(n *html.Node) {
		s := collapse(textOf(n))
		w := len(strings.Fields(s))
		if s == "" || w < minWords || seen[s] || linkShare(n) > 0.8 {
			return
		}
		seen[s] = true
		words += w
		if text.Len() < ReadTextMax {
			if text.Len() > 0 {
				text.WriteByte('\n')
			}
			text.WriteString(s)
		}
	}
	// The title and description are read from the whole document, the body from scope.
	var meta func(n *html.Node)
	meta = func(n *html.Node) {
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
			case atom.Body:
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			meta(c)
		}
	}
	meta(root)
	var walk func(n *html.Node, skip bool)
	walk = func(n *html.Node, skip bool) {
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.Title, atom.Script, atom.Style, atom.Noscript, atom.Template, atom.Svg, atom.Iframe:
				return
			case atom.Head:
				return
			case atom.Nav, atom.Header, atom.Footer, atom.Aside, atom.Form, atom.Button, atom.Select, atom.Dialog:
				skip = true
			case atom.H1, atom.H2, atom.H3:
				if !skip && !isNoise(n) && len(doc.Headings) < maxHeadings {
					if t := collapse(textOf(n)); t != "" {
						doc.Headings = append(doc.Headings, Heading{Level: int(n.Data[1] - '0'), Text: t})
					}
				}
				return
			case atom.P, atom.Li, atom.Blockquote, atom.Td:
				if !skip && !isNoise(n) {
					addText(n)
				}
				return
			case atom.Div, atom.Section, atom.Span, atom.Dd, atom.Dt:
				// A block with no block inside it is a line of text, however
				// the page wrote it: many sites use bare divs for paragraphs.
				if !skip && !isNoise(n) && n != scope && !hasBlock(n) {
					addText(n)
					return
				}
			}
			if n != scope && n.DataAtom != atom.Html && n.DataAtom != atom.Body && isNoise(n) {
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, skip)
		}
	}
	walk(scope, false)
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
