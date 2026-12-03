# Security policy

## Reporting a vulnerability

Please do not open a public issue for a security problem. Use GitHub's private reporting: open the **Security** tab of this repository and choose **Report a vulnerability**.

Include the version, what you did and what you saw. We will reply within 7 days.

## Scope

midad-doctor reads files from the directory you give it and prints a report. It makes no network calls. Reports about a path that makes it read outside the given directory, crash on crafted files, or leak file contents are in scope.

Findings that the tool misses or reports wrongly are bugs, not vulnerabilities: please open a normal issue.
