# Daikin OTel Agent

[![CI](https://github.com/geekdave/daikin-otel-agent/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/geekdave/daikin-otel-agent/actions/workflows/ci.yml) [![Go 1.27.5+](https://img.shields.io/badge/Go-1.27.5%2B-007D9C?logo=go&logoColor=white)](go.mod) [![Linux AMD64 and ARM64](https://img.shields.io/badge/Linux-amd64%20%7C%20arm64-2463A6?logo=docker&logoColor=white)](#docker-compose) [![License Apache 2.0](https://img.shields.io/badge/License-Apache_2.0-357A43)](LICENSE)

**See what your heating and cooling system did while you weren't looking.**

Daikin OTel Agent turns readings from your Daikin One thermostat and connected equipment into a history you can explore in Grafana. When the house feels cold at breakfast, you can rewind to midnight and see which heat source ran, how much power the outdoor unit drew and when the blower slowed down.

The agent runs on your own computer or server. It reads data from Daikin's Skyport cloud and sends it to your monitoring system using OpenTelemetry. **It's read-only.** Your thermostat stays in control.

[Dashboard tour](#dashboard-tour) · [How it works](#how-it-works) · [Quick start](#quick-start) · [Docker](#docker-hub) · [Troubleshooting](#troubleshooting) · [Testing](#testing) · [Contributing](#contributing)

## Dashboard tour

### Your thermostat says “Heating.” Was it the heat pump or the gas furnace?

![Indoor controller switches from heat pump to gas around 07:30 and back to heat pump around 18:30](docs/panels/heating.png)

On this dual-fuel system, the heat pump ran overnight. Gas took over around **7:30 am** and handled most of the day. By **6:30 pm**, the heat pump was back. Check the thermostat before 7 am and again at bedtime and you could miss the whole switch.

**Now check the outdoor unit for the same day.**

![Outdoor unit reports STOP across the daytime gas heating period](docs/panels/outdoor.png)

Line up the clocks. That long **STOP** overlaps the gas heating blocks above. Looking at the outdoor unit alone, you could easily mistake a series of furnace and fan cycles for eleven hours without heat.

> The [included dashboard](grafana/daikin-agent-dashboard.json) pairs the **IFC Operating Mode Timeline** (indoor controller) with the **Outdoor Mode Timeline**. These examples show a dual-fuel home. “Gas Heating” is the dashboard label for auxiliary heat, which can use a different fuel on your system. Colors may vary between versions.

### Why did the vents go quiet?

![Outdoor unit switches from heating to defrost around 23:49 and resumes heating near 23:55](docs/panels/defrost.png)

On another night, the outdoor unit spent about six minutes in **defrost**. Zoom in on 11:50 pm and you can follow the same event indoors.

![Blower airflow falls from about 950 cubic feet per minute to zero and returns](docs/panels/airflow.png)

Airflow dropped from roughly **950 cubic feet per minute to zero** for a few minutes. Did the whole system shut down?

![Outdoor power dips to about 690 watts then peaks near 930 watts](docs/panels/power.png)

The outdoor unit kept drawing power. It dipped to about **690 W**, climbed to **930 W**, then settled near **760 W** after midnight. That's the part you couldn't hear from the vent.

### How much work went into holding 66°F?

![Indoor temperature stays close to the 66°F target through December 11–14](docs/panels/comfort.png)

Look at December 11–14. The room stayed within about a degree of the blue target line. Now look at the same days outside.

![Outdoor power rises from a baseline near 800 watts to sustained stretches above 2 kilowatts with peaks approaching 5 kilowatts](docs/panels/week.png)

The outdoor unit went from long stretches around **800 W** to hours above **2 kW**, with brief peaks near **5 kW**. You can pick out the busiest days even when the house felt much the same. This chart shows power at each reading. For energy use in kWh, you'd also need to account for how long each level lasted.

## How it works

| Step | What happens |
| --- | --- |
| **Read** | Every three minutes, the agent asks Skyport for a snapshot of one device. Available readings depend on your equipment. |
| **Export** | Every 30 seconds, the agent sends the latest readings to an OpenTelemetry Collector. You can also enable a [Prometheus scrape endpoint](docs/reference.md#authentication-and-configuration). |
| **Store** | The collector forwards metrics to your Prometheus-compatible database. This is where your history lives. |
| **Explore** | Grafana queries that history so you can compare comfort, equipment activity and power over the same time window. |

History starts when you begin collecting. Several points on a chart can come from the same Skyport snapshot, and a short event between polls can go unseen.

## Quick start

**Want to try it without an account?** With Go 1.27.5 or newer, run this from the repository root to print a simulated heating snapshot in your terminal.

```sh
go run ./cmd/smoketest -input testdata/heat.json
```

### Set up live monitoring

You'll need a Daikin One account, your thermostat's device ID and a working metrics pipeline. The steps below assume an OpenTelemetry Collector accepting OTLP over gRPC and forwarding metrics to a Prometheus data source you can query in Grafana.

```sh
git clone https://github.com/geekdave/daikin-otel-agent.git
cd daikin-otel-agent
cp -n .env.example .env
chmod 600 .env
```

Open `.env` in your editor. Keep the quotes and replace these values.

| Setting | What to enter |
| --- | --- |
| `DAIKIN_EMAIL` and `DAIKIN_PASSWORD` | Your Daikin One Home app login. [Token options](docs/reference.md#authentication-and-configuration) are also available. |
| `DAIKIN_DEVICE_ID` | The `id` of your thermostat in the Skyport [devices response](API_info.md#L48-L59). The location has a separate ID. |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | The address of your collector as seen by the agent. See the Docker examples below. |

Keep `.env` private. Use an HTTPS endpoint when sending metrics across an untrusted network.

Choose **one** way to run the agent, then [open Grafana](#open-grafana).

### Docker Hub

After the tests and both architecture builds pass on `main`, GitHub Actions publishes [geekdave/daikin-otel-agent](https://hub.docker.com/r/geekdave/daikin-otel-agent) for Linux AMD64 and ARM64. The `main` and `latest` tags track the most recent successful publish. Pin `sha-<full-commit-hash>` for a specific build.

To check the published version without connecting to your thermostat, run

```sh
docker run --rm --pull=always geekdave/daikin-otel-agent:latest -version
```

To use the published image with the Compose setup below, replace `image: daikin-otel-agent:local` with `image: geekdave/daikin-otel-agent:latest`, remove `build: .` and use `up --pull always -d` in place of `up --build -d`.

### Docker Compose

With Docker and Compose v2 installed, you can build and run the agent without installing Go. The [Compose example](compose.example.yml) builds a local Linux image for AMD64 or ARM64. It starts only the agent.

**First, set the collector address in `.env`.** Inside the container, `localhost` points back to the agent.

| Where your collector runs | Example value for `OTEL_EXPORTER_OTLP_ENDPOINT` |
| --- | --- |
| On your Mac or Windows host with [Docker Desktop](https://docs.docker.com/desktop/features/networking/) | `host.docker.internal:4317` |
| In a service named `collector` on the same Docker network | `collector:4317` |
| On another machine on your trusted home network | `192.168.1.50:4317` (replace with its address) |

The collector must accept connections from the container. If it runs in another Compose project, connect both services to a shared network before using its service name.

```sh
docker compose -f compose.example.yml up --build -d
docker compose -f compose.example.yml logs -f daikin-agent
```

Press **Ctrl+C** to leave the logs. The agent keeps running in the background. After editing `.env`, run the first command again. To stop and remove the container, run

```sh
docker compose -f compose.example.yml down
```

The example pins gRPC, a three-minute poll interval and a six-minute freshness limit. Change those settings in the Compose file if you need different values.

### Go

Use Go 1.27.5 or newer. If the collector runs on this computer, keep the default `localhost:4317`. Only source an `.env` file you trust.

```sh
(
  set -a
  . ./.env
  go run ./cmd/daikin-agent
)
```

Leave the terminal open while collecting. Press **Ctrl+C** to stop.

### Open Grafana

1. Go to **Dashboards → New → Import** and upload [daikin-agent-dashboard.json](grafana/daikin-agent-dashboard.json) from your checkout.
2. Choose your Prometheus data source. Leave **job** and **instance** set to **All** initially.
3. Check **Collection health**. A healthy reading of **1** means the latest poll succeeded. After a few polls, compare **Indoor temperature** with **Outdoor power** over the last hour.

## Troubleshooting

| What you see | What to check |
| --- | --- |
| Empty dashboard | Query `hvac_collection_healthy` in Grafana Explore. If you see data, check the dashboard filters. Otherwise check the agent logs, collector address and forwarding configuration. |
| Collection health is **0** | The last poll failed. Check Skyport connectivity, the device ID and credentials. A nonempty `DAIKIN_AUTH_TOKEN` overrides your password. |
| Charts freeze, then disappear | After a failed poll, the agent keeps the last readings for up to six minutes by default. Check **Snapshot age** for time since the last successful fetch. |
| Some panels never show data | Check the [field catalog](docs/fields.md). Different equipment reports different sensors and operating modes. |

For more detail, see the [configuration and diagnostics reference](docs/reference.md) and [example alerts](grafana/alerts.yml).

## Testing

Run these commands from the repository root with Go 1.27.5 or newer. The tests use synthetic data, so you can run them without a Daikin account or Grafana.

| Command | What it checks |
| --- | --- |
| `go test ./...` | Runs the Go tests, including a check that the agent exports every metric the dashboard queries. |
| `make check` | Checks formatting, runs `go vet`, tests with race detection and coverage, and verifies Go modules. |
| `make promql` | Tests dashboard queries and alert rules against simulated readings. Requires Docker. |
| `make acceptance` | Runs all of the above, builds the binaries, scans for known vulnerabilities and fuzzes the parser and normalizer. Requires Docker. |

**Working on the dashboard?** Run `go test ./internal/telemetry -run Dashboard` to check both mode timelines and metric names, then `make promql` to check how queries behave across heating, cooling and off modes.

The [CI badge](https://github.com/geekdave/daikin-otel-agent/actions/workflows/ci.yml) tracks the full workflow on `main`, including Linux builds for AMD64 and ARM64.

## Privacy and security

Device IDs, schedules and away status can reveal household routines. Send data only to systems you trust. Keep the optional `/metrics` endpoint private because it has no built-in authentication or TLS.

See the [security policy](SECURITY.md) for private reporting and guidance on sharing diagnostics.

## Contributing

Seeing a mode or sensor the agent doesn't recognize? [Open an issue](https://github.com/geekdave/daikin-otel-agent/issues) describing what you expected and what you saw. Leave out credentials, device IDs, raw responses and household screenshots.

[Contribution guide](CONTRIBUTING.md) · [Schema inspector](docs/reference.md#diagnose-without-exposing-values) · [Changelog](CHANGELOG.md)

## License

[Apache License 2.0](LICENSE). This independent project is unaffiliated with Daikin. Skyport behavior may change.
