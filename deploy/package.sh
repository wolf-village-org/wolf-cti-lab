#!/bin/sh
# From the repository root on Linux, after rebuilding the embedded HTML.
set -eu
export GOOS=linux CGO_ENABLED=0
for arch in arm64 amd64; do
  out=bin/linux-$arch
  mkdir -p "$out"
  for cmd in wolf-lab wolf; do
    target=.
    if [ "$cmd" = wolf ]; then target=./cmd/wolf; fi
    GOARCH=$arch go build -trimpath -ldflags="-s -w" -o "$out/$cmd" "$target"
  done
  tar --owner=0 --group=0 --mode='u+rw,go+r,go-w' -czf "bin/wolf-cti-lab-linux-$arch.tar.gz" \
    deploy/wolf-lab.service deploy/wolf-cti.env.example deploy/README.md \
    examples/tutorial.json examples/intel-sample.csv LICENSE README.md SECURITY.md -C "$out" wolf-lab wolf
done
(cd bin && sha256sum wolf-cti-lab-linux-arm64.tar.gz wolf-cti-lab-linux-amd64.tar.gz > SHA256SUMS)
