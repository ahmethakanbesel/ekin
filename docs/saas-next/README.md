# Ekin SaaS mock, second direction

A clickable mock of a landing page, a sign-up flow and the app: Svelte 5, Bits UI, Tailwind v4, Bun.
All data is synthetic (`src/store.svelte.ts`) and resets on reload; nothing calls the API.
The shipped UI (`web/`, `site/`) and the other mock (`docs/saas`) are unchanged.

    bun install
    bun run dev      # http://localhost:5181

- `#/` landing page. The window in the hero is the app itself, not a picture of it.
- `#/start` what happens after entering a website
- `#/app/review`, `calendar`, `pipelines`, `site`, `answers`

In review: `J`/`K` move, `A` approves, `R` requests changes. `⌘K` finds.

It follows the brand kit (`brand/README.md`). Motion lives in `src/motion.ts` and the `--spring`
and `--settle` curves in `src/app.css`; `--move` is zero when less motion is preferred.
