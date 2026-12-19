package production

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/ahmethakanbesel/ekin/pkg/fold"
)

// AuditInput is what an article is checked against.
type AuditInput struct {
	Title, Description, Body string
	// Keyword is the search term the article targets; empty skips its checks.
	Keyword string
	// Sources is the text of every source the author was given (sources/*.md),
	// so a link found in it is one the author did not invent.
	Sources string
	// Own is the site's host; links to it, and relative links, are internal.
	Own string
	// TargetWords is the length the brief asked for; 0 skips the length check.
	TargetWords int
	// Related are the addresses of the site's pages that already cover the keyword.
	Related []string
}

const (
	// openingWords is how far into the body a keyword still counts as the opening.
	openingWords = 150
	// maxLinkFindings bounds how many unsourced links one audit names.
	maxLinkFindings = 5
	minKeywordWord  = 3
	// lengthSlack is how far an article's length may stray from the brief's, in
	// percent, before the reviewer is told. Drafting fails outright much further out.
	lengthSlack = 20
)

var (
	mdLink = regexp.MustCompile(`!?\[[^\]]*\]\(\s*<?([^)\s>]+)`)
	// hrefAttr catches the links of HTML and Astro markup.
	hrefAttr = regexp.MustCompile(`(?i)\b(?:href|src)\s*=\s*["']([^"']+)["']`)
	bareURL  = regexp.MustCompile(`https?://[^\s)\]>"']+`)
	mdImage  = regexp.MustCompile(`!\[\s*\]\(`)
)

// AuditArticle checks a drafted article the way a careful editor would before
// a person reads it and returns what needs a look, most important first. These
// are findings for the reviewer, not failures: a draft that has some is still a
// draft. Unsourced links come first because they are how a reference gets
// invented.
func AuditArticle(in AuditInput) []string {
	var out []string
	external, internal := links(in)
	unsourced := unsourcedLinks(in, external)
	for i, key := range unsourced {
		if i == maxLinkFindings {
			out = append(out, fmt.Sprintf("…and %d more links that are in none of the sources.", len(unsourced)-maxLinkFindings))
			break
		}
		out = append(out, fmt.Sprintf("Links to %s, which is in none of the sources the author was given: confirm it exists and says what the article says.", key))
	}

	if words := keywordWords(in.Keyword); len(words) > 0 {
		var missing []string
		if !containsAll(fold.String(in.Title), words) {
			missing = append(missing, "the title")
		}
		if !containsAll(fold.String(firstWords(in.Body, openingWords)), words) {
			missing = append(missing, "the opening")
		}
		if !containsAll(fold.String(in.Description), words) {
			missing = append(missing, "the description")
		}
		if len(missing) > 0 {
			out = append(out, fmt.Sprintf("The target keyword %q is missing from %s.", in.Keyword, strings.Join(missing, ", ")))
		}
	}
	if len(in.Related) > 0 && !linksTo(internal, in.Related) {
		out = append(out, fmt.Sprintf("Links to none of the site's pages on this topic (such as %s).", in.Related[0]))
	}
	if in.TargetWords > 0 {
		words := countWords(stripMarkdownNoise(in.Body))
		if words*100 < in.TargetWords*(100-lengthSlack) || words*100 > in.TargetWords*(100+lengthSlack) {
			out = append(out, fmt.Sprintf("The article is %d words; the brief asked for about %d.", words, in.TargetWords))
		}
	}
	if n := len(mdImage.FindAllString(in.Body, -1)); n > 0 {
		out = append(out, fmt.Sprintf("%d image(s) have no alt text.", n))
	}
	if len(strings.Fields(in.Body)) >= 600 && !strings.Contains("\n"+in.Body, "\n## ") {
		out = append(out, "A long article with no subheadings (##): hard to scan, and harder for answer engines to quote.")
	}
	return out
}

