# Security Policy

## Reporting a vulnerability

Please report security issues privately to **security@qeet.in**. Do not open a
public GitHub issue for vulnerabilities. We aim to acknowledge reports within two
business days.

## Handling credentials

- This is a **server-side** SDK. Never embed a Qeet Logs API key (`ql_…`) in
  browser, mobile, or other client-side code — the key grants tenant-wide write
  and/or read access.
- Load the key from the environment or a secrets manager; do not commit it.
- Prefer the narrowest scope for each key (`logs:ingest` for shippers,
  `logs:read` for dashboards, `logs:admin` only for management tasks).
- Rotate keys with `client.APIKeys` and revoke leaked keys immediately.

## Supported versions

Pre-1.0: the latest minor release receives security fixes. Pin a version and watch
releases.
