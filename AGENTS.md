# AGENTS.md

This file provides guidance to coding agents working with code in this repository.

## Commands

```bash
npm run app:dev      # Tauri dev: Vite dev server + Rust backend in a native window
npm run app:build    # Build + bundle as Nota.app / Nota.dmg
npm run dev          # Vite dev server only (no Rust backend)
npm run build        # Vite production build → dist/
```

There are no lint or test commands configured.

## Architecture

This is a **Tauri 2 desktop app** — a Svelte 5 SPA running in the platform WebView, backed by a Rust process, bundled as a native macOS app.

**Two-process mental model:**
- `src-tauri/src/main.rs` — Rust backend. Owns all filesystem access and network calls. Exposes three commands via `invoke_handler`: `get_settings`, `save_settings`, and `generate`.
- `src/` — Svelte 5 frontend (compiled by Vite). Runs in the WebView and talks to the backend **only** through `invoke()` from `@tauri-apps/api/core`. There is no HTTP server and no `fetch` to a local API.

**Why this matters:** The WebView has no persistent storage. All persistence goes through the Rust commands, which write to the Tauri app config dir (`~/Library/Application Support/com.nilambar.nota/settings.json`).

## Settings flow

`src/lib/settings.js` is the only file that touches persistence. `loadSettings()` and `saveSettings()` are async and call `invoke('get_settings')` / `invoke('save_settings')`. `App.svelte` loads settings in `onMount`; `Settings.svelte` saves on form submit.

## API integration

`App.svelte` calls `invoke('generate', { request: { input, tone, mode } })`. The Rust `generate` command reads the stored settings itself, then POSTs to the configured WordPress REST endpoint with HTTP Basic Auth via `reqwest`. Keeping the request in Rust avoids WebView CORS restrictions and keeps the application password out of JavaScript.

The endpoint is expected to return `{ data: { output: string, meta: object } }`; Rust flattens this to `{ ok, output, meta }` (or `{ ok: false, message }`). The `meta` shape is rendered by `buildGenerationMetaLines()` in `src/lib/utils.js`.
