#!/bin/sh
set -eu

binary=$1
name=stackcheck-smoke-$$
docker run -d --name "$name" --restart unless-stopped --network host alpine:3.22 sleep 600
trap 'docker rm -f "$name" >/dev/null' EXIT
report=$("$binary" scan)
printf '%s\n' "$report" | grep -F "host-network \"$name\""
docker build -t stackcheck:smoke .
status=0
report=$(docker run --rm --name "$name-image" -v /var/run/docker.sock:/var/run/docker.sock:ro stackcheck:smoke scan) || status=$?
printf 'Container scan exit %s\n%s\n' "$status" "$report"
test "$status" = 1
printf '%s\n' "$report" | grep -F "docker-socket \"$name-image\""
printf '%s\n' "$report" | grep -F "host-network \"$name\""
