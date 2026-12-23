# Ekin

Ekin is a self-hosted studio that turns ideas, your own documents and SEO keywords
into YouTube videos and blog articles, and grows your website: it audits the site, fixes
what it finds in your repository, and tracks search, AI-assistant visibility and
competitors. It works unattended, then holds every piece for a person to review before
anything is published.

Videos and articles can be written in English or Turkish.

![Reviewing a video: the preview player, its timed script with reviewer notes, and approve, request changes or reject](docs/screenshots/review-video.webp)

## What it does

Pipelines (cron or on demand) and ad-hoc requests turn a brief, knowledge-base pages or
SEO keywords into stories. For each story Claude Code (headless) writes the script and an
animated HTML composition, narrates it with Kokoro (English), okur-tts or EMA Lightning
(Turkish) or ElevenLabs (either), scores it with Tone.js, and Ekin renders it in headless
Chrome. Every deliverable waits in **Review**: request changes (pinned to a moment in the
video) and the agent revises in the same session; approve and it renders at 1080p and
publishes to YouTube, or commits the article (and its translation) to your site.

A published article can be **revised**: send notes from its page and the agent resumes on
the same session while the live page stays up. Approving the revision updates the same
file (a commit, or a new pull request), keeping the article's address and publication
date. An article whose pull request is still open can be revised too: the revision goes
into that pull request. Approving a revised article also sends its published translations
back to the agent to follow the new text. Discarding a revision leaves the article as it
was. A revision keeps the slug, so the URL cannot change.

For the website itself:

- **Site audit**: Ekin crawls your site politely and raises findings (broken pages and
  links, redirects, sitemap problems, titles, descriptions, headings, canonicals, thin
  or orphan pages, `llms.txt`, AI crawlers blocked), resolving them as later crawls stop
  seeing them.
- **Changes**: the agent fixes findings, or does what you describe, in a copy of your
  repository, passes your build, and the change comes back for review as a diff.
  Approving it commits it, opens a pull request (tracked until merged) or patches your
  local checkout.
- **Search Console**: daily clicks, impressions and positions per page and query, a
  before/after for every published article or change, and the week's movers in the
  digest.
- **AI visibility**: checks whether ChatGPT-, Perplexity- or Gemini-style assistants name
  your brand for the questions buyers ask, what they cite and who they name instead,
  within a monthly call cap; pipelines can answer the questions where you are missing.
- **Competitors**: their sitemaps are compared every week; each new page can become an
  SEO keyword or a change of yours.

## Screenshots

| | |
|---|---|
| ![Review inbox with stories in every state](docs/screenshots/stories.webp) | ![Thumbnail variants beside the video, at full and feed size](docs/screenshots/review-thumbnails.webp) |
| **Review**: every story the agent produced, by status | **Thumbnails**: pick, reword or redraw the variants |
| ![An article in review with its history and story details](docs/screenshots/review-article.webp) | ![Pipelines with their schedules and the coming week](docs/screenshots/pipelines.webp) |
| **Articles** are reviewed the same way as videos | **Pipelines** run on a schedule or on demand |
| ![Jobs grouped by the request that started them](docs/screenshots/jobs.webp) | ![SEO keyword opportunities ranked by score](docs/screenshots/seo.webp) |
| **Jobs**: where the time went, step by step | **SEO**: keyword opportunities feed SEO pipelines |

Screenshots show a demo workspace with mock data.

## Install

