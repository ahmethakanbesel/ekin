# Ekin — product and architecture plan

Ekin is a self-hosted growth agent for a team's website and channels. It turns ideas,
knowledge-base documents and SEO opportunities into YouTube videos and blog articles,
audits the site and proposes fixes to its code as pull requests, tracks whether AI
answer engines cite it, and measures what each published change did. Everything runs
unattended and every piece waits for human review before it goes out. For small teams
anywhere; content in English or Turkish.

Update this file whenever a decision below changes.

## 1. Scope

- **Pipelines** produce content on a cron schedule or on demand.
  - Output is a video, an article, or both. Both is optional, never required.
  - When a pipeline produces both, one is the **lead** and the other is derived from it
    (video → article that embeds and expands it; article → one or more shorts cut from it).
  - Language per pipeline: `en` (the default) or `tr`. Articles may be translated into the
    other language for parity.
  - Source strategy per pipeline: a **prompt** (system-prompt-like brief), the
    **knowledge base** (referenced documents and page ranges), or **SEO opportunities**
    (OpenSEO, later).
  - Schedule: cron expression + IANA timezone + how many items per run. Manual-only
    pipelines have no schedule.
- **Ad-hoc jobs**: a structured form (kind, count, duration, orientation, language,
  style, knowledge refs) plus a free-text idea. Runs in the background, emails on finish.
- **Review**: every deliverable waits in review. Feedback (optionally timestamped and
  scoped to script / voice / visuals / metadata) sends it back to the agent for another
  revision. Approve or reject per deliverable.
- **Publishing**: YouTube (private upload → public on approval, after the API audit
  passes) and the marketing site's Astro content collections via git commit.
- **Shorts from long videos**: once a long video is live, moments of it (spans of whole
  sentences, found by the agent or chosen by a person) become vertical shorts that speak
  that slice of its narration with a new 9:16 composition (docs/shorts.md). Limits come
  from `EKIN_SHORTS_*`.
- **Knowledge base**: upload PDF / TXT / MD / EPUB, extract text per page, estimate tokens
  per page, preview in the browser, reference several documents and page ranges at once.
  Only the referenced pages are given to the agent. No RAG / indexing for now.
- **Media library**: music, stock videos and photos kept per workspace for reuse
  (docs/library.md). Uploaded files are processed with ffmpeg; each pipeline or request
  picks, per kind, whether drafts compose and search fresh, use the library only, or
  look there first. Usage is counted, never limited. Optionally (per kind, off by default)
  drafts' Pexels stock and composed scores are saved as they finish; once the video is
  decided only what its last revision used is kept.
- **Thumbnails**: a long video gets 1–4 designed thumbnail variants (3 by default) drawn
  on a page of their own; the reviewer picks one, rewords them in place or sends notes
  on them alone, none of which renders the video again (docs/thumbnails.md). Shorts
  keep a frame of the video.
- **Captions**: every narrated revision offers its narration as SRT and WebVTT, made on
  request from the word timings.
- **Team notes**: one note per revision, written and edited by people, never read by
  the agent.
- **Deduplication**: every idea is compared against previous stories before production.
- **Multi-user ready**: everything is scoped to a workspace; users have roles.

### Site growth (milestones 10–15)

The site is the workspace's website as a git repository plus its public URL. Ekin
never hosts it and never migrates it into a CMS: it reads the live site, edits the
repository, and changes reach the site only through a commit or a pull request that a
person approved.

- **Site**: one per workspace: its address, a page limit per crawl (500 by default, at
  most 5000) and a crawl schedule (weekly by default, daily, or only on demand). A new
  site, or one moved to another address, is crawled at once; a move drops the old
  pages and findings. The site keeps the build command; the repository itself stays the
  blog target's (Settings › Publishing › Blog), which changes publish through too.
  Competitors' sites are followed from Site › Competitors.
- **Crawl and inventory**: robots.txt and the sitemaps (falling back to following
  internal links, capped) give the page inventory: URL, status, redirect target,
  title, meta description, canonical, `h1`, structured-data types, word count, internal
  links in and out, first and last seen. Plain HTTP fetches; headless Chrome only for a
  site that renders client-side, opted into per site.
- **Audit**: deterministic rules in Go turn the inventory into **findings** (rule,
  severity, page, evidence), each with a stable key so a rerun updates, reopens or
  resolves it rather than duplicating it. Rules cover status and redirect chains,
  missing or duplicate titles and descriptions, canonicals, `h1`, broken internal links,
  orphan pages, sitemap drift, structured data, `llms.txt`, and whether robots.txt lets
  AI crawlers (GPTBot, ClaudeBot, PerplexityBot, Google-Extended, …) in. Core Web Vitals
  come from the PageSpeed Insights API when a key is set.
