# Security policy

## Supported versions

While `openrct2-cli` is pre-1.0, security fixes apply only to the latest minor release and `main`. Earlier `0.x`
releases do not receive backports:

| Version | Supported |
| :--- | :--- |
| Latest `0.x` release | Yes |
| `main` branch | Yes |
| Earlier `0.x` releases | No |

## Reporting a vulnerability

Report suspected security vulnerabilities privately rather than opening public GitHub issues or discussions. Submit a
report through
[GitHub Private Vulnerability Reporting](https://github.com/lock14/openrct2-cli/security/advisories/new).

### Helpful details

Include any of the following details that help reproduce and triage the issue:

- Affected subsystem and a brief description of the problem.
- Minimal CLI command sequence or steps to reproduce.
- Expected impact such as unintended file deletion, path traversal, or arbitrary code execution.

### Response expectations

Reports are reviewed on a best-effort basis with no fixed response SLA. Confirmed fixes land on `main` and ship in the
next release.