// links returns the article's external links (normalized, once each, in
// order) and the paths of its internal ones.
func links(in AuditInput) (external, internal []string) {
	seen := map[string]bool{}
	own := strings.TrimPrefix(strings.ToLower(in.Own), "www.")
	for _, raw := range slices.Concat(captures(mdLink, in.Body), captures(hrefAttr, in.Body), bareURL.FindAllString(in.Body, -1)) {
		u, err := url.Parse(strings.TrimRight(raw, ".,;:"))
		if err != nil {
			continue
		}
		if u.Host == "" { // relative or an anchor, a mailto: or tel:
			if u.Scheme == "" && strings.HasPrefix(u.Path, "/") {
				internal = append(internal, u.Path)
			}
			continue
		}
		host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		if own != "" && (host == own || strings.HasSuffix(host, "."+own)) {
			internal = append(internal, u.Path)
			continue
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			continue
		}
		if key := normalizeURL(u); !seen[key] {
			seen[key] = true
			external = append(external, key)
		}
	}
	return external, internal
}

// unsourcedLinks are the external links that appear in none of the sources.
func unsourcedLinks(in AuditInput, external []string) []string {
	sources := normalizeAll(bareURL.FindAllString(in.Sources, -1))
	var out []string
	for _, key := range external {
		if !sources[key] {
			out = append(out, key)
		}
	}
	return out
}

// UnsourcedLinks are the article's external links that appear in none of its
// sources, as "host/path" without a scheme: the ones worth checking exist.
func UnsourcedLinks(in AuditInput) []string {
	external, _ := links(in)
	return unsourcedLinks(in, external)
}

func captures(re *regexp.Regexp, s string) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

// normalizeURL reduces an address to what identifies the page: no scheme, no
// www, no fragment, no utm_ parameters, no trailing slash.
func normalizeURL(u *url.URL) string {
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(strings.ToLower(k), "utm_") {
			q.Del(k)
		}
	}
	key := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") + strings.TrimRight(u.EscapedPath(), "/")
	if enc := q.Encode(); enc != "" {
		key += "?" + enc
	}
	return key
}

func normalizeAll(urls []string) map[string]bool {
	out := map[string]bool{}
	for _, raw := range urls {
		if u, err := url.Parse(strings.TrimRight(raw, ".,;:")); err == nil && u.Host != "" {
			out[normalizeURL(u)] = true
		}
	}
	return out
}

func keywordWords(keyword string) []string {
	var out []string
	for _, w := range strings.Fields(fold.String(keyword)) {
		if len([]rune(w)) >= minKeywordWord {
			out = append(out, w)
		}
	}
	return out
}

func containsAll(haystack string, words []string) bool {
	for _, w := range words {
		if !strings.Contains(haystack, w) {
			return false
		}
	}
	return true
}

func firstWords(s string, n int) string {
	f := strings.Fields(s)
	return strings.Join(f[:min(n, len(f))], " ")
}

// linksTo reports whether any internal path is the path of one of the related pages.
func linksTo(paths, related []string) bool {
	want := map[string]bool{}
	for _, r := range related {
		if u, err := url.Parse(r); err == nil {
			want[strings.TrimRight(u.Path, "/")] = true
		}
	}
	for _, p := range paths {
		if want[strings.TrimRight(p, "/")] {
			return true
		}
	}
	return false
}

// AddedLinks are the links a patch adds: external ones as "host/path" and
// internal ones as paths. A link the patch also removes (text moved or
// reworded around it) is not new, and neither are assets such as images,
// styles and downloads, which are not pages.
func AddedLinks(patch, own string) (external, internal []string) {
	var added, removed strings.Builder
	for line := range strings.Lines(patch) {
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"):
		case strings.HasPrefix(line, "+"):
			added.WriteString(line[1:])
		case strings.HasPrefix(line, "-"):
			removed.WriteString(line[1:])
		}
	}
	ext, in := links(AuditInput{Body: added.String(), Own: own})
	oldExt, oldIn := links(AuditInput{Body: removed.String(), Own: own})
	for _, e := range ext {
		if !slices.Contains(oldExt, e) {
			external = append(external, e)
		}
	}
	seen := map[string]bool{}
	for _, p := range in {
		key := strings.TrimRight(p, "/")
		switch path.Ext(key) {
		case "", ".html", ".htm":
		default:
			continue // an asset, not a page
		}
		if seen[key] || slices.ContainsFunc(oldIn, func(o string) bool { return strings.TrimRight(o, "/") == key }) {
			continue
		}
		seen[key] = true
		internal = append(internal, p)
	}
	return external, internal
}
