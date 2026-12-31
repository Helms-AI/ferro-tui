#!/bin/sh
# Install one pinned release and provision the matching public tool bundle.
set -eu
version=v0.10.0
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) platform=darwin-arm64 ;;
  Linux-aarch64|Linux-arm64) platform=linux-arm64 ;;
  Linux-x86_64) platform=linux-amd64 ;;
  *) echo "Ferro TUI supports Apple Silicon and Linux arm64 or amd64." >&2; exit 1 ;;
esac
bin="${FERRO_TUI_BIN:-$HOME/.local/bin}"
mkdir -p "$bin"
tmp="$(mktemp -d "$bin/.ferro-install.XXXXXXXX")"
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
base="https://github.com/Helms-AI/ferro-tui/releases/download/$version"
exe="ferro-tui-$platform"
curl -fsSL "$base/SHA256SUMS.txt" -o "$tmp/checksums"
curl -fsSL "$base/$exe" -o "$tmp/$exe"
(
  cd "$tmp"
  awk -v f="$exe" '$2==f && length($1)==64 && $1 ~ /^[a-f0-9]+$/ {print $1 "  " f; n++} END{exit n!=1}' checksums > expected
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum -c expected
  else
    shasum -a 256 -c expected
  fi
)
chmod 755 "$tmp/$exe"
"$tmp/$exe" setup
if [ -d "$bin/ferro-tui" ]; then echo "Destination is a directory." >&2; exit 1; fi
mv -f "$tmp/$exe" "$bin/ferro-tui"
printf 'Installed %s. Run %s/ferro-tui in your project.\n' "$version" "$bin"
