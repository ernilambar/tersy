# shellcheck shell=bash
# Helpers for reading the v3 build config from shell scripts.
#
# Sourced by scripts/bundle.sh, scripts/dev.sh and the release workflow, so the product name
# and version exist in exactly one place: build/config.yml, which also feeds
# the bundle's Info.plist.

# read_info prints one scalar from the top-level `info:` block in build/config.yml.
# The file is YAML; only these scalars are read outside the wails3 CLI, so awk
# keeps the scripts free of a YAML dependency.
read_info() {
    local key="$1" file="${2:-build/config.yml}"
    awk -v key="$key" '
        /^info:/ { in_info = 1; next }
        in_info && /^[^[:space:]]/ { exit }
        in_info && $1 == key":" {
            sub(/^[[:space:]]*[^:]+:[[:space:]]*/, "")
            gsub(/^"|"$/, "")
            print
            exit
        }
    ' "$file"
}
