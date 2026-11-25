# Security and privacy

Security fixes target the current main branch. Upgrade to a release containing the fix rather than relying on maintenance of older tags.

## Reporting a vulnerability

Use GitHub's private vulnerability reporting at https://github.com/geekdave/daikin-otel-agent/security/advisories/new if enabled. If unavailable, open an issue asking the maintainer to establish a private reporting channel, with no exploit details or sensitive attachments. Do not post credentials or household data in a public issue.

Describe the affected revision, impact, and reproduction using synthetic credentials and data. There is no guaranteed response time.

## Trust boundaries

- The collector authenticates and reads Skyport device data. It does not change thermostat settings. Account credentials may grant broader rights than the collector uses; treat passwords and refresh/access tokens as sensitive.
- Remote Daikin endpoints require HTTPS. HTTP is allowed on loopback for local test servers. Authenticated requests reject all redirects to avoid replaying passwords, refresh tokens, or bearer tokens to another endpoint.
- API error bodies are omitted. Device IDs are omitted from startup messages and request URLs from HTTP transport errors. Console output still contains household operating data; review it before sharing.
- OTLP exports include device ID, location, and optional device model as resource attributes. Metrics include settings, schedule and away-state signals that can reveal occupancy. Restrict access and retention at the collector/backend.
- `/metrics` has no authentication or TLS. Use loopback or a trusted private network, or an authenticated TLS proxy. OTLP host:port and `http://` endpoints are plaintext; use `https://` over untrusted networks.
- Raw device dumps can include serials, network identifiers and household data. Keep them in ignored `local/` storage. Use synthetic fixtures and the schema inspector for reports; field names also need review.
- Store `.env` with mode 600, avoid credentials in shell command history, and restrict host/container access. Environment variables remain visible to sufficiently privileged processes and Docker administrators.
