#!/usr/bin/env bash
# Installs git-cliff on a Linux runner, for the release workflows. Pinned,
# with checksums.
set -euo pipefail

V=2.14.2
case "$(uname -m)" in
  x86_64) A=x86_64; SUM=26d1f7c8ea2400f2ccb0b2e7f321635f600b583bf4cd1f7afaa5e8c24068ad1088a2504e0a4d9f4333d4bb20a80329327d9462634343ee3af91e1a7fbdc6f18a ;;
  aarch64) A=aarch64; SUM=fd27768ea76fea8c3ba3f3247fef2f6604988b629f15e48bf40be5eaa08b8fef2e4087cc9c8af16bc522bc19cc369611fa7692101b513f63469ad58522708600 ;;
  *) echo "::error::no git-cliff for $(uname -m)"; exit 1 ;;
esac
F="git-cliff-$V-$A-unknown-linux-gnu.tar.gz"
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/$F" "https://github.com/orhun/git-cliff/releases/download/v$V/$F"
echo "$SUM  $tmp/$F" | sha512sum -c -
tar -xzf "$tmp/$F" -C "$tmp"
install "$tmp/git-cliff-$V/git-cliff" /usr/local/bin/
