#!/usr/bin/env bash
# Run the quality gate and build the release artifacts.
#
#   ./scripts/bundle.sh
#
# Produces under dist/: Tersy.app, Tersy.dmg, Tersy-macos-arm64.zip and
# SHA256SUMS. Only darwin/arm64 is supported: no Intel build, no universal
# binary.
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
binary_name="$(awk -F'"' '/^[[:space:]]*APP_NAME:/ { print $2; exit }' "$root/Taskfile.yml")"
deployment_target="$(awk -F'"' '/MACOSX_DEPLOYMENT_TARGET:/ { print $2; exit }' "$root/build/darwin/Taskfile.yml")"

if [ -z "$app_name" ]; then
    printf 'error: build/config.yml has no info.productName\n' >&2
    exit 1
fi
if [ -z "$version" ]; then
    printf 'error: build/config.yml has no info.version\n' >&2
    exit 1
fi
if [ -z "$binary_name" ] || [ -z "$deployment_target" ]; then
    printf 'error: could not read APP_NAME or MACOSX_DEPLOYMENT_TARGET from the Taskfiles\n' >&2
    exit 1
fi

if [ "$(uname -s)" != "Darwin" ]; then
    printf 'error: this app targets macOS only (this host is %s)\n' "$(uname -s)" >&2
    exit 1
fi

# hw.optional.arm64 stays 1 on Apple silicon even under Rosetta, where uname -m
# reports x86_64; checking the hardware keeps an Intel build from passing as
# the supported target.
if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]; then
    printf 'error: Apple silicon required; this is an Intel Mac\n' >&2
    exit 1
fi

wails_version="$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
wails3="${WAILS3:-$(command -v wails3 || true)}"
if [ -z "$wails3" ]; then
    wails3="$(go env GOPATH)/bin/wails3"
fi
if [ ! -x "$wails3" ]; then
    printf 'error: wails3 CLI not found; install with:\n' >&2
    printf '  go install github.com/wailsapp/wails/v3/cmd/wails3@%s\n' "$wails_version" >&2
    exit 1
fi
if ! command -v pnpm >/dev/null 2>&1; then
    printf 'error: pnpm not found; install it with: npm install -g pnpm\n' >&2
    exit 1
fi

printf '==> frontend\n'
(
    cd frontend
    pnpm install --frozen-lockfile
    # main.go embeds frontend/dist, so the frontend must be built before Go can
    # compile or vet the main package on a fresh checkout.
    pnpm run build
)

printf '==> wails bindings\n'
bindings_state() {
    git status --porcelain -- frontend/bindings
}
bindings_before="$(bindings_state)"
"$wails3" generate bindings -clean=true -time-type=Date
# Keep generated file modes stable so regeneration does not dirty the tree with
# mode-only changes.
find frontend/bindings -type f -exec chmod 644 {} +
bindings_after="$(bindings_state)"
if [ "$bindings_before" != "$bindings_after" ]; then
    printf 'error: wails bindings changed during generation; commit them and retry:\n' >&2
    git status --short -- frontend/bindings >&2
    exit 1
fi

printf '==> gofmt\n'
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
    printf 'error: not gofmt-formatted:\n%s\n' "$unformatted" >&2
    exit 1
fi

printf '==> go vet\n'
go vet ./...

printf '==> go test\n'
go test ./...

printf '==> wails build (release)\n'
"$wails3" task package:dmg

built_app="$root/bin/$binary_name.app"
built_dmg="$root/bin/$binary_name.dmg"
if [ ! -d "$built_app" ]; then
    printf 'error: expected bundle not found: %s\n' "$built_app" >&2
    exit 1
fi
if [ ! -f "$built_dmg" ]; then
    printf 'error: expected disk image not found: %s\n' "$built_dmg" >&2
    exit 1
fi

printf '==> verify\n'
app_arch="$(lipo -archs "$built_app/Contents/MacOS/$binary_name")"
if [ "$app_arch" != "arm64" ]; then
    printf 'error: expected arm64 app binary, got: %s\n' "$app_arch" >&2
    exit 1
fi

plist_min="$(plutil -extract LSMinimumSystemVersion raw -o - "$built_app/Contents/Info.plist" 2>/dev/null || true)"
if [ "${plist_min%.*}" != "$deployment_target" ]; then
    printf 'error: expected LSMinimumSystemVersion %s.x, got: %s\n' "$deployment_target" "$plist_min" >&2
    exit 1
fi

binary_min="$(vtool -show-build "$built_app/Contents/MacOS/$binary_name" | awk '/minos/ { print $2; exit }')"
if [ "$binary_min" != "$deployment_target" ]; then
    printf 'error: expected Mach-O minos %s, got: %s\n' "$deployment_target" "$binary_min" >&2
    exit 1
fi

rm -rf "$root/dist"
mkdir -p "$root/dist"
dist_app="$root/dist/$app_name.app"
ditto "$built_app" "$dist_app"
cp "$built_dmg" "$root/dist/$app_name.dmg"
codesign --verify --deep --strict "$dist_app"

printf '==> package\n'
zip="$root/dist/$app_name-macos-arm64.zip"
# --norsrc --noextattr keeps AppleDouble ._* entries out of the archive; the
# signature lives in the Mach-O and CodeResources, not in an xattr.
ditto -c -k --norsrc --noextattr --keepParent "$dist_app" "$zip"
(
    cd "$root/dist"
    shasum -a 256 "$app_name-macos-arm64.zip" "$app_name.dmg" >SHA256SUMS
)

printf '\nbundle:  %s\narchive: %s\ndmg:     %s\ndigest:  %s\nversion: %s\n' \
    "$dist_app" "$zip" "$root/dist/$app_name.dmg" "$(cat "$root/dist/SHA256SUMS")" "$version"
