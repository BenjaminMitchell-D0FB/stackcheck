# StackCheck

**One command. A health and security report for your Docker stack.**

StackCheck examines running Docker containers, scores the checks it performs
out of 100, and explains which fixes to prioritize. It never modifies your
Docker resources. See the [roadmap](ROADMAP.md) for planned features.

## Try the v0.1 scanner

Build from source with Go 1.26 or later and a local Docker Engine.

```sh
go build -o stackcheck ./cmd/stackcheck
./stackcheck scan
```

The default socket is `/var/run/docker.sock`. Set `DOCKER_HOST` to a local
`unix://` socket URL for a different installation. Remote endpoints are
rejected. A scan needs access to the Docker API.

To build both Linux binaries and their checksums, run `sh scripts/build.sh`
with a fresh output directory. The default is `dist`. Check the files with
`(cd dist && sha256sum -c SHA256SUMS)` on Linux.

To build and run the image locally on Linux:

```sh
docker build -t stackcheck:local .
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock:ro stackcheck:local scan
```

Docker may include the scanner itself in the running container list. If it
does, the scanner reports its own socket mount as a High finding and exits 1.
Run the binary directly for a scan without that extra container. Both methods
require access to the Docker socket.

## Example

A three-container fixture with an exposed database, a privileged service,
and a service without a restart policy scores 62/100 (D). The first fix
is to limit access to the database. If only local clients need it, bind
the port to loopback. Containers on the same Docker network can use the
service name without a host port.

## What it checks

- Ports bound to all interfaces over IPv4 or IPv6.
- Database ports exposed beyond loopback, based on known image names and
  target ports. A published port alone does not prove internet access.
- Privileged mode, high-risk added capabilities, host networking, and
  Docker socket bind mounts.
- Missing restart policies on services identified by Compose metadata
  or a health check. Compose one-off jobs are excluded.

## Scoring and exit codes

Start at 100. A Critical finding deducts 20 points, High deducts 12, and
Medium deducts 6. Exposure deductions are capped at 70 and restart policy
deductions at 30. The same database mapping produces one finding, including
when published on both IPv4 and IPv6. Grades start at 90 for A, 80 for B,
70 for C, and 60 for D. Below 60 is F.

| Exit code | Meaning |
| --- | --- |
| 0 | No High or Critical findings. Medium findings are still shown. |
| 1 | At least one High or Critical finding. |
| 2 | Usage, connection, inspection, or output error. |

An empty stack exits 0 without a score. An incomplete scan exits 2 without
a partial score. A score of 100 only covers the checks listed above.

## Security notes

Access to the Docker socket can grant host-level control, even with a
read-only mount. Only run trusted builds. StackCheck uses local Docker API
reads and does not query registries or send telemetry. Reports omit raw
environment values and full inspection payloads.

Found a security problem in StackCheck itself? Please report it privately.
See [SECURITY.md](SECURITY.md).

## Development

Run `go test ./...` for unit tests and the local Docker API fixture. Run
`go vet ./...` for static checks. The optional `scripts/smoke.sh` test
starts a temporary container on a disposable Linux Docker runner. It is
intended for CI, since other containers may affect the scan result.

## Contributing

Bug reports, new checks, and ideas are welcome. See
[CONTRIBUTING.md](CONTRIBUTING.md) for how to contribute, and
[Discussions](https://github.com/BenjaminMitchell-D0FB/stackcheck/discussions)
for questions, scores, and setup talk.

## License

StackCheck is licensed under the [Apache License 2.0](LICENSE).
