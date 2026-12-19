package production

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/agenttool"
	sitedomain "github.com/ahmethakanbesel/ekin/internal/domain/site/v1"
	storydomain "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
)

// Pages looks up crawled pages by address.
type Pages func(ctx context.Context, workspaceID uuid.UUID, urls []string) ([]sitedomain.Page, error)

// auditChange checks the links a change adds, the way auditDraft checks an
// article's: a link to a page the crawl does not know, or one that redirects or
// fails, and a new external link, whether it loads or not, because the agent
// may have taken it from third-party text. It returns the findings as a note for
// the reviewer, "" when there is nothing to say. It never fails a draft.
func (s *Service) auditChange(ctx context.Context, st *storydomain.Story, dir string) string {
	raw, err := os.ReadFile(filepath.Join(dir, agenttool.PatchFile)) //nolint:gosec // our work dir
	if err != nil {
		return ""
	}
	var base, own string
	if s.sites != nil {
		if site, err := s.sites.ChangeSite(ctx, st.WorkspaceID()); err == nil {
			if u, err := url.Parse(site.URL); err == nil {
				base, own = strings.TrimRight(u.Scheme+"://"+u.Host, "/"), u.Hostname()
			}
		}
	}
	external, internal := AddedLinks(string(raw), own)
	var findings []string
	findings = append(findings, s.checkInternal(ctx, st.WorkspaceID(), base, internal)...)
	for i, key := range external {
		if i == maxLinkFindings {
			findings = append(findings, fmt.Sprintf("…and %d more new external links.", len(external)-maxLinkFindings))
			break
		}
		if s.links != nil && i < maxAuditProbes {
			if status, err := s.links(ctx, "https://"+key); err != nil || status >= 400 {
				findings = append(findings, fmt.Sprintf("Adds a link to %s, which does not load (%s).", key, probeResult(status, err)))
				continue
			}
		}
		findings = append(findings, fmt.Sprintf("Adds a link to %s that the page did not have: confirm it says what the text says.", key))
	}
	if len(findings) == 0 {
		return ""
	}
	return "\n\nEkin's checks:\n- " + strings.Join(findings, "\n- ")
}

// checkInternal looks the new internal links up in the latest crawl.
func (s *Service) checkInternal(ctx context.Context, ws uuid.UUID, base string, paths []string) []string {
	if s.pages == nil || base == "" || len(paths) == 0 {
		return nil
	}
	var urls []string
	for _, p := range paths {
		trim := strings.TrimRight(p, "/")
		urls = append(urls, base+trim, base+trim+"/")
	}
	pages, err := s.pages(ctx, ws, urls)
	if err != nil {
		return nil // what cannot be checked is left out
	}
	crawled := map[string]sitedomain.Page{}
	for _, pg := range pages {
		crawled[strings.TrimRight(pg.URL, "/")] = pg
	}
	var out []string
	for i, p := range paths {
		if i == maxLinkFindings {
			out = append(out, fmt.Sprintf("…and %d more new internal links.", len(paths)-maxLinkFindings))
			break
		}
		pg, ok := crawled[base+strings.TrimRight(p, "/")]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("Links to %s, which is not a page in the latest crawl: confirm it exists (it may be new in this change).", p))
		case pg.RedirectTo != "":
			out = append(out, fmt.Sprintf("Links to %s, which redirects to %s: link to the final page.", p, pg.RedirectTo))
		case pg.Status >= 400 || pg.Status == 0:
			out = append(out, fmt.Sprintf("Links to %s, which the latest crawl could not load (%s).", p, probeResult(pg.Status, nil)))
		}
	}
	return out
}
