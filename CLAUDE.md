# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
deno task dev        # Vite dev server (hot reload, no server.ts)
deno task build      # Vite production build → dist/
deno task package    # Build + package as Nottify.app (macOS desktop app)
```

To run the full app locally (frontend + backend together), build first then run the server:

```bash
deno task build && deno run --allow-net --allow-read --allow-write --allow-env server.ts
```

No lint or test commands are configured.

## Architecture

This is a **Deno Desktop app** — a Svelte SPA served by a Deno HTTP server, packaged as a native macOS `.app` via `deno desktop`.

**Two-process mental model:**
- `server.ts` — Deno backend. Serves the built `dist/` assets and handles `GET/POST /api/settings`. Runs as a native process with full filesystem access.
- `src/` — Svelte 5 frontend (compiled by Vite). Runs in a WebView. Communicates with the backend only via `fetch()`.

**Why this matters:** The WebView has no persistent storage (localStorage is wiped on restart). All persistence goes through `server.ts`, which writes to `~/.config/nottify/settings.json`.

## Settings flow

`src/lib/settings.js` is the only file that touches persistence. `loadSettings()` and `saveSettings()` are async and call `/api/settings`. `App.svelte` loads settings in `onMount`; `Settings.svelte` saves on form submit.

## API integration

The app POSTs user text to a WordPress REST endpoint configured in settings, authenticated via HTTP Basic Auth (`btoa(username:password)`). The endpoint is expected to return `{ data: { output: string, meta: object } }`. The `meta` shape is parsed by `buildGenerationMetaLines()` in `src/lib/utils.js`.
