#!/usr/bin/env bash
set -euo pipefail

root="${TINYGO_HOME:-$HOME/.local/share/tinygo}"

case "$(uname -s)" in
Linux) os=linux ;;
Darwin) os=darwin ;;
*)
	echo "unsupported OS: $(uname -s). On Windows download tinygo-dev.windows-amd64.zip from the dev-latest release." >&2
	exit 1
	;;
esac

case "$(uname -m)" in
x86_64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
armv7l) arch=arm ;;
*)
	echo "unsupported architecture: $(uname -m)" >&2
	exit 1
	;;
esac

url="https://github.com/tinygo-org/tinygo/releases/download/dev-latest/tinygo-dev.$os-$arch.tar.gz"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
echo "downloading $url"
curl -fsSL "$url" -o "$tmp/tinygo.tar.gz"
mkdir -p "$tmp/x"
tar -xzf "$tmp/tinygo.tar.gz" -C "$tmp/x"

mkdir -p "$root"
rm -rf "${root:?}/dev"
mv "$tmp/x/tinygo" "$root/dev"
ln -sfn "$root/dev" "$root/current"
echo "using $("$root/current/bin/tinygo" version)"

case ":$PATH:" in
*":$root/current/bin:"*) ;;
*) echo "add to PATH: export PATH=\"$root/current/bin:\$PATH\"" ;;
esac
