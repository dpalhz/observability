# Observability Guide

This project demonstrates end-to-end observability across two Go microservices (`todo_service` and `user_service`) using OpenTelemetry, Prometheus, Loki, Jaeger, and Grafana. The stack is defined in `docker-compose.yaml`.

## Architecture Overview

```mermaid
flowchart LR
    Client -->|HTTP| TodoService
    TodoService -->|HTTP| UserService
    TodoService -->|OTLP HTTP| OtelCollector
    UserService -->|OTLP HTTP| OtelCollector
    Prometheus -->|Scrape 8889| OtelCollector
    OtelCollector -->|OTLP Logs| Loki
    OtelCollector -->|OTLP Traces| Jaeger
    Grafana -->|Reads| Prometheus
    Grafana -->|Reads| Loki
    Grafana -.->|Links to| Jaeger
```

## Tracing

- Each service calls `util.InitTracer`, which configures the global OpenTelemetry tracer provider with the OTLP/HTTP exporter pointed at the collector (`OTEL_EXPORTER_OTLP_ENDPOINT`).
- Incoming requests are instrumented by `middleware.TracingMiddleware`, which wraps Gin using `otelgin`. This middleware creates spans for HTTP endpoints and propagates context downstream.
- Outgoing calls from the todo service to the user service use the custom `util.HTTPClient`, which wraps the transport with `otelhttp.NewTransport` so spans record external HTTP calls.
- The collector receives spans on OTLP ports 4317/4318 and forwards them to Jaeger (`otlp/jaeger`). You can explore traces in the Jaeger UI at `http://localhost:16686`.

## Metrics

- `util.InitMetrics` registers a periodic reader that pushes metrics to the collector via OTLP/HTTP.
- Gin requests are counted by the custom `middleware.MetricsMiddleware`, which increments an `http_responses_total` counter labelled with handler and status code. Runtime metrics are also enabled via `go.opentelemetry.io/contrib/instrumentation/runtime`.
- The collector exposes a Prometheus scrape endpoint on `:8889`; Prometheus scrapes it every 10 seconds as configured in `prometheus.yml`.
- Grafana has a pre-provisioned Prometheus datasource (see `grafana/provisioning/datasources/prometheus.yaml`) and dashboards under `grafana/provisioning/dashboards/`.

## Logging

- Both services initialize a structured Zap sugared logger via `util.InitZapSugaredLogger`. HTTP requests flow through `middleware.Logger`, which captures method, URI, status, latency, and client metadata.
- Docker JSON logs are tailed by the collector using the `filelog/docker` receiver. Parsed log lines are forwarded to Loki (`otlphttp/loki`).
- Grafana automatically provisions a Loki datasource (`grafana/provisioning/datasources/loki.yaml`). Use the "Services Logs" dashboard to explore log streams filtered by `service_name` or request attributes.
