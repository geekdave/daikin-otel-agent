# Changelog

## Unreleased

- Read-only Daikin One/Skyport collection with managed authentication and static-token support.
- OpenTelemetry metrics export over OTLP and optional Prometheus `/metrics` endpoint.
- HVAC temperatures, humidity, demand, airflow, power, current faults, fault history, operating states, and collection health/freshness.
- Portable Grafana dashboard, example alert rules, synthetic fixtures, and schema inspection utility.
- Bounded API responses and retry budgets, HTTPS for remote Daikin endpoints, and authenticated redirect rejection.
- Linux AMD64/ARM64 container builds with a nonroot runtime, pinned dependencies, and CI acceptance checks.
