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
4. Test your changes before opening a pull request. The best check is to run the real macOS app — native window, Rust backend, settings persistence, and the `invoke()` calls all included:

   ```bash
   pnpm run app:dev
   ```

   Confirm it still packages as a macOS app:

   ```bash
   pnpm run app:build   # → src-tauri/target/release/bundle/{macos,dmg}
   ```

   For a frontend-only check without the native window, use `pnpm run build`.

5. Open a pull request against `main`.

**Notes**

- Use pnpm, not npm — the lockfile is `pnpm-lock.yaml`.
- `pnpm run app:dev` and `pnpm run app:build` need the Rust toolchain and Xcode Command Line Tools (see [Requirements](#requirements)).
- There are no lint or test commands configured; the run and build checks above are the validation.
- The proofread and email prompts live in `src-tauri/src/main.rs`.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
