# Sample Observability Stack

This repository demonstrates a fully‑functional observability stack built
around Grafana Alloy, Grafana Mimir, Grafana Loki, Grafana Tempo and
Grafana.  It includes a simple Go application that emits metrics,
logs and traces.  Alloy scrapes and forwards these signals to the
appropriate backends.  Once running, you can explore the signals in
Grafana.

## Components

* **sample‑go‑app** – A small HTTP server written in Go.  Every
  request increments a Prometheus counter, records a random gauge value,
  logs a message, and generates a trace span.  Metrics are exposed
  under `/metrics` and traces are exported via OTLP.
* **Grafana Alloy** – A telemetry collector that scrapes Prometheus
  metrics from the app, tails its log file, accepts OTLP traces, and
  forwards everything to the appropriate storage backend.
* **Grafana Mimir** – A highly scalable Prometheus‑compatible time
  series store used here for metrics and span‑metrics.
* **Grafana Loki** – Stores logs forwarded by Alloy.
* **Grafana Tempo** – Stores traces forwarded by Alloy.
* **Grafana** – Provides dashboards to explore metrics, logs and
  traces.  Data sources are pre‑provisioned on startup.

## Running the stack

Ensure you have Docker and docker-compose installed.  From the
`observability-stack` directory run:

```bash
make up
```

This will build the Go application, start all services, and mount
volumes for persistent data.  Once the containers are up, visit
<http://localhost:3000> in your browser.  Log in with `admin` / `admin`.

* Navigate to **Explore** to query metrics from the `Mimir` data source.
* Use **Explore** with the `Loki` data source to view the application logs.
* Use **Trace** view with the `Tempo` data source to explore traces.

The Alloy UI is available at <http://localhost:12345> if you wish to
inspect Alloy’s own metrics and configuration.

Useful Make targets:

```bash
make help      # Show available commands
make config    # Validate the Docker Compose configuration
make test      # Run the Go app checks
make logs      # Follow container logs
make down      # Stop the stack
make clean     # Stop the stack and remove volumes
make urls      # Print local service URLs
```

## Notes

This configuration is intended for demo purposes.  It runs all
components in single‑binary mode using local filesystem storage and
disables authentication.  For production deployments you should use
remote object storage, enable authentication, and consider clustering.
