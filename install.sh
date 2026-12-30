#!/bin/sh
# Installs the latest Quartzite on macOS or Linux. Run it again to update.
#
#   curl -fsSL https://github.com/bachittle/quartzite/releases/latest/download/install.sh | sh
#
# It downloads one program, checks it against the release's checksums, and puts
# it in ~/.local/bin. It needs no password and never touches your documents.
#
#   QUARTZITE_BIN=/some/folder   put the program somewhere else
#   QUARTZITE_VERSION=v0.1.0     install that release instead of the latest
set -eu

fail() {
  echo "install: $*" >&2
  exit 1
}

# Everything is in a function, so a download cut off halfway runs nothing.
main() {
  releases=https://github.com/bachittle/quartzite/releases
  bin=${QUARTZITE_BIN:-$HOME/.local/bin}

  case $(uname -s) in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) fail "there is no download for $(uname -s) yet. It can be built from source: https://github.com/bachittle/quartzite" ;;
  esac
  case $(uname -m) in
    arm64 | aarch64) arch=arm64 ;;
    x86_64 | amd64) arch=amd64 ;;
    *) fail "there is no download for $(uname -m) yet. It can be built from source: https://github.com/bachittle/quartzite" ;;
  esac
  # A terminal running under Rosetta says x86_64 on an Apple silicon Mac.
  if [ "$os" = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = 1 ]; then
    arch=arm64
  fi

  if [ -n "${QUARTZITE_VERSION:-}" ]; then
    from=$releases/download/$QUARTZITE_VERSION
  else
    from=$releases/latest/download
  fi
  from=${QUARTZITE_FROM:-$from} # used by scripts/test-release.sh
  file=quartzite_${os}_${arch}.tar.gz

  for tool in curl tar; do
    command -v $tool >/dev/null || fail "this needs $tool, which is not installed"
  done
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT

  echo "Downloading $file"
  curl -fsSL "$from/$file" -o "$tmp/$file" || fail "could not download $from/$file"
  curl -fsSL "$from/checksums.txt" -o "$tmp/checksums.txt" || fail "could not download the checksums"

  want=$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/checksums.txt")
  if command -v sha256sum >/dev/null; then
    got=$(sha256sum "$tmp/$file" | cut -d ' ' -f 1)
  else
    got=$(shasum -a 256 "$tmp/$file" | cut -d ' ' -f 1)
  fi
  [ -n "$want" ] && [ "$want" = "$got" ] || fail "the download does not match its checksum, so nothing was installed"

  tar -xzf "$tmp/$file" -C "$tmp" quartzite
  mkdir -p "$bin"
  # Copied beside the old one first: the switch is then one step, and it works
  # while Quartzite is running.
  cp "$tmp/quartzite" "$bin/.quartzite.new"
  chmod 755 "$bin/.quartzite.new"
  mv -f "$bin/.quartzite.new" "$bin/quartzite"

  echo "Installed $("$bin/quartzite" -version) in $bin"
  echo
  run=quartzite
  case ":$PATH:" in
    *":$bin:"*) ;;
    *)
      run=$bin/quartzite
      echo "$bin is not on your PATH. To type just \"quartzite\", add this to your shell's profile:"
      echo "  export PATH=\"$bin:\$PATH\""
      echo
      ;;
  esac
  echo "Start it with your notes, then open http://localhost:5003"
  echo "  $run -vault ~/path/to/your/notes"
}

main
