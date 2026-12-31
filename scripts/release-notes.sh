#!/bin/sh
# Prints one version's entry from CHANGELOG.md, for its release page.
#
#   scripts/release-notes.sh v0.1.0
set -eu
version=${1:?usage: $0 v1.2.3}
notes=$(awk -v v="$version" '/^## / { on = ($2 == v); next } on' "$(dirname "$0")/../CHANGELOG.md")
[ -n "$notes" ] || { echo "CHANGELOG.md has no entry for $version" >&2; exit 1; }
printf '%s\n' "$notes" | sed '/./,$!d'
