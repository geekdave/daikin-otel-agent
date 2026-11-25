# Release acceptance criteria

Local gates must pass before any live dashboard update, release publication, or deployment:

- `make check`: formatting, vet, race tests, module checksums; no tests silently skip required dashboard files.
- Regression fixtures: actual RPM, converted temperature fallback, unavailable 32-bit values, current versus historical faults, mode variants, and capability availability.
- HTTP/auth: remote Daikin endpoints require HTTPS; login/refresh/device redirects rejected; transport errors omit request URLs; malformed/error/trailing JSON rejected; response sizes bounded; error messages omit response bodies; static-token precedence; one managed 401 refresh; Retry-After cooldown honored across polls; permanent errors not retried.
- Telemetry: raw-to-Prometheus values correct; failed polls mark health; stale measurement gauges omitted while age/last-success remain.
- `make vulnerability`: no reachable advisories in the source with the supported build toolchain.
- `make fuzz`: bounded decoder and conversion fuzz smoke tests.
- `make promql`: off/heat/cool/emergency/auto deadband and per-instance expressions pass; stale/missing alert rules parse.
- Linux AMD64 and ARM64 build successfully; local ARM64 container starts with version/revision metadata and nonroot user.
- Inspector output includes only field names/types; fixtures contain no personal data.

Then validate CI, publish a GitHub release and a multi-architecture Docker image, verify registry manifests, apply the Grafana dashboard, and deploy the Daikin service only. Verify successful authentication/polls, no restarts/export errors, current faults/RPM/freshness in Grafana, and retain rollback configuration.

Unverified API scaling remains explicitly raw. No speculative pump-status, COP, runtime-hours, indoor-watts, or forced-defrost-active metrics are introduced. The bundled dashboard has no dependency on external room-sensor or energy exporters.
