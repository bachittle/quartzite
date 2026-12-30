#!/bin/sh
# Installs what is in dist/ the way a new user would, with an empty home folder,
# and checks that it runs. Build it first with scripts/build-release.sh.
#
#   scripts/test-release.sh v0.1.0
set -eu

version=${1:?usage: $0 v1.2.3}
port=${PORT:-5093}
dist=$(cd "$(dirname "$0")/../dist" && pwd)
home=$(mktemp -d)
pid=
trap '[ -z "$pid" ] || kill "$pid" 2>/dev/null; rm -rf "$home"' EXIT
cd "$home"

no() { echo "FAIL: $*" >&2; [ ! -f log ] || cat log >&2; exit 1; }
has() { # has <what> <text> <url> [curl options]
  what=$1 text=$2 url=http://127.0.0.1:$port$3; shift 3
  curl -fsS "$url" "$@" > out || no "$what: no answer"
  grep -q -- "$text" out || no "$what: no \"$text\" in the answer"
  echo "ok: $what"
}

HOME=$home QUARTZITE_FROM=file://$dist sh "$dist/install.sh"
"$home/.local/bin/quartzite" -version | grep -q "quartzite $version (" || no "wrong version"

mkdir notes
echo 'A note about [[Welcome]].' > notes/first.md
env -u QUARTZITE_STORE -u QUARTZITE_VAULT HOME="$home" "$home/.local/bin/quartzite" -addr "127.0.0.1:$port" -vault "$home/notes" > log 2>&1 &
pid=$!
for _ in $(seq 50); do curl -fs "http://127.0.0.1:$port/api/health" >/dev/null && break; sleep 0.1; done

has "says its version" "\"version\":\"$version\"" /api/health
has "the page is built in" "<title>" /
has "so are its scripts" "quartzite" /assets/app.js
has "the vault is indexed" '"path":"first.md"' "/api/docs?source=vault"
has "the store was seeded" '"title":"Welcome' "/api/docs?source=store"
has "an agent can write" '"source":"store"' /api/docs -H 'Content-Type: application/json' -d '{"title":"Made","format":"md","content":"About [[first]]."}'
[ -f "$home/quartzite-store/made.md" ] || no "the store is not ~/quartzite-store"
[ "$(ls notes)" = first.md ] || no "something was written to the vault"

# A damaged download must not replace a working program.
mkdir bad
cp "$dist"/* bad/
for f in bad/*.tar.gz; do echo x >> "$f"; done
if HOME=$home QUARTZITE_FROM=file://$home/bad sh "$dist/install.sh" > out 2>&1; then no "installed a damaged download"; fi
grep -q checksum out || no "failed for another reason: $(cat out)"
"$home/.local/bin/quartzite" -version > /dev/null || no "the old program is gone"
echo "ok: a damaged download is refused"
