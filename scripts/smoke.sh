#!/bin/sh
set -eu

binary=$1
name=stackcheck-smoke-$$
# The scanner can start before Docker lists its own container. Use a
# separate, already running fixture for both scans.
docker run -d --name "$name" --restart unless-stopped --network host \
    --user 65534:65534 --cap-drop ALL --security-opt no-new-privileges --read-only \
    -v /var/run/docker.sock:/var/run/docker.sock:ro alpine:3.22 sleep 600
trap 'docker rm -f "$name" >/dev/null' EXIT

verify_scan() {
    status=0
    report=$("$@") || status=$?
    printf 'Scan exit %s\n%s\n' "$status" "$report"
    test "$status" = 1
    printf '%s\n' "$report" | grep -F "docker-socket \"$name\""
    printf '%s\n' "$report" | grep -F "host-network \"$name\""
}

verify_scan "$binary" scan
docker build -t stackcheck:smoke .
verify_scan docker run --rm --name "$name-image" \
    -v /var/run/docker.sock:/var/run/docker.sock:ro stackcheck:smoke scan
