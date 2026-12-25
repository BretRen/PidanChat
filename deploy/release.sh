#!/bin/sh
set -eu
test -f frontend/build/index.html || { echo 'Run pnpm --dir frontend build first.' >&2; exit 1; }
mkdir -p dist/release
for target in linux/amd64 linux/arm64 darwin/arm64 windows/amd64; do
  os=${target%/*}
  arch=${target#*/}
  name=pidanchat-$os-$arch
  if [ "$os" = windows ]; then name=$name.exe; fi
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -buildvcs=false -trimpath -ldflags='-s -w' -o "dist/release/$name" .
done
(cd dist/release && sha256sum pidanchat-* > SHA256SUMS)
