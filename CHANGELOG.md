# Changelog

## Unreleased

- Added the indoor and outdoor mode timelines and seven summary panels. Reimport the dashboard JSON to update an existing Grafana installation.
- Updated Go to 1.27.5 and golang.org/x/net to v0.64.0.
- Added Docker Hub publishing for successful main builds on Linux AMD64 and ARM64.

- Read-only Daikin One/Skyport collection with managed authentication and static-token support.
- OpenTelemetry metrics export over OTLP and optional Prometheus `/metrics` endpoint.
- HVAC temperatures, humidity, demand, airflow, power, current faults, fault history, operating states, and collection health/freshness.
- Portable Grafana dashboard, example alert rules, synthetic fixtures, and schema inspection utility.
- Bounded API responses and retry budgets, HTTPS for remote Daikin endpoints, and authenticated redirect rejection.
- Linux AMD64/ARM64 container builds with a nonroot runtime, pinned dependencies, and CI acceptance checks.
