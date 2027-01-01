# Contributing to StackCheck

Thank you for your interest in StackCheck. Contributions of all sizes are
welcome: bug reports, new checks, fixes, documentation, and ideas.

## Before you start

- **Questions and ideas** belong in
  [Discussions](https://github.com/BenjaminMitchell-D0FB/stackcheck/discussions).
- **Bugs** belong in an issue, using the bug report template.
- **Security vulnerabilities** must be reported privately. See
  [SECURITY.md](SECURITY.md). Never open a public issue for one.
- For a large change, open an issue or discussion first so the direction can
  be agreed before you spend time on it.

## Project scope

StackCheck is a **read-only** health and security audit for a Docker stack. It
checks running containers and reports a score, plain-English findings, and the
exact fix for each finding.

StackCheck will never change, restart, or delete anything on the user's host.
It is not a monitoring tool and not a container manager. Contributions must
keep that scope.

## Making a change

1. Fork this repository.
2. Create a branch in your fork for your change.
3. Make the change, keeping it focused on one thing.
4. Add or update tests. Every check needs tests that prove it detects the
   problem and does not report false positives on a healthy setup.
5. Run the test suite and ensure everything passes.
6. Open a pull request against the `main` branch of this repository and fill
   in the pull request template.

You do not need write access to this repository to contribute. All changes go
through pull requests, including the maintainer's.

## Package responsibilities

- `cmd/stackcheck` owns the command line, scan timeout, and exit codes.
  Keep end-to-end tests here.
- `internal/docker` reads local Docker metadata. Keep the client and socket
  handling here, and return errors before reporting incomplete scans.
- `internal/audit` evaluates a snapshot, ranks findings, and computes the
  score. Add checks and their tests here. Keep Docker API calls out of checks.
- `internal/report` renders the audit result. New output formats should
  reuse the same findings and score.
- `internal/testfixture` holds shared sample stacks for tests only.

The command coordinates these packages. Reporting depends on audit results.
The audit and Docker packages can be tested independently. Keep tests alongside
the code they exercise.

## Writing a check

A good StackCheck check:

- Detects one clear problem.
- Explains the problem in plain English, without assuming the reader is a
  Docker expert.
- Gives the exact fix, ideally a copy-pasteable configuration change.
- Has a severity that matches the real risk.
- Avoids false positives. A wrong warning teaches users to ignore the report,
  so when in doubt, make the check narrower.

## Reporting problems with findings

If a finding is wrong, confusing, or too noisy on your setup, that is a bug in
StackCheck. Please open a bug report with the finding and your setup details,
with secrets removed.

## Use of artificial intelligence

Contributors may use artificial intelligence tools to assist with coding,
documentation, and testing. Any such use must be explicitly disclosed in the
pull request description, including which parts of the contribution were
generated or assisted by an artificial intelligence tool.

Disclosure does not reduce the contributor's responsibility. The contributor
must understand, review, and test all submitted code, and must be able to
explain it during review. Undisclosed artificial-intelligence-generated
content, and content the contributor cannot explain, will not be accepted.

## License

By contributing, you agree that your contributions will be licensed under the
Apache License 2.0, the same license as this project.
