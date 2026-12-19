# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in `inferenced`, please report it privately rather than opening a public issue:

- **GitHub Security Advisories:** Use the [Report a vulnerability](https://github.com/Fraser-Isbester/inferenced/security/advisories/new) form on this repository.
- **Email:** Contact `fraserisbester@gmail.com` with `[SECURITY] inferenced` in the subject line.

Please include a clear description of the issue, reproduction steps, and potential impact. You can expect an initial acknowledgment within 3 business days.

## Security Model Notes

- **Local binding by default:** Both `inferenced serve` (`127.0.0.1:8766`) and `inferenced ui` (`127.0.0.1:8788`) bind to localhost only. Do not expose them on untrusted network interfaces without authentication and TLS termination.
- **Credential handling:** API keys and authorization headers are redacted in logs and never stored in the SQLite ledger. Developer attribution uses a truncated SHA-256 hash (`sha256(credential)[:12]`) unless overridden in config.
- **Metadata scope:** Request metadata extraction is size-capped and excludes raw prompt text and file contents.
- **AWS Bedrock:** Bedrock requests are forwarded byte-for-byte without rewriting so SigV4 signatures remain intact.
