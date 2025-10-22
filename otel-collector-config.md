# OpenTelemetry Collector Configuration

## Receivers

**otlp** - Receives telemetry data from instrumented applications using the OpenTelemetry Protocol.[1][3][5]

- **http: endpoint: 0.0.0.0:4318** - Listens for OTLP data over HTTP protocol. The `0.0.0.0` binding makes it accessible from any network interface within the Docker network.[3][1]
- **grpc: endpoint: 0.0.0.0:4317** - Listens for OTLP data over gRPC protocol. gRPC is generally more efficient for high-throughput scenarios.[1][3]

**filelog/docker** - Collects logs directly from Docker container log files.[5]

- **include: /var/lib/docker/containers/_/_-json.log** - Specifies the path pattern for Docker's JSON log files.[10]
- **include_file_path: true** - Adds the file path as metadata to each log entry for troubleshooting.[5]
- **operators** - Defines log processing steps executed sequentially:[5]
  - **json_parser** - Parses the Docker JSON log format and extracts the timestamp.[5]
  - **move** - Moves the actual log message from `attributes.log` to `body` for proper log structure.[5]
  - **json_parser** - Attempts to parse the log body as JSON to extract structured fields into attributes.[5]

**Reasoning:** Two receivers enable collecting telemetry via OTLP from applications and extracting logs directly from Docker's file system.[3][10][5]

## Processors

**batch: {}** - Groups telemetry data into batches before export. This reduces network overhead and improves export efficiency by sending multiple data points in a single request rather than individually. The empty configuration uses default batch settings (timeout and size limits).[1][3][5]

**Reasoning:** Batching is a recommended best practice for production deployments to optimize network usage and backend performance.[5]

## Exporters

**prometheus** - Exposes metrics in Prometheus format for scraping.[11][12]

- **endpoint: 0.0.0.0:8889** - Creates an HTTP server that Prometheus can scrape for metrics.[12][13][11]
- **namespace: otel** - Prefixes all metric names with `otel_` to avoid naming conflicts.[11]

**otlphttp/loki** - Sends logs to Loki using OTLP over HTTP.[14][5]

- **endpoint: http://loki:3100/otlp** - Loki's OTLP ingestion endpoint.[14]
- **tls: insecure: true** - Disables TLS verification, acceptable for local development but not production.[3][1]

**otlp/jaeger** - Sends traces to Jaeger using OTLP over gRPC.[3][5]

- **endpoint: jaeger:4317** - Jaeger's OTLP gRPC receiver endpoint.[3]
- **tls: insecure: true** - Disables TLS for local development.[1][3]

**Reasoning:** Each exporter targets a specific backend for its telemetry type - Prometheus for metrics, Loki for logs, Jaeger for traces.[1][5]

## Service

### Telemetry

**logs: level: debug** - Sets the collector's internal logging to debug mode for troubleshooting. This generates detailed logs about the collector's own operations.[15][1]

**Reasoning:** Debug logging helps diagnose configuration issues during development but should use `info` or `warn` in production.[15][1]

### Pipelines

Pipelines connect receivers, processors, and exporters to create data flow paths. Each pipeline handles one telemetry type (metrics, logs, or traces).[4][1][3][5]

**metrics pipeline:**

- **receivers: [otlp]** - Accepts metrics from applications via OTLP.[1][5]
- **processors: [batch]** - Batches metrics before export.[5]
- **exporters: [prometheus]** - Exposes metrics for Prometheus to scrape.[11]

**logs pipeline:**

- **receivers: [otlp, filelog/docker]** - Collects logs from both OTLP and Docker log files.[5]
- **processors: [batch]** - Batches logs for efficient transmission.[5]
- **exporters: [otlphttp/loki]** - Sends logs to Loki.[14]

**traces pipeline:**

- **receivers: [otlp]** - Accepts traces from applications.[5]
- **processors: [batch]** - Batches traces before export.[5]
- **exporters: [otlp/jaeger]** - Sends traces to Jaeger.[3][5]

**Reasoning:** The service section activates components by connecting them into pipelines. Components defined above but not referenced here would be inactive. The data flows: **Applications → OTLP receivers → Batch processor → Backend-specific exporters (Prometheus/Loki/Jaeger)**.[1][3][5]

1. [https://opentelemetry.io/docs/collector/configuration/](https://opentelemetry.io/docs/collector/configuration/)
1. [https://opentelemetry.io/docs/concepts/components/](https://opentelemetry.io/docs/concepts/components/)
1. [https://betterstack.com/community/guides/observability/opentelemetry-collector/](https://betterstack.com/community/guides/observability/opentelemetry-collector/)
1. [https://www.controltheory.com/resources/opentelemetry-collector-guide/](https://www.controltheory.com/resources/opentelemetry-collector-guide/)
1. [https://signoz.io/blog/opentelemetry-collector-complete-guide/](https://signoz.io/blog/opentelemetry-collector-complete-guide/)
1. [https://www.dash0.com/guides/top-10-opentelemetry-collector-components](https://www.dash0.com/guides/top-10-opentelemetry-collector-components)
1. [https://bindplane.com/blog/how-to-install-and-configure-an-opentelemetry-collector/](https://bindplane.com/blog/how-to-install-and-configure-an-opentelemetry-collector/)
1. [https://opentelemetry.io/docs/collector/](https://opentelemetry.io/docs/collector/)
1. [https://newrelic.com/blog/how-to-relic/opentelemetry-collector-fundamentals](https://newrelic.com/blog/how-to-relic/opentelemetry-collector-fundamentals)
1. [https://last9.io/blog/opentelemetry-collector-with-docker/](https://last9.io/blog/opentelemetry-collector-with-docker/)
1. [https://last9.io/blog/how-to-integrate-opentelemetry-collector-with-prometheus/](https://last9.io/blog/how-to-integrate-opentelemetry-collector-with-prometheus/)
1. [https://thenegation.com/posts/opentelemetry-metrics/](https://thenegation.com/posts/opentelemetry-metrics/)
1. [https://fusionauth.io/docs/operate/monitor/opentelemetry](https://fusionauth.io/docs/operate/monitor/opentelemetry)
1. [https://grafana.com/docs/mimir/latest/configure/configure-otel-collector/](https://grafana.com/docs/mimir/latest/configure/configure-otel-collector/)
1. [https://opentelemetry.io/docs/collector/internal-telemetry/](https://opentelemetry.io/docs/collector/internal-telemetry/)
