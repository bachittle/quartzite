#!/bin/sh
# Builds the downloads of one release into dist/.
#
#   scripts/build-release.sh v0.1.0
#
# The names carry no version, so releases/latest/download/<name> always works.
# The Windows one is made on Windows (scripts/build-windows.ps1); the release
# workflow puts it in windows-dist/ and it is added here.
set -eu

version=${1:-}
case $version in
  v[0-9]*) ;;
  *) echo "usage: $0 v1.2.3" >&2; exit 1 ;;
esac

cd "$(dirname "$0")/.."
rm -rf dist
mkdir dist
export COPYFILE_DISABLE=1 # keeps macOS tar from adding ._ files

for target in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64; do
  os=${target%/*} arch=${target#*/}
  name=quartzite_${os}_${arch}
  mkdir "dist/$name"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -buildvcs=false \
    -ldflags "-s -w -X main.version=$version" -o "dist/$name/quartzite" ./cmd/quartzite
  cp LICENSE README.md "dist/$name/"
  tar -C "dist/$name" -czf "dist/$name.tar.gz" quartzite LICENSE README.md
  rm -r "dist/$name"
done

cp install.sh install.ps1 dist/
[ ! -d windows-dist ] || cp windows-dist/*.zip dist/
cd dist
set -- *.tar.gz
[ ! -f quartzite_windows_amd64.zip ] || set -- "$@" quartzite_windows_amd64.zip
if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi > checksums.txt
ls -l
