# Contributing

Contributions are welcome. Tersy targets Apple Silicon Macs running macOS 15 or newer only; do not add Windows, Linux, Intel, or universal build paths.

## Workflow

1. Fork the repository and create a branch off `main`.
2. Install the toolchain and dependencies described in [docs/development.md](docs/development.md).
3. Make your change.
4. If you changed exported Go service methods or model structs, regenerate bindings with `wails3 generate bindings -clean=true -time-type=Date` and commit the result. Never edit `frontend/bindings/` by hand.
5. Run the quality gate:

   ```bash
   ./scripts/bundle.sh
   ```

6. Test the real macOS app with `./scripts/dev.sh`.
7. Open a pull request against `main`.

## Guidelines

- Keep changes focused; do not combine unrelated refactors with fixes.
- Use pnpm, not npm or yarn; the lockfile is `frontend/pnpm-lock.yaml`.
- Follow `.editorconfig`: tabs, LF endings, final newline.
- Use concise, imperative commit subjects, e.g. `Add model filtering`. Do not use conventional prefixes such as `feat:` or `fix:`.
- Update the relevant file under `docs/` when user-visible behavior changes.
- Include the commands you ran and their results in the pull request description.

## Quality gate

`./scripts/bundle.sh` runs the full gate and builds the release artifacts. The individual commands are listed in [docs/development.md](docs/development.md#quality-gate).

## Reporting issues

Include the macOS version, the endpoint type (OpenAI or local server), and reproduction steps. Never paste API keys.
