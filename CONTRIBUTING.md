# Contributing

Use Go at the version in go.mod and Docker for PromQL/container checks. Start with an issue describing the observed behavior, without real credentials, device IDs, raw dumps, or home screenshots.

Keep changes focused and preserve the collector's read-only behavior. Prefer synthetic fixtures; document uncertain API units as raw rather than assigning speculative physical units. Add regression coverage for behavior changes, including authentication, freshness, unavailable values, and metric names used by dashboards.

Before opening a pull request:

```sh
make acceptance
```

`make acceptance` runs formatting, vet, race tests, module verification, builds, vulnerability checks, fuzz smoke tests, and PromQL tests.

Never commit `.env` variants, raw API dumps, private dashboards, keys, or local tooling configuration. Review staged changes before committing. Report security issues through [SECURITY.md](SECURITY.md).

Contributions are provided under the repository's Apache-2.0 license. Do not contribute data or material you lack permission to redistribute.
