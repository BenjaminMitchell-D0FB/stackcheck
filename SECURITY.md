# Security Policy

StackCheck is a security tool. People run it against their own Docker stacks
and trust its report, so a security problem in StackCheck itself is treated
seriously and handled privately until a fix is available.

Thank you for taking the time to report responsibly.

## Supported versions

| Version | Supported |
| --- | --- |
| Latest release | Yes |
| Older releases | No |

Only the latest release of StackCheck receives security fixes. If you are
running an older version, please update to the latest release and check
whether the problem still exists before reporting it, unless the problem
itself prevents you from updating.

Before the first release, the `main` branch is the supported version.

## Reporting a vulnerability

Please report security vulnerabilities **privately** through GitHub:

1. Go to the **Security** tab of this repository.
2. Choose **Report a vulnerability**.
3. Describe the issue, the affected version, and how to reproduce it.

Private vulnerability reporting keeps the report visible only to you and the
maintainer until a fix is ready.

Do **not** open a public issue, discussion, or pull request for a security
vulnerability. Do not post exploit details, proof-of-concept code, passwords,
tokens, private keys, or private network addresses in public. A public report
tells everyone about the weakness before users have a fixed version to
install.

If you are not sure whether something is a security issue, report it
privately anyway. A private report that turns out to be an ordinary bug is
completely fine. A public report of a real vulnerability is the only outcome
this policy is trying to avoid.

## What counts as a security issue

Examples of reports that belong in private reporting:

- StackCheck executing code, commands, or configuration supplied by a
  container, image, label, or Compose file it inspects.
- StackCheck leaking secrets from a user's stack into its report, logs, or
  output files.
- StackCheck modifies files, changes container settings, or restarts or
  deletes resources without the user's authorization. StackCheck is
  read-only by design, so any unauthorized change is a security issue.
- A check that reports a dangerous configuration as safe, in a way an
  attacker could rely on.
- Vulnerabilities in StackCheck's own dependencies or release process,
  including its build and distribution pipeline.

Examples that are **not** security issues and belong in a normal issue or
discussion:

- A finding that is confusing, too strict, or a false positive.
- A dangerous configuration in your own stack that StackCheck correctly
  reported.
- Feature requests for new checks.
- Vulnerabilities in Docker itself or in the containers you run. Report those
  to their own projects.

## What to include in your report

The more of this you can provide, the faster the report can be confirmed and
fixed:

- The StackCheck version, or the commit if you built it from source.
- Your operating system and architecture.
- Your Docker version, and Docker Compose version if relevant.
- How you installed and ran StackCheck, including the exact command.
- Step-by-step instructions to reproduce the problem.
- A minimal example, such as a small Compose file, that triggers it.
- The impact you believe it has, and who would be affected.
- Any suggested fix, if you have one.

Before sending logs, reports, or configuration, remove passwords, tokens,
private keys, and private network addresses. If a secret is essential to
demonstrating the issue, say so in the report instead of pasting the real
value; a placeholder that shows the format is almost always enough.

## What happens after you report

1. **Acknowledgement.** You will receive a reply in the private report thread
   confirming that the report was received. StackCheck is maintained by one
   person, so this may take a few days.
2. **Investigation.** The report is reproduced and its impact is assessed.
   You may be asked follow-up questions in the same thread.
3. **Fix.** A fix is prepared privately. If the issue is confirmed, a
   security advisory is drafted in the same private thread.
4. **Release.** A new version containing the fix is published. The advisory
   is published with the release so users know to update.
5. **Credit.** GitHub automatically proposes your account for credit in the
   advisory. If you prefer not to be credited publicly, please say so in the
   private report thread.

Please give a reasonable amount of time for a fix to be released before
disclosing the issue publicly. If you plan to publish your research, mention
your timeline in the report so the fix and your disclosure can be
coordinated.

## Safe harbor

If you make a good-faith effort to follow this policy — testing only against
your own systems, avoiding harm to others, and reporting privately — your
research is welcome and will not be treated as an attack on this project.

Please do not test against systems you do not own, do not access or modify
other people's data, and do not use a vulnerability beyond what is needed to
demonstrate that it exists.

## Scope of this policy

This policy covers the StackCheck code in this repository and its official
releases. It does not cover Docker, Docker Compose, container images, or
other software StackCheck inspects; vulnerabilities in those should be
reported to their respective projects. If you are unsure where a report
belongs, send it privately here and it will be pointed in the right
direction.

## Questions

Questions about this policy, or about whether something should be reported
privately, can be asked in Discussions without including any vulnerability
details. When in doubt, report privately first and ask there.

Thank you for helping to keep StackCheck and its users safe.
