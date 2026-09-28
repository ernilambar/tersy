# Nota

A macOS desktop app for proofreading and rewriting text via an OpenAI-compatible API (OpenAI or any compatible/local LLM server). The UI is Svelte 5 + Vite, the backend is Rust (Tauri 2), and it bundles as a native `.app` / `.dmg`.

## Requirements

- [Rust](https://rustup.rs/) (stable toolchain, `cargo` on PATH)
- Node.js
- [pnpm](https://pnpm.io/) (this project uses pnpm)
- Xcode Command Line Tools (needed to bundle for macOS)

## Setup

```bash
pnpm install
```

## Development

```bash
pnpm run app:dev     # native window with hot reload (Vite + Rust backend)
```

To run the frontend alone in a browser (no Rust backend — `invoke` calls will fail):

```bash
pnpm run dev
```

## Package as macOS app

```bash
pnpm run app:build   # → src-tauri/target/release/bundle/{macos,dmg}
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
| `src/` | Svelte 5 frontend (Vite) |
| `src-tauri/src/main.rs` | Rust backend — `get_settings`, `save_settings`, `generate` |
| `src-tauri/tauri.conf.json` | Tauri app, window, and bundle configuration |
| `assets/icon.png` | Source icon (1024×1024); regenerate with `npx tauri icon assets/icon.png` |

## Contributing

Contributions are welcome.

1. Fork the repository and create a branch off `main`.
2. Install dependencies with `pnpm install`.
3. Make your changes.
4. Verify the build before opening a pull request:

   ```bash
   pnpm run build                # frontend (Vite)
   cd src-tauri && cargo check   # Rust backend
   ```

5. Open a pull request against `main`.

**Notes**

- Use pnpm, not npm — the lockfile is `pnpm-lock.yaml`.
- There are no lint or test commands configured; the build checks above are the validation.
- The proofread and email prompts live in `src-tauri/src/main.rs`.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
