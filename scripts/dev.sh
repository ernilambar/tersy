#!/usr/bin/env bash
# Run Tersy in development, or install a verified release bundle.
#
#   ./scripts/dev.sh             hot-reload dev loop via wails3 dev
#   ./scripts/dev.sh --release   run scripts/bundle.sh, then install and launch dist/Tersy.app
#
# The --release path installs the bundle to /Applications, which is the only way
# to test bundle-only behaviour: the Dock icon, app menu and LaunchServices
# registration. The installed copy is killed before it is replaced.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

config="$root/build/config.yml"

read_info() {
    awk -v key="$1" '
        /^info:/ { in_info = 1; next }
        in_info && /^[^[:space:]]/ { in_info = 0 }
        in_info && $1 == key":" {
            sub(/^[[:space:]]*[^:]+:[[:space:]]*/, "")
            gsub(/^"|"$/, "")
            print
            exit
        }
    ' "$config"
}

app_name="$(read_info productName)"
version="$(read_info version)"
if [ -z "$app_name" ] || [ -z "$version" ]; then
    printf 'error: build/config.yml must define info.productName and info.version\n' >&2
    exit 1
fi

usage() {
    cat <<'EOF'
usage: scripts/dev.sh [--release]

  --release  run scripts/bundle.sh and install its verified bundle
EOF
}

release=false
for arg in "$@"; do
    case "$arg" in
        --release) release=true ;;
        -h | --help)
            usage
            exit 0
            ;;
        *)
            printf 'unknown argument: %s\n\n' "$arg" >&2
            usage >&2
            exit 2
            ;;
    esac
done

if [ "$(uname -s)" != "Darwin" ]; then
    printf 'error: this app targets macOS only (this host is %s)\n' "$(uname -s)" >&2
    exit 1
fi

# hw.optional.arm64 stays 1 on Apple silicon even under Rosetta, where uname -m
# reports x86_64; checking the hardware keeps an Intel build from being tested
# as if it were a supported target.
if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]; then
    printf 'error: Apple silicon required; this is an Intel Mac\n' >&2
    exit 1
fi

if $release; then
    "$root/scripts/bundle.sh"
    app="$root/dist/$app_name.app"
else
    version_wanted="$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
    wails3="${WAILS3:-$(command -v wails3 || true)}"
    if [ -z "$wails3" ]; then
        wails3="$(go env GOPATH)/bin/wails3"
    fi
    if [ ! -x "$wails3" ]; then
        printf 'error: wails3 CLI not found; install with:\n' >&2
        printf '  go install github.com/wailsapp/wails/v3/cmd/wails3@%s\n' "$version_wanted" >&2
        exit 1
    fi
    if ! command -v pnpm >/dev/null 2>&1; then
        printf 'error: pnpm not found; install it with: npm install -g pnpm\n' >&2
        exit 1
    fi

    exec "$wails3" dev -config ./build/config.yml -port "${WAILS_VITE_PORT:-9245}"
fi

if [ ! -d "$app" ]; then
    printf 'error: expected bundle not found: %s\n' "$app" >&2
    exit 1
fi

dest="/Applications/$app_name.app"
lsregister="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"
if pkill -f "$dest/Contents/MacOS/"; then
    while pgrep -f "$dest/Contents/MacOS/" >/dev/null; do
        sleep 0.1
    done
fi

rm -rf "$dest"
ditto "$app" "$dest"
# Finder only notices a replaced bundle once LaunchServices forgets the old one.
"$lsregister" -f "$dest"

printf 'Installed %s (%s) to %s\n' "$app" "$version" "$dest"
open "$dest"
