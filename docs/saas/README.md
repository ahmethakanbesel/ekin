# Ekin SaaS mock

A clickable mock of the landing page and the app: Svelte 5, Bits UI, Tailwind v4, Bun.

One line runs through it: drafts wait below, approved work grows above. Yellow means a
piece needs a person, hatching means it is being drafted, and everything moves by growing
up from its baseline. Tokens are in `src/app.css`; the field is `src/ui/Field.svelte`.

All data is synthetic (`src/data.svelte.ts`); nothing calls the API. The shipped UI in `web/` and `site/` is unchanged.

    bun install
    bun run dev      # http://localhost:5180

- `#/` landing page; the window under the headline is the app itself
- `#/start` the flow after entering a website
- `#/app/today`, `review`, `pipelines`, `site`, `visibility`
- In review: `J`/`K` move, `A` approves. `⌘K` finds.
