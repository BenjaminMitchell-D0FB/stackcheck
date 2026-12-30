# StackCheck

**One command. A health and security report for your Docker stack.**

StackCheck audits your running Docker containers and gives you:

- A score out of 100 for your stack
- Plain-English findings, ordered so the most important fixes come first
- The exact fix for each finding, not just a warning

StackCheck is **read-only**. It looks at your stack and reports what it finds.
It never changes, restarts, or deletes anything on your host.

## Example

```text
$ stackcheck scan

StackCheck report — 14 containers

Score: 62/100 (D)

Top fixes
1. [CRITICAL] postgres publishes port 5432 on all interfaces (0.0.0.0).
   Anyone on your network can try to connect to your database.
   Fix: bind it to localhost in your Compose file:
     ports:
       - "127.0.0.1:5432:5432"

2. [HIGH] homeassistant runs privileged.
   A privileged container has almost the same access as root on the host.
   Fix: remove `privileged: true` and grant only the devices it needs.

3. [MEDIUM] 5 containers have no restart policy.
   They will not come back after a reboot or a crash.
   Fix: add `restart: unless-stopped` to each service.
```

## What it checks

| Area | Examples |
| --- | --- |
| **Exposure** | Ports published on all interfaces, privileged containers, Docker socket mounts, host networking, dangerous capabilities |
| **Reliability** | Missing restart policies, missing healthchecks, restart loops, out-of-memory kills, log growth |
| **Freshness** | Old images, unpinned `:latest` tags, containers running stale builds |
| **Data safety** | Volumes and bind mounts, exposed database ports, data with no backup |
| **Host health** | Docker disk usage, dangling images and volumes, stopped containers |

Every finding explains the problem in plain English and gives the exact fix,
ideally a copy-pasteable Compose change. No Docker expertise required to
understand the report.

## Install

### Docker

```bash
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock:ro \
  ghcr.io/benjaminmitchell-d0fb/stackcheck scan
```

### Binary

Download the binary for your platform from the
[latest release](https://github.com/BenjaminMitchell-D0FB/stackcheck/releases),
then run it directly on the host:

```bash
./stackcheck scan
```

Binaries are published for Linux on amd64 and arm64, including Raspberry Pi.

## Usage

```bash
stackcheck scan                 # audit the local Docker stack
stackcheck scan --html          # also write an HTML report
stackcheck scan --json          # machine-readable JSON output
stackcheck scan --config stackcheck.yaml
```

Exit codes make StackCheck usable in scripts and CI: `0` when no finding is
above the configured severity threshold, non-zero otherwise.

## Configuration

Optional. Create `stackcheck.yaml` next to your Compose file to ignore a
finding you have already accepted, or to adjust thresholds:

```yaml
ignore:
  - check: exposed-port
    container: postgres
    reason: "Reachable only from the home LAN, password authentication on."
```

Every ignore requires a written reason. An ignored finding is listed in the
report as ignored, with its reason, instead of disappearing silently.

## How scoring works

The score starts at 100. Each finding deducts points by severity, with a cap
per category so one bad area cannot hide everything else. The report shows
the grade and the top fixes first, so you always know what to do next.

## Security notes

StackCheck only reads from the Docker API and never modifies your stack.
However, access to the Docker socket is effectively root access to the host,
even when mounted read-only. That is true for every tool that uses the
socket, and StackCheck will not pretend otherwise.

If that matters in your setup, run the binary directly on the host instead of
in a container, or put a socket proxy in front of the Docker socket that only
allows read requests.

StackCheck has no accounts, no telemetry, and no network calls of its own. Your
report stays on your machine.

Found a security problem in StackCheck itself? Please report it privately.
See [SECURITY.md](SECURITY.md).

## Why StackCheck

Existing tools answer different questions. Docker Bench for Security checks a
host against the CIS benchmark with over a hundred tests, which is thorough
but noisy for a home setup. Image scanners check the contents of an image,
not how your running stack is exposed. Vulnerability scanners check for known
CVEs, not for a database port published to the whole network.

StackCheck checks the whole running stack the way its owner would want to
know about it: what is exposed, what will break, what is stale, and what to
fix first.

## Contributing

Bug reports, new checks, and ideas are welcome. See
[CONTRIBUTING.md](CONTRIBUTING.md) for how to contribute, and
[Discussions](https://github.com/BenjaminMitchell-D0FB/stackcheck/discussions)
for questions, scores, and setup talk.

## License

StackCheck is licensed under the [Apache License 2.0](LICENSE).
