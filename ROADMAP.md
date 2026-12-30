# StackCheck roadmap

StackCheck aims to give a Docker stack owner a useful answer to one question
after running `stackcheck scan`: **What should I fix first, and why?**

The [README](README.md) describes the intended experience. This roadmap sets
out five planned milestones. Each row in a checks table is a separate issue
to track within its milestone. Version numbers are targets, with no fixed dates.

## v0.1.0 — First public release

Develop and test the scanner internally until it can deliver the score and
ranked fixes shown in the README. Announce StackCheck once the full milestone
passes the checks below.

Build the Go CLI with the Docker SDK. Inspect running containers through the
local Docker Engine API. Each finding should identify the affected container,
show the evidence, explain the risk, and suggest a fix that preserves intended
access. Give each check a stable ID.

| Check | Report when | Healthy counterpart |
| --- | --- | --- |
| Published ports | A port binds to all interfaces over IPv4 or IPv6. | A loopback-only binding clears the all-interfaces finding. |
| Database exposure | A published port and service metadata indicate a database exposed beyond loopback. | An unrelated service using the same host port gets no database warning. |
| Privileged mode | A container runs with privileged mode enabled. | A container with only the devices it needs passes. |
| Docker socket mounts | A container mounts the Docker socket, including with `:ro`. | An unrelated socket mount passes. |
| Host networking | A container shares the host network namespace. | A container on a bridge network passes. |
| Linux capabilities | A container explicitly adds a high-risk capability such as `SYS_ADMIN`. | The default capability set passes. |
| Restart policies | A long-running service lacks a restart policy. | A service using `unless-stopped` passes. A one-off job gets no warning. |

**Scoring and output.** Show a score out of 100, a grade, and the highest
priority fixes in the terminal. Document severity weights, category caps,
and grade boundaries. Group related findings so one database binding does
not get penalized twice. Explain the scope of the checks behind the score.

**Exit codes.** Use `0` for a completed scan with no findings at or above the
default threshold, `1` for findings at or above it, and `2` for an execution
error. Start with High as the proposed threshold. Show lower-severity findings
even when the exit code is `0`.

**Distribution.** Build the multi-architecture Docker image as soon as the
CLI runs. Publish the image, Linux amd64 and arm64 binaries, and checksums
together. Test the arm64 build on a 64-bit Raspberry Pi.

**Ready when:** the README example produces all three findings in priority
order. Applying the fixes clears them and improves the score. Identical
input yields the same score and order. A clean stack exits `0`, a stack with
a High finding exits `1`, and an inaccessible Docker socket exits `2`.
An empty stack is reported explicitly without a score. Both binaries and
both image variants pass the same scan tests.

## v0.2.0 — Reliability and image references

| Check | Report when | Healthy counterpart |
| --- | --- | --- |
| Health checks | A service has a missing, disabled, or failing health check. Explain which state was observed. | A healthy check inherited from the image passes. |
| Repeated restarts | Restart history indicates recurring failures. Show the observed count and state. | A single historical restart does not trigger a loop warning. |
| Out-of-memory kills | Docker records an OOM kill. Include the memory limit when available. | Exit code 137 alone does not trigger an OOM finding. |
| Mutable image references | A container uses a tag such as `latest` without a digest. | A digest-pinned reference passes. |

**Ready when:** each risky fixture triggers its expected finding and its
healthy counterpart passes. The report distinguishes observed restarts from
a confirmed restart loop. A mutable tag alone never implies an outdated image.

## v0.3.0 — Reports and configuration

- Add `--json` with a versioned schema. Keep diagnostics on stderr.
- Load `stackcheck.yaml` with `--config`. Allow users to adjust the severity
  threshold while preserving the three exit codes.
- Require a reason for each ignored finding. Keep ignored findings visible
  and document how they affect scoring and exit codes.
- Add a self-contained HTML report with `--html`. Escape untrusted content
  and keep the report usable offline.

**Ready when:** terminal, JSON, and HTML reports agree on findings and scores.
A script can parse stdout and distinguish a threshold violation from invalid
configuration. Ignoring a finding on one container leaves it active on another.
A label containing HTML appears as plain text in the browser.

## v0.4.0 — Storage and host health

| Check | Report when | Healthy counterpart |
| --- | --- | --- |
| Persistent data | A volume or bind mount holds data that may need a backup. | Unknown backup status is visible and costs no points. |
| Docker disk use | Disk usage is available. Break it down by resource type and identify dangling images and unused volumes. | An attached volume is never called unused. Detached data is never assumed safe to delete. |
| Stopped containers | A container has stopped. Show its last state and exit status. | A completed one-off job is not flagged as a failed service. |
| Local image freshness | A running container uses an older image ID than the one currently associated with its local tag. | An old image that still matches its local tag is not called superseded. |
| Log growth | Comparable observations show an increase in log size. Include the interval and size change. | A single observation, log rotation, or missing metadata cannot establish growth. |

**Ready when:** disk totals match the test daemon, and the report distinguishes
a large log from a growing log. It explains skipped checks, including unsupported
logging drivers. Missing evidence alone never lowers the score.

## v1.0.0 — Stable release

Validate a release candidate before publishing the stable version. Treat this
as a release check within the milestone.

- Document the supported Docker versions, permissions, CLI, JSON schema,
  configuration, scoring, known limitations, and upgrade path.
- Sign the binaries and container image. Publish verification instructions
  and test them against the release candidate.
- Verify required CI and CodeQL checks on `main`. Rehearse the release
  process with a draft release and test the README examples on both platforms.

**Ready when:** a user can verify the signatures, install StackCheck, and
run the documented scan on Linux amd64 or arm64. Verification rejects a
modified binary and an image with the wrong digest. The published examples
match the tested release.

## Checks before every release

- Test each new check against a risky configuration and a healthy counterpart.
  Keep earlier checks covered by regression tests.
- Run CI on pull requests. Enable CodeQL after the first source code lands.
  Require the relevant checks on `main` once the first runs succeed.
- Publish a changelog, an example, and tested artifacts for each public release.
  Use patch releases for fixes between milestones.
- Verify the release build and update the installation instructions to reflect
  the features available in that version.

## Constraints for every milestone

- **Read-only Docker access.** Never change, restart, or delete Docker
  resources. Write reports only when requested. A read-only socket mount
  does not restrict which Docker API operations a client can call.
- **Local by default.** No telemetry or external lookups. A local image
  comparison cannot establish whether a registry has a newer release.
  StackCheck will not query remote registries in v1.0. Any future registry
  update check must be explicitly enabled by the user.
- **Protect sensitive data.** Never print raw environment values, credentials,
  or full inspection payloads. Test redaction in reports and error output.
- **Report what is known.** A published port is evidence of a binding, not
  proof of internet reachability. Explain the observed configuration and
  the conditions that make it risky.

## Help shape the next milestone

Share an example in [Discussions](https://github.com/BenjaminMitchell-D0FB/stackcheck/discussions)
of a problem you would want StackCheck to catch. Include the expected finding
and a healthy configuration that should pass. Remove sensitive details first.
Report vulnerabilities in StackCheck privately using the [security policy](SECURITY.md).
