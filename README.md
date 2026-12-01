# Nota

A macOS desktop app for proofreading and rewriting text via an OpenAI-compatible API (OpenAI or any compatible/local LLM server). The UI is Svelte 5 + Vite, the backend is Go (Wails 3), and it bundles as a native `.app` / `.dmg`.

Nota supports Apple Silicon Macs running macOS 15 or newer. Intel Macs and other operating systems are not supported.

## Requirements

- [Go](https://go.dev/) 1.26 or newer
- [Wails 3 CLI](https://v3.wails.io/) (`wails3` on PATH)
- Node.js
- [pnpm](https://pnpm.io/) (this project uses pnpm)
- Apple Silicon Mac running macOS 15 or newer
- Xcode Command Line Tools (needed to bundle for macOS)

Install the Wails CLI if needed:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

## Setup

```bash
cd frontend && pnpm install && cd ..
```

## Development

```bash
wails3 dev          # native window with hot reload (Vite + Go backend)
```

`wails3 dev` generates the bindings, builds the Go backend, and starts the Vite dev server.

To run the frontend alone in a browser (no Go backend — bindings will fail at runtime):

```bash
wails3 generate bindings
cd frontend && pnpm dev
```

## Package as macOS app

```bash
wails3 task package       # → bin/nota.app
wails3 task package:dmg   # → bin/nota.app + bin/nota.dmg
```

## Configuration

On first launch, open **Settings** and enter:

| Field | Description |
|-------|-------------|
| Endpoint URL | OpenAI-compatible API base URL (e.g. `https://api.openai.com/v1`). `/chat/completions` is appended automatically. |
| API Key | Bearer token for the endpoint. Local servers usually accept any non-empty value. |
| Model | Model name, e.g. `gpt-4o-mini`, `llama3.1`, or your local model id. |

Settings are saved to `~/Library/Application Support/com.nilambar.nota/settings.json`.

## Project layout

| Path | Purpose |
|------|---------|
| `frontend/src/` | Svelte 5 frontend |
| `frontend/bindings/` | Generated JS bindings for the Go service (do not edit) |
| `main.go` | Wails application entrypoint and window setup |
| `service.go` | Bound service: `GetSettings`, `SaveSettings`, `ListModels`, `TestConnection`, `Generate` |
| `api.go` | HTTP client, endpoint URL handling, response metadata |
| `prompts.go` | Proofread and email prompts, tone instructions |
| `settings.go` | Settings persistence and file permissions |
| `build/config.yml` | Wails app metadata and dev-mode configuration |
| `build/darwin/` | macOS plists, icon, and packaging assets |
| `assets/icon.png` | Source icon (1024×1024); also copied to `build/appicon.png` |

## Contributing

Contributions are welcome.

1. Fork the repository and create a branch off `main`.
2. Install dependencies with `cd frontend && pnpm install`.
3. Make your changes.
4. Test your changes before opening a pull request. The best check is to run the real macOS app — native window, Go backend, settings persistence, and the generated bindings all included:

   ```bash
   wails3 dev
   ```

   Confirm it still packages as a macOS app:

   ```bash
   wails3 task package
   ```

   For a frontend-only check without the native window, use `cd frontend && pnpm run build`.

5. Open a pull request against `main`.

**Notes**

- Use pnpm, not npm — the lockfile is `frontend/pnpm-lock.yaml`.
- Regenerate bindings after changing exported Go service methods or types:

  ```bash
  wails3 generate bindings
  ```

- There are no lint or test commands configured; the run and build checks above are the validation.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
