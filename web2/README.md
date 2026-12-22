# Ekin dashboard, Svelte

A second dashboard on the same `/api/v1` as `web/`: Svelte 5, Bits UI, Tailwind and Bun.
Both can run against one server; they share sessions, routes and data.

```sh
bun install
EKIN_BACKEND_URL=http://127.0.0.1:8080 bun run dev   # http://localhost:5174, proxies /api
bun run check                                        # types and accessibility, warnings fail
bun run build                                        # dist/
```

To serve the build from Ekin itself, start it with `EKIN_WEB_DIR=web2/dist`.

- `src/features/<area>` holds each page and its parts, `src/ui` the shared controls,
  `src/queries` the API calls, `src/i18n` every word on screen.
- Colours come from `docs/dashboard`; the dark theme is derived from them. They are tokens
  at the top of `src/app.css`.
- Sizes are in rem. Above a 1920px window the root size grows with it, so 2560 and 3840
  wide windows get a larger interface and more columns.
- `bun run generate:client` refreshes `src/api/schema.d.ts` after `api/openapi.yaml` changes.
