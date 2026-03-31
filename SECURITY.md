# Security Policy

## Supported Scope

This project is currently maintained as a self-hosted integration and is in the
early public release stage. Security fixes are handled on a best-effort basis.

Please report:

- credential leaks
- accidental publication of private data
- vulnerabilities that could expose TickTick or Exchange credentials
- vulnerabilities that could lead to unauthorized calendar mutation

## Reporting A Vulnerability

Do not open a public issue for sensitive security reports.

Use the repository hosting platform's private vulnerability reporting feature once it is enabled for the public repository. If private reporting is not available yet, contact the maintainer through the private email address published on the repository profile.

Please include:

- a short description of the issue
- affected version or commit
- reproduction steps or proof of concept
- impact assessment

You should receive an acknowledgement within 5 business days.

## Secret Handling Expectations

- Never commit real access tokens, passwords, or local `.env` files.
- Never include local SQLite databases, logs, or exported personal calendar data in pull requests.
- If you accidentally expose a secret, rotate it first and include that fact in the report.
