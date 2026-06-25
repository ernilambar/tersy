# Nottify

A macOS desktop app for proofreading and rewriting text via a WordPress REST API backend. Built with Svelte 5 + Vite, served by a Deno HTTP server, and packaged as a native `.app` using Deno Desktop.

## Requirements

- [Deno](https://deno.com/) (with `deno desktop` support)
- Node.js (for Vite/Svelte dependencies)

## Setup

```bash
npm install
```

## Development

```bash
deno task dev       # Vite dev server with hot reload
```

> Note: `deno task dev` runs the frontend only. Settings persistence (`/api/settings`) requires the full server — see **Running locally** below.

## Running locally

```bash
deno task build && deno run --allow-env=HOME --allow-net --allow-read --allow-write server.ts
```

Then open the URL printed by the server.

## Package as macOS app

```bash
deno task package   # Outputs Nottify.app
```

## Configuration

On first launch, open **Settings** and enter:

| Field | Description |
|-------|-------------|
| API URL | Full WordPress REST endpoint (e.g. `https://example.com/wp-json/notira/v1/generate`) |
| Username | WordPress username |
| Application Password | WP Application Password — not your login password |

Settings are saved to `~/.config/nottify/settings.json`.
