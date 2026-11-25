# Security Policy

## Supported Versions

Security fixes are released for the latest minor version of the SDK. Please upgrade to the most recent release before reporting an issue.

## Reporting a Vulnerability

**Do not report security vulnerabilities in public issues, pull requests or discussions.**

Send a private report to **security@webull.com** with:

- A description of the vulnerability and its impact
- Steps to reproduce, or a proof of concept
- The affected SDK version, Go version and Webull region
- Any suggested fix, if you have one

Please do not include real app keys, app secrets, access tokens or account data in the report. Redact them first.

## What to Expect

- We acknowledge receipt of your report.
- We investigate, keep you informed of progress, and agree on a disclosure timeline with you.
- Once a fix is released, we credit the reporter in the release notes unless you ask to stay anonymous.

## Scope

In scope: the code in this repository, including request signing, 2FA token handling, and the HTTP, gRPC, SSE and MQTT clients.

Out of scope: vulnerabilities in the Webull OpenAPI service itself (report these to Webull through the same address), and vulnerabilities in third-party dependencies that do not affect this SDK.

## Handling Credentials

- Never commit app keys, app secrets or the 2FA token file (`conf/token.txt`). The default `.gitignore` already excludes them.
- `WithIgnoreSSL` disables TLS certificate verification. Use it only in local testing.