Every [release](https://github.com/ahmethakanbesel/ekin/releases) ships Docker images and
prebuilt binaries. Docker is the easiest way in: the image already holds every tool Ekin
drives. Either way the authoring agent needs Claude Code access: a token from
`claude setup-token`, or the Claude Code CLI signed in on the machine.

### Docker

Two images are published for `linux/amd64` and `linux/arm64`, tagged with the release
version (`0.1.0`), its minor line (`0.1`) and `latest`:

| Image | Holds | Runs |
|---|---|---|
| `ghcr.io/ahmethakanbesel/ekin` | Ekin and everything it drives: Chromium, ffmpeg, poppler, uv for the speech models, the Claude Code CLI | `all` (the whole app) or `worker` |
| `ghcr.io/ahmethakanbesel/ekin-server` | The static binary alone | `serve`, beside separate workers |

Run the whole app in one container:

```sh
docker run -d --name ekin -p 8080:8080 -v ekin-data:/data \
  -e EKIN_HTTP_ADDR=0.0.0.0:8080 \
  -e EKIN_PUBLIC_URL=http://localhost:8080 \
  -e CLAUDE_CODE_OAUTH_TOKEN=<from `claude setup-token`> \
  ghcr.io/ahmethakanbesel/ekin:latest all

docker exec -it ekin ekin user create --email you@example.com --name You
```

Open http://localhost:8080 and sign in with that account. **System** in the user menu
shows which tools and integrations are ready. Pass any other setting from
`deploy/.env.example` with `-e` or `--env-file`. Everything Ekin keeps (the database,
uploads, renders and the speech model weights, downloaded on first use) lives in the
`ekin-data` volume.

The same with Docker Compose, in a `compose.yaml` of your own:

```yaml
services:
  ekin:
    image: ghcr.io/ahmethakanbesel/ekin:0.1.0
    command: ["all"]
    restart: unless-stopped
    ports: ["8080:8080"]
    volumes: ["ekin-data:/data"]
    environment:
      EKIN_HTTP_ADDR: 0.0.0.0:8080
      EKIN_PUBLIC_URL: http://localhost:8080
      CLAUDE_CODE_OAUTH_TOKEN: ${CLAUDE_CODE_OAUTH_TOKEN}

volumes:
  ekin-data:
```

```sh
CLAUDE_CODE_OAUTH_TOKEN=... docker compose up -d
docker compose exec ekin ekin user create --email you@example.com --name You
```

### Release binary

Each release has archives for Linux, macOS and Windows (`amd64` and `arm64`; `.zip` on
Windows) with the web UI built in, plus `checksums.txt`. The archive holds `ekin` and the speech scripts in
`tools/speech`, which the worker runs; keep them side by side and start Ekin from that
folder (or point `EKIN_SPEECH_DIR` at them).

```sh
VERSION=0.1.0 OS=linux ARCH=amd64          # or OS=darwin, ARCH=arm64
BASE=https://github.com/ahmethakanbesel/ekin/releases/download/v$VERSION
curl -LO $BASE/ekin_${VERSION}_${OS}_${ARCH}.tar.gz -LO $BASE/checksums.txt
sha256sum --check --ignore-missing checksums.txt   # macOS: shasum -a 256 --check --ignore-missing checksums.txt
tar xzf ekin_${VERSION}_${OS}_${ARCH}.tar.gz

./ekin user create --email you@example.com --name You   # prompts for a password
./ekin all                                              # http://localhost:8080
```

The binary itself has no dependencies, but its worker drives other programs, which must
be on the `PATH`: Google Chrome or Chromium, ffmpeg, poppler (`pdftotext`), uv (for the
speech models) and the Claude Code CLI, signed in. Data goes to `./data` unless
`EKIN_DATA_DIR` says otherwise.

### On a server

`deploy/compose.yaml` runs the API (`ekin-server`) and the worker (`ekin`) as separate
services, with Litestream replicating the database to S3-compatible storage and restoring
it onto an empty volume. It is tuned for a small shared VPS (the worker is pinned to one
core and capped at half of it); adjust the limits to your host.

```sh
git clone https://github.com/ahmethakanbesel/ekin.git && cd ekin
cp deploy/.env.example deploy/.env   # set EKIN_PUBLIC_URL, EKIN_VERSION, the LITESTREAM_* bucket and your keys
docker compose -f deploy/compose.yaml pull
docker compose -f deploy/compose.yaml up -d
docker compose -f deploy/compose.yaml exec serve /ekin user create --email you@example.com --name You
```

Put it behind a reverse proxy with HTTPS and set `EKIN_PUBLIC_URL` to that address.

### Upgrading

The database schema migrates itself when Ekin starts, and data stays in its volume or
data folder, so an upgrade is a new image or binary and a restart. Read the release notes
first; pin a version (`ekin:0.1.0`, or `EKIN_VERSION` for `deploy/compose.yaml`) rather
than `latest` to upgrade on your own schedule.

| Installed with | Upgrade |
|---|---|
| `docker run` | `docker pull ghcr.io/ahmethakanbesel/ekin:latest`, then `docker rm -f ekin` and the same `docker run` again |
| Docker Compose | Change the tag, then `docker compose pull && docker compose up -d` |
| Release binary | Stop Ekin, replace `ekin` and `tools/speech` with the new archive's, start it again |

## Build from source

Needs Go 1.26, Bun, ffmpeg, poppler (`pdftotext`), uv, Google Chrome and the Claude Code
CLI signed in (`claude`).

```sh
make build                                                  # web UI + bin/ekin
bin/ekin user create --email you@example.com --name You    # first account (admin); prompts for a password
make run          # API, web UI, scheduler and worker in one process on :8080
make test         # go test -race ./...
make lint         # golangci-lint, including the layer-boundary rules
make generate     # regenerate the Go server and TS client from api/openapi.yaml
```

`docker build --target worker -t ekin .` builds the full image from a checkout.

Configuration is `EKIN_*` environment variables; see `internal/config/config.go` for
every setting and its default.

`web2/` is a second dashboard (Svelte) on the same API. Build it with
`cd web2 && bun install && bun run build`, then start Ekin with `EKIN_WEB_DIR=web2/dist` to
serve it in place of the embedded one.

## Processes

| Command | Runs |
|---|---|
| `ekin serve` | API under `/api/v1`, embedded web UI, cron scheduler |
| `ekin worker` | Job runner, throttled by `EKIN_QUEUE_CONCURRENCY`, `EKIN_HEAVY_EXCLUSIVE`, `EKIN_HEAVY_QUEUES`, `EKIN_HEAVY_COOLDOWN`, `EKIN_CPU_LIMIT`, `EKIN_NICE` |
| `ekin all` | Both, for a single machine |
| `ekin migrate up\|down\|status` | Schema migrations (also applied at start unless `EKIN_MIGRATE_ON_START=false`) |
| `ekin user create\|reset-password` | Accounts; the password comes from `EKIN_PASSWORD`, a prompt or stdin |
| `ekin tool tts\|frame\|check\|stock\|music\|thumbnail` | The authoring agent's tools (run by the agent in its work dir) |

## Templates

A template is a house style: palette, fonts, motion, structure, narration voice and music
mood, written as a Markdown guide the agent follows (`STYLE.md` in its work dir). Pick
one per pipeline or ad-hoc request. Ten built-ins ship with Ekin, several inspired by the
general look of well-known explainer channels (flat cosmic explainers, newsroom
explainers, animated lessons, precise diagrams, minimal icons, reflective essays, friendly
psychology, map journalism) plus "Clinical calm" and an article guide. **Draft from a
channel** has the agent research any channel on the web and write a new template. Every
template tells the agent to describe a style, never copy it: no channel names, logos,
mascots, characters, catchphrases or music.

## Editing in place

A deliverable in review can be edited directly instead of asking the agent: an article's
text and frontmatter, or a video's narration, title, description and tags. Each save is a
new revision. Text and metadata edits stay in review (a video keeps its preview). An edited
narration goes back to the agent, which keeps the text word for word, narrates it again
and re-times the visuals to it. That takes a minute or two.

## Captions

Every narrated video revision offers `captions.srt` and `captions.vtt` under **Files** in
the review panel and on the story page. They are made on request from the narration's word
timings (written words, not the pronunciation dictionary's respellings): sentences end a
cue, and a cue holds at most two lines of 42 characters and six seconds. Upload either to
YouTube Studio or a player as a caption track.

## Thumbnails

A long video gets designed thumbnails instead of a grabbed frame: the agent draws three
variants (Production → Thumbnail variants: 0–4) with different concepts, each with at most
five words. In review, the **Thumbnails** section shows them at full size and at a phone
feed's size beside the title. Pick the one the video goes out with (the agent's
recommended one otherwise), change a variant's words in place, or send notes about the
thumbnails alone. Neither renders the video again; the variants are redrawn in seconds.
Publishing uploads the picked variant; a channel YouTube has not verified for custom
thumbnails keeps YouTube's frame, and the "published" notification says so. Every variant
stays downloadable, one by one or as `thumbnails.zip`. Shorts keep a frame of the video.
See `docs/thumbnails.md`.

## Site

**Settings › Site** takes the website's address, a page limit per crawl and how often to
crawl it (weekly by default). Ekin crawls it as `EkinBot`, the way a polite search crawler
does: robots.txt first (and obeyed), llms.txt and the sitemaps, then the pages one at a
time with a pause in between (`EKIN_CRAWL_DELAY`, 500ms), following internal links up to
the limit. The audit then raises findings: errors and broken links, redirect chains,
sitemap problems, missing or duplicate titles and descriptions, headings, canonicals,
thin pages, orphans, and whether robots.txt keeps AI crawlers (GPTBot, ClaudeBot,
PerplexityBot, …) out. The **Site** page lists them by severity and rule, each with why it
matters and the pages it was raised on, and the crawled pages with their status. A finding
the next crawl no longer raises is resolved; one that comes back reopens; editors can
ignore one that does not matter here.

Ekin refuses to crawl an address that resolves to a loopback or private network address;
set `EKIN_CRAWL_ALLOW_PRIVATE=true` for a site on Ekin's own network.

### Competitors

The **Competitors** tab of the Site page follows up to ten rival sites. Once a week Ekin
reads each one's sitemaps (only the sitemaps, obeying its robots.txt as `EkinBot`) and
records the pages it added or dropped since the last check; the first check only records
what is there. It reads the titles of up to 20 new pages a check, so the feed says what
each is about. A new page is a signal: **Add keyword** puts its topic in the SEO keyword
pool, and **Answer it** starts a change asking for a page of ours that meets the same
need. Competitors followed here are also suggested to AI visibility.

### Changes

A **change** is an edit to the site's repository, reviewed as a diff before it reaches
the site. Start one from the **Site** page: **Fix** on a rule takes its open findings (up
to 25), and **Request a change** takes a description in words ("add a comparison page
against Acme"). A pipeline with the **Site findings** source does the same on a schedule:
each change takes up to 10 findings of the most severe rule left. A finding a change
holds is marked *Being fixed*, so two changes never take it on; rejecting the change
gives it back, and a crawl that no longer raises it resolves it.

The agent works on a copy of the repository (the GitHub repository at the tip of its
branch, or the local checkout, as set in **Settings › Publishing › Blog**). It may edit
files there and run three commands, nothing else: `ekin tool build`, `ekin tool diff`, and
`ekin tool run <script>`, which runs one of the repository's scripts with node and keeps what it
writes (a PDF the site generates, say), with `CHROME_PATH` set to Ekin's Chrome. The build is
the **Build command** in Settings › Site (for example `bun install --frozen-lockfile && bun run build`); it runs
at the repository's root with none of Ekin's or the agent's secrets in its environment,
and whatever it writes is cleaned up, so build output never becomes part of the change. A
change must pass the build before it comes to review, and may not touch `.github/`.

Review shows the agent's summary, the build result and the diff file by file; notes
resume the agent on the same copy. Approving publishes it through the blog target's
mode: a commit to the branch (refused when someone changed the same files since), a
pull request that starts from the commit the change was made on and is tracked until it
is merged, or, for a local checkout, the patch applied for you to commit. The GitHub
token needs contents write access, and pull requests write access in pull-request mode.

Changes run only on workers that share the server's database (`ekin worker` beside
`ekin serve`, or `ekin all`), never on a remote hybrid worker, and the build needs the
site's toolchain on that host: the `ekin` image has git and bun (no Node.js or npm: `node` is bun, so tools whose scripts start with `#!/usr/bin/env node` still run, and a build command written for npm becomes `bun install` and `bun run`).

## Workspace research wallet

Workspace managers can connect an o11 key under **Settings › SEO**. If the key
covers several cards, enter the card UUID. Use a dedicated card per workspace.
Saving a new key or changing cards checks the balance endpoint. A budget-only
edit keeps the saved key when the password field is blank.

The monthly limit starts at zero. It is a USD ceiling for Ekin's o11 requests
in that workspace, independent of wallet funds or other applications using
the card. Billed amounts and pending reservations count toward the limit for
the UTC month in which a request was submitted. Disconnecting removes the key
and resets the limit, preserving the ledger. OpenSEO refreshes still use their
existing provider. Connecting a wallet does not initiate paid research.

## Search Console

**Settings › Publishing › Google Search Console** connects the workspace to one Search
Console property with read-only access (the `webmasters.readonly` scope), through the
same Google Cloud OAuth client as YouTube: add the scope to its consent screen and
register the redirect URI that **Server checks** shows. When one property covers the
site's address (or the account has only one), it is chosen for you.

Once a day Ekin reads clicks, impressions and average position per page and per query:
the last 90 days on the first sync, then the newest days plus the last three again,
which Google keeps revising. It keeps those daily totals only, never anything about
individual visitors, and disconnecting deletes them. The **Search** tab of the Site page
shows the site's totals against the period before and the top pages and queries; a
published article's or change's story shows its pages' 28 days before going live
against the days since, per day; and the email digest says which pages' clicks moved most
this week against the week before.

The **Google AI features** panel shows clicks, impressions and click-through
rate for AI Overviews and AI Mode. These clicks already contribute to the
overall web report. Google groups these figures by property, while Ekin sums
the overall page rows, so the counts can differ. Google does not supply a
position for this breakdown. Every sync also requests up to 90 days of daily
AI totals. If this separate request fails, ordinary search metrics still sync.
The panel requires coverage of the whole selected window.

## AI visibility

**AI visibility** shows whether AI assistants name your brand when buyers ask them for
advice. Set the brand (its names and website), up to ten competitors, the models to ask
and a monthly cap of calls; Ekin suggests them from the site and the SEO profile. Then
keep up to 50 prompts: questions buyers would type, written by you or drafted by the
agent from the brand, competitors and the SEO profile's topics.

A check asks every active prompt of every model through OpenRouter (the key on System ›
Credentials), with no system prompt, the way a person would. A model id ending in
`:online` searches the web first, so its answer cites sources. Before a check starts it
says how many calls it will make against the month's cap, and it does not start if it
would pass it; a check that reaches the cap stops there. Checks run weekly, daily or only
when started.

Each answer is read in Go, not by a model: whether the brand is named (as a whole word,
any case, or by its domain), its rank among the brands named, whether a citation is on
its site, and which competitors are named or cited. **Results** shows how often each model
names the brand, the share of voice against competitors, the domains answers cite and a
grid of every prompt by model, each answer a click away. Answer texts are kept 90 days;
what was read from them stays.

A pipeline with the **AI visibility gaps** source turns the prompts no model named the
brand for into stories that answer them, telling the agent who was named and what was
cited instead; a prompt a story covers is skipped for 30 days.

## Team notes

Every revision can carry one team note (**History** → *Add a team note*): what was
decided, what to remember. Editors write and change it at any status; viewers read it.
The agent never sees it. It is not feedback; use **Request changes** for that.

## Voice

**Settings → Voice** sets how narration sounds, per language: the engine, then its voice,
speed, sentence and paragraph pauses.

| Engine | Language | Runs | Options |
|---|---|---|---|
| Kokoro (default) | English | on the worker (CPU) | 28 American and British voices; model quality fp32 / fp16 / int8 |
| okur-tts (default) | Turkish | on the worker (CPU) | seed: each seed gives a different take of the same script |
| EMA Lightning | Turkish | on the worker (CPU), about 15× faster than real time | seed |
| ElevenLabs | English, Turkish | ElevenLabs API, billed per character | the account's voices, model, stability, similarity, style, speaker boost, seed |

ElevenLabs needs an API key (System → Credentials or `EKIN_ELEVENLABS_API_KEY`); without one
it cannot be saved or previewed. The narration text is sent to ElevenLabs, and every take is
billed: the agent may narrate more than once while fitting the script to the video. Each
paragraph is one request (long ones are split at sentence ends), with the neighbouring text
sent along so the intonation carries over. Word timings come from ElevenLabs' character
timestamps.

**Preview** renders a sample on a worker. The pronunciation dictionary maps a written word to
how it should be said ("Acme" → "ek mi", "CBT" → "si bi ti"), for every engine.
Captions keep the written word. Pipelines and ad-hoc requests can override the engine, voice
and speed.

## Integrations

Everything optional degrades gracefully; **System** in the user menu shows what is set up.
API keys and service settings (Claude token and model, Pexels, OpenRouter, SMTP, Google
OAuth for YouTube and Search Console) can be entered under **System → Credentials** (admins); they are stored encrypted
with the instance key (`data/secret.key` or `EKIN_SECRET_KEY`) and override the
environment variables below, which remain the fallback.

| Feature | Settings |
|---|---|
| Authoring agent | `claude` signed in (Mac) or `CLAUDE_CODE_OAUTH_TOKEN` (server); `EKIN_CLAUDE_MODEL`, `EKIN_CLAUDE_EFFORT` (`low` … `max`; the CLI's default when unset) |
| Speech | `tools/speech` scripts via `uv` (weights download on first use) |
| Stock footage | `EKIN_PEXELS_API_KEY` |
| Shorts from long videos | `EKIN_SHORTS_SOURCE_MIN/MAX` (4m / 60m), `EKIN_SHORTS_CLIP_MIN/MAX` (20s / 60s), `EKIN_SHORTS_MAX_PER_VIDEO` (5), `EKIN_SHORTS_MIN_GAP` (30s) — see `docs/shorts.md` |
| Guardrails for scheduled runs | `EKIN_GUARD_MAX_IN_REVIEW` (5): no scheduled run starts while this many stories wait for a decision; `EKIN_GUARD_MAX_PER_WEEK` (10): most stories scheduled runs start in any 7 days. `0` turns a limit off. A run a person starts is never held back |
| ElevenLabs narration | `EKIN_ELEVENLABS_API_KEY`, or System → Credentials. A hybrid worker reads only its own environment. |
| Email digests | `EKIN_SMTP_HOST/PORT/USERNAME/PASSWORD/FROM` |
| Duplicate verdicts | `EKIN_OPENROUTER_API_KEY` (Jev) |
| AI visibility | The same OpenRouter key: every check asks the models you list (OpenRouter ids; `:online` searches the web) and OpenRouter bills each call. Prompts are drafted by the authoring agent. |
| Site crawl | `EKIN_CRAWL_DELAY` (500ms between requests); `EKIN_CRAWL_ALLOW_PRIVATE=true` to crawl a site on Ekin's own network |
| Changes | The blog target's repository (GitHub token with contents and, for pull requests, pull requests write access; or a local git checkout) and a build command in Settings › Site. Changes run on workers that share the server's database, with the site's toolchain installed (the `ekin` image has git and bun). |
| Search Console | The YouTube OAuth client with the `webmasters.readonly` scope added to its consent screen; redirect URI `<EKIN_PUBLIC_URL>/api/v1/oauth/searchconsole/callback`; then connect in Settings › Publishing |
| YouTube | `EKIN_YOUTUBE_CLIENT_ID/SECRET`; redirect URI `<EKIN_PUBLIC_URL>/api/v1/oauth/youtube/callback`; then connect the channel in workspace settings |
| Blog | Workspace settings → GitHub repo + token, or a local checkout. A GitHub blog either commits each approved article to its branch or opens a pull request for it (the token then needs pull requests write access too); the article waits in **Awaiting merge** and is marked published once the pull request is merged. The server checks open pull requests every `EKIN_MERGE_POLL` (5m); one closed without merging fails the article, and Retry opens a new one. |
| OpenSEO | An API key (`oseo_…`, from OpenSEO) under System → Credentials or `EKIN_OPENSEO_API_KEY`: refreshes call OpenSEO's endpoint directly (`research_keywords` per seed, `get_domain_keyword_suggestions` per competitor) and Ekin ranks the results itself. Without a key, the worker host's Claude Code with the OpenSEO plugin connected does the refresh. |
| Hybrid worker | Server: `EKIN_WORKER_TOKEN`. Mac: `EKIN_REMOTE_URL=… EKIN_WORKER_TOKEN=… ekin worker` |

Throttling lives in **host profiles** (System page, admins; the Jobs page has quick
controls): per-queue concurrency, heavy exclusivity and which queues count as heavy,
cooldown, pause, CPU limit, job priority, render duty cycle, chunks and scales. Heavy
queues default to agent, tts and render; on a Mac, drop agent so drafts (which mostly
wait on Claude) run beside a render. Job priority (nice 0–19, Linux and macOS) lowers the
job processes' scheduling priority so the host's own work comes first. The CPU limit (Linux) keeps the job processes (Claude Code,
Chrome, ffmpeg, speech) under a percent of the host's CPUs by pausing them with SIGSTOP
whenever they run over, as cpulimit(1) does; the Ekin server itself is never paused. A worker uses the profile named by `EKIN_WORKER_PROFILE`. The server's
own worker applies a save at once, waking slots that are idle or cooling down; a hybrid
worker fetches its profile from the server every few seconds and keeps its own `EKIN_*`
values until a profile of its name is saved. Running jobs finish; a pause stops new ones.

## Accounts

There is no sign-up page. The first account comes from `ekin user create`; it
also becomes the owner of any workspace created before accounts existed.
Everyone else is invited from a workspace's Members page: the owner copies the
link (valid 7 days) and sends it. Roles are per workspace: **owner** (settings
and members), **editor** (pipelines, runs, review), **viewer** (read only).

Sessions are HttpOnly cookies (30 days idle, 90 days at most).
`EKIN_PUBLIC_URL` must be the address people open in the browser
(`https://...` in production): it prefixes invitation links, is the trusted
origin for writes, and an https URL marks the cookie Secure.
`ekin user reset-password` recovers a locked-out account and signs it out
everywhere.

## Contributing

See `CONTRIBUTING.md`. `PLAN.md` describes the product and its decisions;
`CONVENTIONS.md` the code.

## License

Ekin is source-available under the [Functional Source License, Version 1.1, ALv2 Future
License](LICENSE.md) (FSL-1.1-ALv2). You may use, modify and self-host it for any purpose,
including commercially for your own content, except offering it to others as a commercial
product or service that competes with Ekin, such as paid hosting. Each release becomes
available under the Apache License 2.0 two years after it is published.
