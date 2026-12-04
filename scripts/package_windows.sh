#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(cat VERSION)
mkdir -p dist
for pair in amd64:x64 386:x86 arm64:arm64; do
  arch=${pair%:*}
  suffix=${pair#*:}
  GOOS=windows GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath \
    -ldflags='-s -w -H windowsgui -buildid=' \
    -o "dist/BilaKey-PC-$version-$suffix.exe" ./cmd/bilakey
done
makensis -WX -V2 "-DVERSION=$version" installer/BilaKey.nsi
(cd dist && sha256sum "BilaKey-PC-$version-"{Setup,x64,x86,arm64}.exe > "SHA256SUMS-$version.txt")
