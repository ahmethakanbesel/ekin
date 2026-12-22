# Ekin SaaS mock

A clickable mock of the landing page and the app: Svelte 5, Bits UI, Tailwind v4, Bun.
All data is synthetic (`src/data.svelte.ts`); nothing calls the API. The shipped UI in `web/` and `site/` is unchanged.

    bun install
    bun run dev      # http://localhost:5180

- `#/` landing page; the window under the headline is the app itself
- `#/start` the flow after entering a website
- `#/app/today`, `review`, `pipelines`, `site`, `visibility`
- In review: `J`/`K` move, `A` approves. `⌘K` finds.
