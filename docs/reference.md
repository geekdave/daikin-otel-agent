# Daikin OTel Agent reference

Run commands from the repository root. See the [quick start](../README.md#quick-start) for setup.

## Authentication and configuration

A nonempty `DAIKIN_AUTH_TOKEN` takes precedence over email/password or email/`DAIKIN_REFRESH_TOKEN`. Managed authentication refreshes expired/rejected tokens once; static tokens are never refreshed. Do not commit `.env`, raw device dumps, or credentials. Password whitespace is preserved.

Configuration:

| Variable | Default / meaning |
| --- | --- |
| `DAIKIN_BASE_URL`, `DAIKIN_DEVICE_ID` | Required |
| `DAIKIN_AUTH_BASE_URL` | Same as API base URL |
| `POLL_INTERVAL` | `3m`; minimum `2m` |
| `MAX_SNAPSHOT_AGE` | Twice poll interval; must be at least one interval |
| `DAIKIN_DISPLAY_UNITS` | `c`; accepts `f`/`fahrenheit` for console only |
| `DAIKIN_DEVICE_MODEL`, `DAIKIN_LOCATION` | Optional resource attributes; location defaults to `home` |
| `OTEL_EXPORTER_OTLP_PROTOCOL` | `grpc`; also `http`/`http/protobuf` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` (gRPC), `localhost:4318` (HTTP) |
| `PROMETHEUS_ADDR` | Disabled; e.g. `127.0.0.1:9091` exposes `/metrics` |

OTLP accepts host:port for local plaintext collectors or a full HTTP(S) URL, preserving any path. Daikin URLs require HTTPS (HTTP is allowed only on loopback for tests), without embedded credentials/query strings/fragments. Authenticated requests never follow redirects. Console flags: `-diagnostics`, `-show-old-faults`, `-show-settings`, `-version`.

## Telemetry semantics

The collector exports every 30 seconds and fetches every three minutes by default. Freshness means time since a successful **fetch**, not proof of the thermostat's physical measurement age. Failed polls preserve the last sample only until `MAX_SNAPSHOT_AGE`, then measurement gauges disappear. Health, last-success timestamp, and age remain available. `hvac.collection.healthy` becomes 0 immediately after a failed logical poll. Failed attempts and failed logical polls have separate counters.

`hvac.fault.active` and `hvac.fault.count` describe current component codes; unavailable components are not assumed healthy. `hvac.fault.status.known` indicates a reported active fault or at least one component with both critical/minor statuses available. `hvac.fault.history.*` describes stored historical events. The console's recent-history section is not an active-alarm indicator.

Actual outdoor RPM uses `ctOutdoorFanRPM`. Explicit outdoor coil/suction/discharge/liquid/defrost gauges have consistent Celsius units. The legacy outdoor-unit temperature alias retains its documented fallback; prefer explicit sensor names. IFC heat demand is furnace demand, not heat-pump demand.

New controller/outdoor demand, compressor runtime, electrical current, and pressure metrics ending in `.raw` deliberately retain API values with **no inferred physical units**. Capability flags describe supported features, not proof of an installed accessory. Auxiliary-alarm raw fields are not verified condensate-pump status. Unavailable sentinels are omitted; ambiguous legacy temperature code 255 is conservatively treated as unavailable pending protocol confirmation.

[Field catalog](fields.md) · [API research](../API_info.md) · [Acceptance criteria](acceptance.md) · [Changelog](../CHANGELOG.md) · [Security and privacy](../SECURITY.md) · [Contributing](../CONTRIBUTING.md)

Prometheus translates dots to underscores: `C` → `_C`, `%` → `_percent`, `W` → `_watts`, `min` → `_minutes`, `s` → `_seconds`; counters append `_total`. Tests verify dashboard metric names against real scrapes.

## Dashboards and alerts

Import `grafana/daikin-agent-dashboard.json` for a portable Daikin-only dashboard; choose a datasource and job/instance filters. Deploying the exporter does not update Grafana automatically.

The actual indoor-temperature line stays visible in off mode. Desired temperature is undefined while off and follows the heat/cool deadband in auto. PromQL tests cover heat, cool, emergency heat, auto inside/outside the deadband, off, and multiple instances.

`grafana/alerts.yml` contains example stale/missing telemetry rules for a Prometheus-compatible ruler. Install/configure them explicitly with your own notification routing; they do not install themselves.

## Diagnose without exposing values

```sh
go run ./cmd/daikin-inspect -input testdata/heat.json > schema.json
go run ./cmd/daikin-inspect -input testdata/cool.json -baseline schema.json
# Omit -input to fetch once using environment credentials.
```

The inspector prints field names/types, never raw values. Fixtures are synthetic and contain no serials, credentials, or user identities. Replay a fixture with `go run ./cmd/smoketest -input testdata/heat.json`. The API returns about 1,578 fields on the sampled system, including six schedule parts per day; many belong to unsupported equipment or history.

## Development and release

```sh
make acceptance          # fmt, vet, race tests, builds, module verification, vulnerabilities, fuzzing, PromQL
make build VERSION=dev
./dist/daikin-agent -version
```

Docker is required for PromQL tests. CI runs acceptance and both architecture builds, uses pinned action commits, and has read-only permissions. Dependabot groups telemetry upgrades and checks Go, Docker, and action updates weekly.

```sh
docker build \
  --build-arg VERSION=dev --build-arg REVISION="$(git rev-parse HEAD)" \
  --build-arg BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -t daikin-otel-agent:local .
```

Base images are digest-pinned and the runtime is nonroot/distroless. `compose.example.yml` shows configuration. The example Compose service builds `daikin-otel-agent:local` from source. Configure a collector reachable from the container and connect the service to its network before running `docker compose -f compose.example.yml up --build -d`. The default hostname `collector` is a placeholder for that existing collector. For automatic publication, create the public Docker Hub repository `geekdave/daikin-otel-agent` and save a Docker Hub read/write access token as the GitHub Actions repository secret `DOCKERHUB_TOKEN`. Push to `main` or run the CI workflow manually on `main`. Pull requests and release tags never publish. The publish job verifies that the commit tag is readable anonymously for both architectures.

### Indoor controller state codes

`hvac.ifc.operating.mode.code` uses 0 for unrecognized nonempty states, 1 for FAN HEAT, 2 for FAN, 3 for AUX HEAT, 4 for EMER HEAT, 5 for FAN COOL, and 6 for IDLE. Missing states are omitted. IDLE describes the indoor controller and can occur while the outdoor unit is defrosting or transitioning back to heating.

Dashboard state mappings should match the exporter version. Code 0 remains UNKNOWN; missing values are omitted.

## Privacy and support

This is an independent project, unaffiliated with Daikin. Skyport behavior is based on observed API responses and may change; see the field catalog for unverified units. The collector reads device data and authenticates, but does not change thermostat settings. API research may describe write operations; the collector does not use them. Licensed under [Apache-2.0](../LICENSE).

Telemetry includes `device.id`, optional device model, location, temperatures, settings, schedules, and away state. These can identify a household or reveal occupancy. Only export to collectors you trust. `/metrics` has no authentication or TLS; bind to loopback or a protected network and never expose it directly to the internet. Bare OTLP host:port endpoints use plaintext; use an `https://` endpoint for transport across untrusted networks.

Do not post raw API responses, `.env` files, shell history, logs, or unreviewed dashboard screenshots in issues. Use the schema inspector and synthetic fixtures, and review even schema field names before sharing.
