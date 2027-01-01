#!/bin/sh
set -eu

output=${1:-dist}
mkdir "$output"
for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -buildvcs=false \
        -o "$output/stackcheck-linux-$arch" ./cmd/stackcheck
done
cd "$output"
if command -v sha256sum >/dev/null; then
    sha256sum stackcheck-linux-amd64 stackcheck-linux-arm64 > SHA256SUMS
else
    shasum -a 256 stackcheck-linux-amd64 stackcheck-linux-arm64 > SHA256SUMS
fi