- **Changes**: a third deliverable kind, `change`, next to `video` and `article`. Its
  source is a set of findings, an SEO opportunity that an existing page should cover,
  or a prompt ("add a comparison page against X"). The agent works in a shallow checkout
  of the repository, writes the edit, runs the site's build through `ekin tool build`,
  and leaves a diff and a summary saying which findings it addresses. Review shows the
  diff (and the host's preview deployment when the PR has one); feedback resumes the
  session as for any deliverable; approval publishes it through the site's publish mode.
- **Pull requests and merge tracking**: in pull-request mode, publishing an article or
  a change pushes a branch (`ekin/<slug>`) and opens a PR. The deliverable then waits in
  **merging** while the server checks the PR every few minutes: merged → **published** at the live URL;
  closed without merging → **failed** with that reason (Retry opens a fresh PR).
- **Measurement**: Google Search Console (OAuth, read-only) is pulled daily as clicks,
  impressions and average position per page and per query. Each published article or
  change shows its page's 28 days before against the days since, and the digest says
  what moved. Ekin keeps those daily aggregates only; it never collects raw visitor
  events itself.
- **AI visibility**: a workspace keeps a set of prompts its buyers would ask
  (drafted by the agent from the SEO profile and competitors, edited by people). A
  scheduled run asks each configured model through OpenRouter and records whether the
  brand is mentioned, where, which URLs are cited and which competitors appear. Every
  run states its call count before it starts and a monthly cap stops it.
- **Competitors**: a scheduled sitemap diff of each competitor's site records new and
  removed pages; new pages become signals for SEO opportunities and change ideas.
- **Pipelines as playbooks**: pipelines gain `findings` (fix the most severe open
  findings, N per run), `visibility` (cover prompts where the brand is missing) and
  `refresh` (improve the page that already targets a keyword) as source strategies, and
  `change` as an output.

Not in scope yet: visitor identification, outreach, CRM sync, ads, A/B tests, hosting.

## 2. Decisions

| Topic | Decision |
|---|---|
| Orchestration | Go backend. No n8n. |
| Database | SQLite (`modernc.org/sqlite`, CGO-free), WAL, one writer connection. Litestream to S3 for backup. |
| Job queue | Own small queue on SQLite behind a `Queue` port (lease, heartbeat, retry, unique keys). |
| Remote workers | `ekin worker` with `EKIN_REMOTE_URL` + `EKIN_WORKER_TOKEN` claims agent and render jobs over the worker API, downloads the job's work dir, runs it locally and uploads the result — never touching the database or blob store. |
| Blob storage | `BlobStore` port: `fs` driver (Mac / dev), `s3` driver (VPS: R2 or Hetzner). |
| API | OpenAPI 3.1 spec-first, `oapi-codegen` strict server on `net/http` ServeMux, typed TS client. |
| Web UI | Bun, React, TanStack (Router, Query, Form, Table), shadcn on Base UI, oxc (oxlint), tsgo. Static build embedded in the Go binary. |
| Authoring agent | Claude Code headless (`claude -p`) behind an `Agent` port with an explicit tool allow-list: file tools plus `Bash(ekin tool:*)`. The agent's tools (`tts`, `frame`, `check`, `stock`, `music`) are `ekin tool` subcommands rather than an MCP server — simpler, and the same binary on every host. Host settings, plugins and MCP servers are off except for the agent-based OpenSEO refresh (used only without an API key). |
| Decision model | OpenRouter `typesafe/jev-1.13` for typed decisions only: the duplicate-idea verdict for titles that are similar but not identical (trigram score 0.35–0.6). Ideas themselves come from Claude Code with a JSON schema. |
| Render engine | **Vanilla** (docs/benchmarks/render.md): `composition.html` + `window.ekin.renderAt(t)` driven by Go chromedp, frames piped to ffmpeg. `HeadlessExperimental.beginFrame` in chrome-headless-shell on Linux (3–13× faster on 0.5–1 vCPU), screenshots on macOS. Remotion: licence cost; Revideo: canvas-only, broken with ffmpeg 8. |
| TTS | `Speech` port. English: Kokoro-82M (timestamped ONNX). Turkish: okur-tts (with word timings from its duration predictor). |
| Music | `Music` port. MVP: procedural — the agent writes a Tone.js score rendered offline in Chromium. Paid API (Lyria) may follow. Or a library track (`music.json`), cut to length and faded out. |
| Stock media | Pexels video and photos (no audio); clips are transcoded to short VP8 WebM so the composition can seek them frame by frame. Or library items, through `ekin tool library`. |
| Blog | Markdown with the site's frontmatter committed to `marketing/src/content/blog/{tr,en}` in one commit through the GitHub Git Data API — onto the branch, or onto `ekin/<slug>-<job>` with a pull request against it — or written into a local checkout. Video embeds become privacy-enhanced iframes. No CMS migration. |
| Merge tracking | `ekin serve` calls `CheckMerges` every `EKIN_MERGE_POLL` (5m): one GET per open pull request, no jobs. Not a job chain, so days of waiting leave no trail of jobs. The branch name ends in the publish job's id, so a retried attempt finds its own pull request and a new publication gets a fresh branch. |
| Site crawl | `internal/adapter/crawl`: Go `net/http`, one request at a time with `EKIN_CRAWL_DELAY` (500ms) between them or a longer Crawl-delay (up to 10s); robots.txt obeyed as `EkinBot` (`pkg/robots`, RFC 9309); redirects recorded, not followed; `golang.org/x/net/html` for parsing. The dialer refuses loopback, private and link-local addresses after DNS resolution unless `EKIN_CRAWL_ALLOW_PRIVATE`. A `site.crawl` job on the io queue, one per workspace at a time; a crawl unfinished after 3h running (6h queued) is taken as stopped. The latest crawl's pages replace the inventory (first seen kept); page bodies are not kept. |
| Competitor checks | A `competitor.check` job on the io queue per competitor, due a week after the last (a failed check waits a week too). Only sitemaps are read, as for the site (robots.txt, its Sitemap lines or /sitemap.xml), and the titles of up to 20 new pages. Known pages are kept with first and last seen and when they dropped out; a page listed again counts as new again. Signals are acted on by people (keyword, change), never automatically. |
| Audit rules | Plain Go functions over the inventory, table-tested; no model decides whether a title is missing. The agent only writes fixes. |
| Finding claims | A change claims its findings (`claimed_by`, `claimed_at`) so no other change takes them; rejecting or deleting the change releases them, a crawl that resolves or reopens a finding clears its claim, and a claim older than 14 days lapses. A findings pipeline's change takes up to 10 findings of the most severe rule with unclaimed ones; one from the Site page takes up to 25. |
| Change agent | Same `Agent` port, its own job kind (`change.draft`) so remote hybrid workers never take it. The work dir's `repo/` is the GitHub tarball of the branch's tip (no git remote, so no token on disk) or the local checkout's files, committed once locally as the base; the change is the diff against it. Allow-list: file tools plus `Bash(ekin tool build)`, `Bash(ekin tool run:*)` and `Bash(ekin tool diff)`, nothing else from the shell. `run` executes one script of the repository with node in the build's scrubbed environment (plus `CHROME_PATH`) and keeps what it writes, for files the site generates, such as PDFs. The build command (site settings) runs in its own process group with a scrubbed environment (PATH, a HOME inside the work dir, CI=true) and a 15-minute limit; afterwards the repository is reset to its pre-build tree, so build output never enters the change. Ekin reruns the build itself when the agent's last passing build was on other edits. Revisions archive the work dir without `repo/`; another host rebuilds it from the base commit and the patch. A change may not touch `.github/` and is capped at 200 files and a 4 MB patch. |
| Git publishing | GitHub Git Data API as today; pull-request mode adds a branch ref and `POST /pulls`. A change's pull request branches from the commit it was made on; a change committed to the branch is refused when the compare API shows someone changed one of its files since. Deletions are tree entries with a null SHA. A local checkout gets the patch applied (`git apply`), uncommitted. A `git` adapter for other hosts may follow. |
| Search Console | The Google OAuth client already used for YouTube, connected separately with the `webmasters.readonly` scope; the refresh token is sealed like the channel's. An `analytics.sync` job on the io queue, due 24h after the last; it fetches `date × page` and `date × query` rows (25k per request, 100k per dimension) and replaces those days. A 4xx from Google is recorded on the connection and not retried until the next day. Pages match a publication's URL with or without a trailing slash; a change is measured on the pages of the findings it fixed. |
| AI visibility models | OpenRouter (already a credential), so one key reaches several answer engines' models. Answers are kept for 90 days; mentions and citations for good. A `visibility.run` job on the io queue asks one call at a time and records each answer as it goes, so a retried job resumes; the cap counts the month's answers (failed calls too). Mentions are word-boundary matches in Go, not a model's judgement; the rank orders the brands by first mention. Models `o11/chatgpt-search` and `o11/gemini-search` ask the real ChatGPT and Gemini search (what a signed-out person sees) through the workspace's o11 wallet instead of OpenRouter; see Keyword metrics below. |
| Notifications | In-app feed + SMTP digests (one email per person per flush, `EKIN_NOTIFY_EVERY`). Invitations are emailed when SMTP is set. |
| Deployment | Dokploy, Compose type (needs `cpuset` / `cpu_shares`). Also runs natively on macOS. |

## 3. Runtime topology

```
ekin serve    API + embedded web UI + scheduler tick
ekin worker   job runner: agent, tts, render, extract, io queues
ekin migrate  schema migrations
ekin mcp      stdio MCP server given to Claude Code (per job)
```

- **VPS**: `serve` and `worker` containers, SQLite on a volume, Litestream sidecar.
- **Mac**: native `serve` + `worker` (Chromium, VideoToolbox, MLX and the Claude login work
  without containers), `fs` blob driver.
- **Hybrid**: a Mac worker leases heavy jobs from the VPS API over Tailscale; the VPS sets
  those queues' concurrency to 0.

## 4. Throttling (no time windows)

Runtime-editable settings, with env defaults:

| Setting | VPS default | Purpose |
|---|---|---|
| `queue.<name>.concurrency` | agent 1, render 1, tts 1, extract 1, io 2 | 0 disables a queue on that host |
| `heavy.exclusive` | true | agent / render / tts never overlap |
| `heavy.cooldown` | 30s | pause between heavy jobs |
| `render.duty_cycle` | 1.0 | sleep between frames (0.25 = 4× slower) |
| `render.preview_scale` / `render.final_scale` | 0.5 / 1.0 | review at 540p, final at 1080p after approval (up to 2.0: 1440p · 2K or 2160p · 4K, with stock fetched and kept at that size); a preview that covers the final (as sharp, same frame rate) is reused instead. Mac: preview 1.0, since screenshot capture costs the same at 540p |
| `render.preview_fps` / `render.final_fps` | 30 / 30 | preview 15, 24 or 30; final 30 or 60. A workspace, then a pipeline or ad-hoc request, can override these and the scales (see Settings layers) |
| `render.chunks`, `render.encoder`, `render.gpu` | 1, libx264, off | Mac: chunks = cores, h264_videotoolbox, gpu on |
| `ffmpeg.threads`, `process.nice` | 1, 19 | |
| `worker.paused` | false | global pause |

Container ceiling on the VPS: `cpuset: "1"`, `cpu_shares: 64`, `cpus: 0.5`,
`mem_limit` = `memswap_limit` = 1.5g, `blkio_weight: 100`.

## 5. Bounded contexts

| Context | Aggregates |
|---|---|
| identity | User, Session, Membership (role), Invitation |
| workspace | Workspace (timezone) |
| pipeline | Pipeline (language, outputs, source, schedule, status) |
| knowledge | Document, Page, Ref (document + page ranges), Coverage |
| library | Asset (music, video, photo; uploaded, Pexels or composed), Usage, media source Policy |
| seo | Opportunity (keyword, volume, difficulty, intent), SEO profile |
| voice | Voice settings per language (engine voice, speed, pauses, seed, quality), pronunciation dictionary, per-pipeline override |
| template | Template (house style: guide, palette, fonts, music mood); built-ins in code, workspace copies and agent drafts in the database |
| story | Story (idea, brief, sources, target keyword) owning deliverables: video / article / change as lead, derived or translation; Revision (thumbnail variants, team note); Feedback |
| publishing | Channel (YouTube, sealed refresh token), BlogTarget (becomes the site's git settings), Publication, pull request |
| site | Site (address, page limit, schedule), Crawl (facts: robots.txt, sitemaps, llms.txt, AI crawlers blocked), Page, Finding (rule + page; open, resolved, ignored) |
| analytics | Search Console connection, daily page and query metrics |
| visibility | Prompt, Run, Answer (mentions, citations) |
| job | Job (queue, kind, unique key, attempts, lease) |
| settings | Host profiles (throttle) and credentials (sealed, override env) |
| defaults | Workspace production defaults (model, effort, self-review, render quality and frame rate, first review, media sources, thumbnails) and default template |
| notify | Email digests |

A derived deliverable starts once its lead is live (published, or ready when no publisher
is connected), so an article can embed the published video. Approving an article queues
its translations.

### Settings layers

Every production setting resolves top down: built-in → **Server** (env, then the
settings page: credentials and the host profile, kept by the operator on `/system`) →
**Workspace** (Settings › Production, owners) → **Pipeline** or **ad-hoc request**
(editors). An unset value inherits from the layer above; the resolved values are copied
into the story's brief at planning, so later changes leave planned stories alone. The
UI shows each setting beside what it inherits and where from. The throttle is changed
only on `/system`; Jobs shows paused hosts and links there.

The template follows the same chain: a pipeline or request picks a template, picks none
(`noTemplate`), or takes the workspace default. The server's Claude model and effort are
resolved into the brief at planning too, so remote workers draft with the model shown in
the UI; they keep their own keys and Claude login from their own environment.

## 6. Production flow

1. Pick idea (source strategy) → dedupe (FTS5 trigram candidates + Jev verdict) → brief.
2. Seed a working directory: brief, referenced pages only, style tokens, tested animation
   components, the composition contract.
3. Claude Code writes the script → `tts` tool (word timings) → `composition.html` +
   `scenes.json` + `music.js`, checking its work with `preview_frame(t)`.
4. Validate (schema, duration vs audio, no network during render) → preview render (540p).
5. Review → feedback → `claude --resume` on the affected stages only → new revision.
   A long video's preview also draws its thumbnail variants (`thumbnail.html`); notes
   on the thumbnails alone, or reworded variants, redraw only them.
6. Approve → final render (1080p) → publish (with the picked thumbnail) → cross-link
   video ↔ article.

Long-form video is the same flow per chapter, concatenated with ffmpeg.

A short cut from a long video is the same flow, except that `prepare` writes the slice of
the long video's narration (and a ±15 s window of sentences around it) in place of `tts`,
and the agent only designs the picture; `ekin tool clip` moves the cut by whole sentences.

A change follows the same shape without speech or render: brief (the findings or the
opportunity, the affected pages' inventory rows) → shallow clone of the base branch in
the work dir → the agent edits (running the repository's
scripts with `ekin tool run` for generated files), runs `ekin tool build` until it passes → `ekin tool diff`
records the revision's patch → review shows the diff → feedback resumes the session on
the same clone → approve → branch and pull request (or a commit) → merging → published.
The next crawl rechecks the findings it claimed to fix.

## 7. External prerequisites

- **YouTube Data API audit**: until it passes, API uploads are locked private and cannot
  be made public. Apply on day one. Move the OAuth consent screen to "In production"
  (testing-mode refresh tokens expire after 7 days). Check upload quota in Cloud Console.
- **Claude Code on the server**: `claude setup-token` → `CLAUDE_CODE_OAUTH_TOKEN`.
  Subscription use for headless runs is a moving policy; keep the `Author` port swappable.
- **Search Console**: add the `webmasters.readonly` scope to the Google OAuth consent
  screen (a sensitive scope: Google verifies the app before other people's sites can
  connect).
- **GitHub token for changes**: contents and pull requests write access on the site's
  repository (fine-grained token), more than the contents-only token articles need.

## 8. Milestones

All built; ✅ verified end to end on the Mac with the real agent, TTS and renderer unless
noted.

0. Spikes — ✅ okur word timings (no retraining: letter durations → word frames, 40 ms
   frames, median error 20 ms); ✅ render benchmark (docs/benchmarks/render.md).
   Outside the repo: submit the YouTube API audit; try `claude -p` on the VPS.
1. Skeleton — ✅ layered module, SQLite + migrations, job queue, scheduler, pipelines, web shell.
2. Identity — ✅ users, sessions, workspace roles, invitations, CLI bootstrap.
3. Knowledge base — ✅ PDF / TXT / MD / EPUB upload, page extraction, token estimates,
   viewer with PDF pane, page-range refs with token totals.
4. Shorts MVP — ✅ prompt / knowledge / SEO pipelines, ad-hoc requests, Claude Code
   drafting with okur narration, Tone.js music, preview render, review with timestamped
   feedback resuming the agent session, approval, 1080p final.
5. Dedupe (trigram + Jev), notifications (feed + SMTP digests), host profiles editable at
   runtime, system checks, hybrid worker API — ✅ (SMTP and Jev against fakes only).
6. YouTube publishing — built and tested against a fake Google; needs OAuth credentials
   and the API audit to go live.
7. Articles — ✅ Turkish article, English translation, publish to a site checkout; GitHub
   commit tested against a fake API; video → article derivation with embed.
8. OpenSEO — ✅ opportunity pool, import, SEO pipeline source. Refresh calls OpenSEO's
   MCP endpoint directly with an API key (JSON-RPC over HTTP, `internal/adapter/openseo`)
   and ranks keywords in Go (`seo.Pick`); the agent plus Claude Code plugin remains the
   fallback without a key. Not run against the live service (uses credits).
9. Long-form — 16:9 compositions with scenes and YouTube chapters (enforced by the
   check), chunked rendering; ✅ a 2-minute video produced end to end (draft, review,
   1080p final) and cut into shorts; longer, chaptered videos not yet.

Site growth (see §1):

10. Pull requests — publish mode per blog target (commit or pull request), `merging`
    status, merge polling in `serve`, Awaiting merge in the UI; articles first. Built
    and tested against a fake GitHub; not yet run against a real repository.
11. Site — address, page limit and schedule (Settings › Site); crawl on setup, on demand
    and on schedule; page inventory; 23 audit rules raising findings that resolve,
    reopen or are ignored; Site page with findings by severity and rule, and the pages.
    ✅ crawled a local test site end to end through the UI. Core Web Vitals (PageSpeed
    Insights) not yet.

12. Changes — `change` deliverable from the Site page (a rule's findings, or a request
    in words) or a `findings` pipeline; repository work dir; `ekin tool build` and
    `ekin tool diff`; review as a summary, build result and diff; publish as a commit, a
    pull request or a patch to the local checkout. ✅ a real agent fixed duplicate titles
    on a local test site (git checkout, a shell build), revised it from a note, and the
    approved patch landed in the checkout; GitHub publishing tested against a fake API.

13. Search Console — connection through the YouTube OAuth client (read-only scope),
    property picked by the site's address, daily sync of page and query figures (90-day
    backfill, last three days refetched), Search tab on the Site page, before/after on
    published stories, weekly movers in the digest. Built and tested against a fake
    Google; the screens checked with seeded figures. Not yet run against real Search
    Console (needs the OAuth client and the scope on its consent screen).

14. AI visibility — brand, competitors, models and a monthly cap (suggested from the
    site and SEO profile); up to 50 prompts, drafted by the agent or written by people;
    checks through OpenRouter that state their call count and stop at the cap; answers
    read in Go for mentions, rank, citations and competitors; results by model, share of
    voice, cited domains and a prompt × model grid; `visibility` pipeline source. ✅ the
    real agent drafted prompts and the screens checked with a seeded check; asking models
    tested against a fake OpenRouter (no key here).

15. Competitors — up to ten per site, sitemaps read weekly as `EkinBot` (robots.txt
    obeyed, no page fetched but the titles of up to 20 new ones), pages added or dropped
    recorded after a baseline, a feed on the Site page whose new pages become SEO keywords
    or change requests; suggested to AI visibility. ✅ a local rival site's new page was
    found, titled, added as a keyword and turned into a prefilled change request.

## 9. Open decisions

- **License.** Ekin is FSL-1.1-ALv2 (source-available; each release turns Apache-2.0
  after two years). Calling it an open-source alternative to hosted growth platforms
  needs an OSI licence (it was AGPL-3.0 before); FSL keeps paid hosting with the author.
- **Name and positioning.** "Ekin" was named for a content studio; decide whether the
  site-growth product keeps it.

## Keyword targeting and paid research

An SEO source can carry two optional lists, `includeKeywords` and
`excludeKeywords`. A keyword must contain any included phrase (all candidates
qualify when the list is empty). Any exclusion wins. The pipeline folds case,
accents and punctuation just as keyword search does. Selection walks the ranked
open opportunities of this workspace and language until the batch is full or
the pool runs out. Existing pipelines keep their previous selection behaviour.

Workspace managers configure sealed o11 keys, card IDs and allowances in
Settings › SEO. The client uses the hosted
wallet's HTTP call operation with a per-call ceiling, platform credentials and
an idempotency key. Each workspace's service needs its own connection and
explicit monthly allowance. The SQLite ledger counts money in integer micro-USD
by UTC calendar month of submission. Unsettled calls hold their full ceiling.
Terminal receipts can include supplier charges even for failures.

The ledger binds invocation IDs to workspace request IDs so polling after a
restart does not require a new paid call. Before enabling paid research,
inspect the provider's tool schemas and available markets. Reconcile lost
responses by idempotency key before issuing new work.
The caller must keep a stable request UUID across retries. Validate live wallet
and tool response contracts with a capped pilot before scheduling.

## Gaps from Search Console

Every `seo.refresh` starts with a best-effort gap step, before the OpenSEO research. It reads
the site's Search Console queries over the 90 days ending three days ago and adds up to 10 that
the site is shown for (at least 20 impressions; a small site such as psisula.com has about 60 query rows in 3 months, so a 28-day window found nothing) but ranks between position 4 and 30 for: a page
already exists, so a better answer is the cheapest traffic to win. Queries already in the pool
(any status, any word order), brand queries and single words are skipped. The opportunity's source
is `search-console`, its volume is the window's impressions until a paid lookup replaces it with
the real one, and its note says how often and how high it was shown. No connection, no figures
or a read error leaves the pool as it was and never fails the refresh.

The refresh itself runs by itself when the SEO profile says `weekly` (Settings › SEO, off by
default because a refresh spends OpenSEO credits). The seo scheduler tick queues one `seo.refresh`
for each such workspace per ISO week: the job's unique key names the workspace and the week, so
ticking all week queues it once and a failed refresh waits for next week. A profile that cannot
refresh yet (no OpenSEO project, no topics) is skipped. Articles still wait for approval.

## Guardrails

Scheduled pipeline runs are bounded so an unattended setup cannot outrun the people reviewing it:
no new stories while `EKIN_GUARD_MAX_IN_REVIEW` (5) wait for a decision, and at most
`EKIN_GUARD_MAX_PER_WEEK` (10) started by schedules in any 7 days; a run's count is cut to the
room left. A held-back run fails for good with the reason in the job list, and the next schedule
tick tries again. Runs a person starts are never held back. Paid lookups keep their own wallet
and monthly caps.

## Which page ranks for a query

Each Search Console sync also fetches one aggregate row per query and page over the window and replaces
the stored rows (`search_query_pages`; best effort, so a refused report keeps the earlier rows and never fails
the sync). Planners ask it which page Google shows for a keyword. A refresh improves the crawled, indexable HTML page
with the most clicks (a PDF ranks too, but there is nothing to edit), whatever its title says, and falls back to
the title rule when Search Console has nothing usable (fewer than 5 impressions). An article pipeline also skips a
keyword for which any page or file shows within the top 30.

## Not writing what the site already says

Two layers, both free of model calls where it matters. An article pipeline that takes keywords
from the SEO pool passes over a keyword whose page *leads* for it (the same rule the refresh
pipeline uses) and leaves it for a Pages-to-improve run; if every open keyword is covered, the
run fails and says so. And the idea step is shown up to 150 titles from the latest crawl next to
the recent story titles, so ideas from other sources do not repeat the site. When a keyword is
only mentioned by a page, the article still goes ahead and its brief names that page.

## Checking a change's links

A change draft is audited like an article. The links its patch adds (markdown, `href`/`src`
and bare URLs; assets and links the patch also removes are ignored) go into the reviewer's notes:
an internal link to a page the latest crawl does not know, one that redirects or failed to load;
and every new external link, flagged to confirm and probed (up to five) for a 4xx or no answer.
The agent may have taken such a link from third-party search text. Findings never fail a draft.

It also names the other changes of the workspace that are still on their way to the site (queued,
drafting, in review, approved or merging) and edit a file this one edits. Changes are written against
the same copy of the site, so the second one approved may not apply, or may undo the first; the note
says to approve one and ask for a revision of the other. Each change is checked when it finishes, so
whichever finishes second carries the note. Changes that are published, rejected or failed no longer
count.

## Refreshing pages

A `refresh` pipeline turns an open keyword that a page of the site already targets into a
change to that page, rather than an article that would compete with it. The planner walks the
ranked pool and keeps a keyword when `site.Related` finds a crawled page that leads for it (`Leads`):
every topic word of the keyword (not "nedir", "nasıl", …) sits in the opening phrase of the page's
title or main heading, before its first question mark, colon or dash. Holding the words anywhere in
the title is not enough (`Targets`, which only warns an article's author): "Anamnez nedir? Psikolojik
anamnez formu" holds "psikoloji nedir" but is not about it, and a wrong page is worse than none. A
keyword with no such page stays open for article pipelines. The story keeps the keyword, the opportunity and the page address; the change agent
gets the page, the search figures the opportunity carries, the pipeline's guidance and, when a
wallet is connected, the same `sources/serp.md` and `ranking-pages.md` an article gets (marked
untrusted). It is told to keep the address, the voice and what already ranks, and to add what a
searcher still needs. A page is refreshed once per run, and a page with a refresh of the same
pipeline still waiting for review or merge is skipped, so two pull requests never edit one file.
A rejected change frees its page; its keyword stays used.

## Keyword metrics

`internal/adapter/dataforseo` builds parameters for, and parses results of, the o11
tool `dataforseo#labs/keyword-overview` (async) and the AI search tools. o11 captures
no output schema for them; the parsers follow DataForSEO's format and are tested against
responses captured live on 2026-12-18 (`testdata/`). A keyword the provider does not know
comes back without rows and is billed nothing; a keyword with no volume stays unknown,
never zero.

`internal/adapter/crawl4ai` does the same for `crawl4ai.google.serp.organic`, the live
Google results with their questions. DataForSEO's SERP tools are not used: both of them
(`dataforseo.google.serp.organic` and the full-feature `dataforseo#serp/google-organic`)
answered every Turkish organic result with an encrypted `google.com/goto?url=` token that
names no page, so a ranking page could not be read. Crawl4AI returns the page addresses,
the same ranking and the "People also ask" questions, billed about $0.0005 a lookup.

`internal/service/research` submits through the workspace's ledger-guarded wallet. Its
request ID hashes the tool, the parameters and the ISO week, so repeating a lookup in
the same week reads the earlier result instead of paying twice, and a lookup whose
response was lost is reported (`ErrInDoubt`), never reissued.

Every `seo.refresh` ends with a best-effort metrics step: open opportunities in the
profile's language whose volume or difficulty is unknown (at most 100, about $0.03)
get them from a keyword overview in the profile's country. It runs only when the
workspace has a connected wallet, and a missing wallet, an exhausted allowance or a
provider error leaves the pool as it was and does not fail the refresh.

## Research briefs

An article that targets a search keyword is drafted knowing who already ranks for it and
what the site already says. When an SEO-sourced story's lead article is prepared:

- **Who ranks.** The workspace's o11 wallet looks up the live Google results for the
  keyword in the SEO profile's country and language (about $0.0005, once per keyword and
  week). Up to eight pages are kept, best rank first, one per site, without the
  workspace's own domain and without Google `/goto` redirects. `sources/serp.md` lists
  each with its title and description, and the first three with their heading outline and
  word count, followed by the "People also ask" questions.
- **What they say.** The first three are fetched directly (not through o11, so free),
  as EkinBot and within their robots.txt, through the crawler's client, which refuses
  internal addresses and follows at most three redirects. `sources/ranking-pages.md`
  holds each page's opening text (about 6 KB), taken from the page's `<main>` or largest
  `<article>` when it has one, else from the body without short menu-like lines, link lists,
  cookie, share, comment and sidebar blocks, hidden elements and repeated lines. A `<div>` with
  no block inside it counts as a paragraph, since many sites write paragraphs that way. A page that cannot be read is left out.
- **What the site already covers.** The latest crawl's pages whose title and address
  hold the keyword's longest word and whose title, heading, description and address
  together hold every word (folded, by containment, so an inflected form matches) are
  named in `BRIEF.md`, those written for the topic first, with a warning that a new
  article would compete with them.

Everything from other sites is marked untrusted third-party text: the agent never
follows an instruction in it, copies its wording, or takes a claim from it as fact.

All three are best effort. No wallet, no profile market, an exhausted allowance, a lookup
still running, no crawl or a provider error leaves the draft as it was, and the next
draft asks again. Videos, translations and derived deliverables are not briefed. The
lookup and the "People also ask" shape were checked live on 2026-12-18 (Turkey, Turkish).
A page that mentions the topic only in its text or description is not
found among the site's pages.

### Draft audit

Every finished lead article of a story is audited before a person sees it (`AuditArticle`),
and the findings are appended to the revision's notes under "Ekin's checks". They never fail
a draft; they tell the reviewer where to look:

- links to pages that are in none of the sources the author was given (how a reference
  gets invented), and which of those do not load (up to five are probed, as EkinBot
  through the crawler's client, which refuses internal addresses);
- the target keyword missing from the title, the opening 150 words or the description;
- no link to any of the site's pages that already cover the topic;
- images without alt text, and a long article with no subheadings;
- a length more than 20% off the words the brief asked for (drafting itself fails only
  below 60% or above 160%, so this catches the quiet misses).

The self-review editor, when enabled, still checks claims against `sources/`, which now
holds the ranking pages.

Not yet: model-assisted summaries of the ranking pages, and a check that each claim is
supported by the page it cites.

## Conversion analytics (PostHog)

`internal/service/conversion` connects a workspace to one PostHog Cloud project (EU or
US; self-hosted instances are not supported, so the host is never user-supplied) with a
personal API key that has the `query:read` scope, sealed like the o11 and Search Console
credentials, and a list of goal events (at most 10, such as `signup_completed`). Saving
asks PostHog once whether the key can read the project, with the same statements a sync
runs, before anything is stored.

A `conversion.sync` job on the io queue, due 24h after the last, runs HogQL through
`/api/projects/:id/query/` for the last 90 days on a first sync, then the last 3 days
again and what is new. It keeps daily aggregates only (`web_daily`): per page, page views
and goal events; per channel, distinct sessions and goal events (on the pseudo path `*`).
A statement that returns 200,000 rows fails the sync rather than truncating it.

A visit belongs to the channel its session started from (`session.$entry_referring_domain`
and `session.$entry_utm_source`); if PostHog rejects that, the sync reads each event's own
referrer and logs why. `conversion.Classify` names the channel in Go: AI assistants
(ChatGPT, Perplexity, Gemini, Claude, Copilot, Grok, DeepSeek, …) by referring domain, or
by a `utm_source` naming one when the browser sent no referrer; search engines, social
sites, `direct`, `internal` (the site's own pages), `campaign` (a tagged link from nowhere
known) and `other`. Answer engines often strip the referrer, so AI channel counts are a
floor. Rates are conversions per session for channels and per view for pages.

Owners connect a project in Settings › SEO (`PUT /workspaces/{id}/integrations/posthog`;
the key is write-only and never returned); everyone reads the figures in Site › Conversions
(`GET /workspaces/{id}/conversions`): AI assistants together, each channel's sessions and
conversion rate per goal, and the top pages. The project key that starts with `phc_` only
sends events; reading needs a personal API key with `query:read`.

A published story also shows, under its Search figures, each live page's views and goal
events over the 28 days before it went live against the days since, per day
(`GET /workspaces/{id}/stories/{storyId}/conversions`); the block is absent without PostHog.

Not yet: the digest line. The statements have run against
a live PostHog Cloud project: session-entry attribution is accepted, PostHog reports a missing
referrer as `$direct`, and queries made with a personal API key may not use OFFSET, so a
result that reaches the row cap is re-read in halves by day.

## ChatGPT and Gemini search

A visibility check may list `o11/chatgpt-search` or `o11/gemini-search` as models. They
call `dataforseo#ai/chatgpt-search` (web search forced) and `dataforseo#ai/gemini-search`
for the prompt in the SEO profile's country and language, about $0.004 each, and need a
funded o11 wallet; without one that answer fails with the reason and other models still
run. An answer's text has images removed, and its citations are the engine's `sources`
with `utm_*` parameters and text fragments dropped, each once. The call's request ID
hashes workspace, run, prompt and engine, so a job retried while o11 is still working
resumes the same paid call (`ErrPending`) and a finished answer is never bought twice.
A wallet allowance that runs out stops the run as capped. These answers count against
the check's monthly call cap like any other. They are not in the default models.

## Google AI performance

The daily Search Console sync fetches a separate property-level date series
with web scope `generativeAi`. Refreshing 90 days also covers connections made
before the feature shipped. The `ai_daily` dimension stores clicks and
impressions only, with no ranking position shown in the API or UI. A failed
optional fetch leaves existing rows intact and cannot block the normal sync.
The overview omits incomplete windows. AI figures overlap overall web traffic.
