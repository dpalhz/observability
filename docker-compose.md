# Docker Compose Configuration

This Docker Compose configuration establishes a comprehensive observability stack for microservices, integrating logging, metrics, tracing, and visualization components. The setup follows modern cloud-native patterns for local development and monitoring.[1][2][3]

## Project Configuration

**name: localdev** - Defines the project namespace for all services and resources, ensuring isolated naming conventions for containers, networks, and volumes. This prevents conflicts with other Docker Compose projects on the same host.[4][5]

## Loki Service (Log Aggregator)

**Image:** `grafana/loki:3.5.5` - Uses a specific, production-tested version of Loki, Grafana's horizontally-scalable log aggregation system inspired by Prometheus architecture.[2]

**Command:** `-config.file=/etc/loki/local-config.yaml` - Overrides the default entrypoint to specify a custom configuration file location. The local-config.yaml typically includes settings for authentication, storage backends, retention policies, and listening ports.[1][2]

**Container Name:** `localloki` - Provides predictable DNS resolution within the Docker network, allowing other services to reference this container as `localloki` instead of auto-generated names.[5][4]

**Logging Configuration:**

- `driver: json-file` - Uses Docker's default logging driver, which writes container logs as JSON to the host filesystem at `/var/lib/docker/containers/<container-id>/<container-id>-json.log`.[2]
- `max-size: "10m"` - Implements log rotation when individual log files reach 10 megabytes, preventing unbounded disk usage.[2]
- `max-file: "3"` - Retains only the 3 most recent log files after rotation, maintaining approximately 30MB of logs per container.[2]

**Reasoning:** Loki serves as the centralized log aggregation backend, collecting logs from all services via the OpenTelemetry Collector. The logging configuration prevents the log collector itself from consuming excessive disk space, which is critical for production stability.[6][2]

## Grafana Service (Visualization Tool)

**Image:** `grafana/grafana:12.2-ubuntu` - Uses the Ubuntu-based variant instead of Alpine, providing better compatibility with plugins and extended system libraries.[7]

**Container Name:** `localgrafana` - Enables consistent DNS resolution for inter-service communication within the Docker network.[4][5]

**Dependencies:** `depends_on: loki` - Ensures Loki starts before Grafana, though this doesn't guarantee Loki is fully ready to accept connections. Docker Compose's `depends_on` manages startup order but not service readiness without health checks.[8][5][4]

**Port Mapping:** `3000:3000` - Exposes Grafana's web interface on the host, making the dashboard accessible at `http://localhost:3000`.[7]

**Volumes:**

- `grafana_data:/var/lib/grafana` - Named volume persisting Grafana's database (SQLite by default), user preferences, dashboard configurations, and API keys across container restarts.[7]
- `./grafana/provisioning:/etc/grafana/provisioning:ro` - Mounts local provisioning configuration in read-only mode, enabling Infrastructure-as-Code for datasources (Loki, Prometheus) and pre-configured dashboards. The `:ro` flag prevents Grafana from modifying these files, ensuring configuration immutability.[7]

**Logging Configuration:** Identical to Loki (json-file with 10m/3 file rotation).[2]

**Reasoning:** Grafana provides the unified visualization layer for logs (via Loki), metrics (via Prometheus), and traces (via Jaeger). Provisioning directories enable version-controlled dashboard deployment, while the persistent volume ensures configuration survival across deployments.[7]

## Prometheus Service (Monitoring System)

**Image:** `quay.io/prometheus/prometheus:v2.53.5` - Uses the official Red Hat Quay registry for enhanced security scanning and enterprise reliability.[7]

**Container Name:** `localprometheus` - Provides DNS-resolvable service name for internal container communication.[9][5][4]

**Volumes:**

- `./prometheus.yml:/etc/prometheus/prometheus.yml` - Bind mounts the local Prometheus configuration file, defining scrape targets, scrape intervals, and alerting rules. This file specifies how Prometheus receives metrics from the OpenTelemetry Collector.[10][11][7]
- `prometheus_data:/prometheus` - Named volume persisting time-series database (TSDB) files, ensuring metric history survives container restarts.[7]

**Dependencies:** `depends_on: otel-collector` - Indicates Prometheus expects the OpenTelemetry Collector to be running.[5][8][4]

**Logging Configuration:** Standard json-file with 10m/3 rotation.[2]

**Reasoning:** Prometheus stores and queries time-series metrics scraped from the OpenTelemetry Collector's Prometheus exporter endpoint. The collector exposes metrics over HTTP on port `8889`, and Prometheus polls that endpoint every 10 seconds (see `prometheus.yml`). The dependency chain (services → otel-collector → prometheus) establishes the metrics pipeline flow. Persistent storage prevents data loss during development iterations.[12][13][14][10][7]

**Configuration Requirements:** Ensure the scrape job in `prometheus.yml` targets `otel-collector:8889`. No additional Prometheus flags are required because the collector exposes metrics using the built-in Prometheus exporter.[14][10]

## Jaeger Service (Tracing System)

**Image:** `jaegertracing/all-in-one:1.60` - Uses Jaeger's all-in-one distribution, which bundles the collector, query service, and UI in a single binary for development purposes.[6][2]

**Container Name:** `localjaeger` - DNS-resolvable service identifier within the Docker network.[4][5]

**Port Mapping:** `16686:16686` - Exposes Jaeger's web UI for trace visualization and query interface.[6][2]

**Environment Variables:**

- `COLLECTOR_OTLP_ENABLED=true` - Enables native OpenTelemetry Protocol (OTLP) ingestion, allowing the OpenTelemetry Collector to send traces directly without protocol translation. This aligns with OpenTelemetry standards and eliminates the need for Jaeger-specific exporters.[3][2]

**Logging Configuration:** Standard json-file with 10m/3 rotation.[2]

**Reasoning:** Jaeger provides distributed tracing capabilities for tracking request flows across microservices. OTLP support eliminates the need for legacy Jaeger-specific protocols, aligning with OpenTelemetry standards. The all-in-one image simplifies local development by avoiding separate collector/query/storage components.[6][2]

## OpenTelemetry Collector (Telemetry Pipeline)

**Image:** `otel/opentelemetry-collector-contrib:0.136.0` - Uses the contrib distribution containing all receivers, processors, and exporters, including Docker-specific components not in the core distribution.[3][1]

**Container Name:** `localotel` - DNS-resolvable service name for internal container-to-container communication.[15][9][5][4]

**Command:** `["--config=/etc/otel-collector-config.yaml"]` - Specifies the configuration file path for receivers (OTLP, Docker logs), processors (batch, resource detection), and exporters (Loki, Prometheus, Jaeger).[1][3][2]

**User:** `"0:0"` - Runs the container as root (UID:GID 0:0) to access privileged resources like the Docker socket and container log files. This is necessary for the Docker receiver to read container metadata and logs.[6][2]

**Volumes:**

- `./otel-collector-config.yaml:/etc/otel-collector-config.yaml:ro` - Bind mounts configuration in read-only mode, defining the telemetry pipeline architecture. The configuration includes a Prometheus exporter that exposes metrics for Prometheus to scrape.[13][12][10][14][3][1][2]
- `/var/run/docker.sock:/var/run/docker.sock:ro` - Exposes the Docker daemon socket for reading container metadata and logs via the Docker API, enabling automatic service discovery and log collection.[16][6][2]
- `/var/lib/docker/containers:/var/lib/docker/containers:ro` - Provides direct read access to container JSON log files for efficient log parsing without API overhead.[6][2]

**Dependencies:** `depends_on: loki, jaeger` - Ensures backends are running before the collector starts exporting data.[8][5][4]

**Logging Configuration:** Standard json-file with 10m/3 rotation.[2]

**Reasoning:** The OpenTelemetry Collector acts as the central telemetry hub, receiving traces and metrics from microservices via OTLP, collecting logs from Docker containers, and routing data to appropriate backends. The collector exposes metrics via its Prometheus exporter (scraped by Prometheus), while logs are sent to Loki and traces to Jaeger. Running as root enables Docker socket access for automatic container discovery. The contrib distribution provides Docker-specific receivers unavailable in the core collector.[16][12][10][14][3][1][6][2]

**Configuration Requirements:** The `otel-collector-config.yaml` must include:

- OTLP receivers for accepting telemetry data from microservices[3][1][2]
- Prometheus exporter configuration that exposes metrics on `0.0.0.0:8889` for scraping[12][10][13][14]
- Exporters for Loki (logs) and Jaeger (traces)[6][2]

## Todo Service (Application Microservice)

**Container Name:** `localtodoservice` - DNS-resolvable service identifier within the Docker network.[9][5][4]

**Build Configuration:** `context: ./todo_service, dockerfile: Dockerfile` - Builds the container image from local source code instead of pulling from a registry, enabling rapid development iteration.[2]

**Port Mapping:** `8081:8080` - Exposes the internal service to the host, avoiding conflicts with user_service.[2]

**Dependencies:** `depends_on: prometheus, loki, otel-collector` - Indicates the service requires the observability stack to be operational, though it doesn't guarantee readiness. This ensures monitoring infrastructure starts before application services.[5][8][4]

**Environment Variables:**

- `GIN_MODE=release` - Configures the Gin web framework for production mode, disabling debug logging and improving performance.
- `PORT=8080` - Defines the internal listening port for the HTTP server.
- `USER_SERVICE_BASE_PATH=http://user_service:8080` - Specifies the service discovery endpoint for inter-service communication using Docker's internal DNS resolution.[9][4][5]
- `SERVICE_NAME=todo_service` - Identifies the service in telemetry data for filtering and grouping in Grafana/Jaeger.[1][3]
- `OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318` - Configures the OpenTelemetry SDK to send traces and metrics to the collector using the internal container name for DNS resolution.[15][9][3][2]

**Logging Configuration:** Standard json-file with 10m/3 rotation.[2]

**Reasoning:** This service represents a business logic component that generates telemetry data. The OTLP endpoint configuration enables automatic trace and metric export using OpenTelemetry SDKs. Service discovery via container names eliminates hardcoded IPs, leveraging Docker's built-in DNS service. The separated host/container ports allow multiple services on the same host.[8][4][15][5][9][3][2]

## User Service (Application Microservice)

**Container Name:** `localuserservice` - DNS-resolvable service identifier within the Docker network.[4][5][9]

**Build Configuration:** `context: ./user_service, dockerfile: Dockerfile` - Builds from local source, similar to todo_service.[2]

**Port Mapping:** `8082:8080` - Exposes internal service to the host, avoiding port conflicts.[2]

**Dependencies:** `depends_on: prometheus, loki, otel-collector` - Requires observability stack availability.[5][8][4]

**Environment Variables:**

- `GIN_MODE=release` - Production mode configuration for Gin framework.
- `PORT=8080` - Internal listening port.
- `SERVICE_NAME=user_service` - Telemetry service identifier.[3][1]
- `OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4318` - OTLP HTTP endpoint for telemetry export using internal container DNS.[15][9][3][2]

**Logging Configuration:** Standard json-file with 10m/3 rotation.[2]

**Reasoning:** Mirrors the todo_service architecture with independent deployment and telemetry configuration. The absence of USER_SERVICE_BASE_PATH suggests this service doesn't depend on other microservices, possibly serving as a foundational authentication/authorization layer. Both services use the same OTLP endpoint configuration for consistent telemetry collection, leveraging Docker's internal networking for service discovery.[9][8][4][5][3][2]

## Named Volumes

**grafana_data: {}** - Persistent storage for Grafana's internal database, preventing dashboard and datasource configuration loss during container recreation.[7]

**prometheus_data: {}** - Persistent storage for Prometheus TSDB files, maintaining metric history across deployments. The empty configuration uses Docker's default local volume driver.[7]

**Reasoning:** Named volumes provide data persistence independent of container lifecycle, critical for development continuity. They're stored in Docker's managed directory (`/var/lib/docker/volumes/`) with proper permissions and backup compatibility.[7]

## Architecture Summary

This configuration implements the **observability three pillars** (logs, metrics, traces) with OpenTelemetry as the standardized collection layer. The data flow follows:[1][3][2]

**Microservices → OpenTelemetry Collector → Loki/Prometheus/Jaeger → Grafana visualization**

All services communicate using Docker's internal networking and DNS resolution, where containers reference each other by their service names within the same Docker Compose network. Applications push telemetry to the collector via OTLP, the collector forwards logs to Loki and traces to Jaeger, and exposes metrics for Prometheus to scrape at `/metrics` on port `8889`.[10][13][14][12][8][4][15][5][9]

The logging driver configuration prevents disk exhaustion from recursive logging (the collector's own logs are capped at 30MB). Root privileges for the collector enable Docker-native log collection without sidecar containers. The `depends_on` directives establish startup order but don't guarantee service readiness—production deployments should implement health checks for robust dependency management.[16][8][4][5][2]

**Key Architectural Features:**

- Container-to-container communication via internal DNS[4][15][5][9]
- Scrape-based metrics delivery via the collector's Prometheus endpoint[13][14][12][10]
- Centralized telemetry collection through OpenTelemetry Collector[3][1][2]
- Persistent storage for time-series data and dashboard configurations[7]
- Automated log collection from Docker containers via socket access[16][6][2]

1. [https://opentelemetry.io/docs/collector/installation/](https://opentelemetry.io/docs/collector/installation/)
1. [https://last9.io/blog/opentelemetry-collector-with-docker/](https://last9.io/blog/opentelemetry-collector-with-docker/)
1. [https://github.com/open-telemetry/opentelemetry-collector](https://github.com/open-telemetry/opentelemetry-collector)
1. [https://spacelift.io/blog/docker-networking](https://spacelift.io/blog/docker-networking)
1. [https://docs.docker.com/engine/network/](https://docs.docker.com/engine/network/)
1. [https://signoz.io/blog/opentelemetry-docker/](https://signoz.io/blog/opentelemetry-docker/)
1. [https://last9.io/blog/prometheus-with-docker-compose/](https://last9.io/blog/prometheus-with-docker-compose/)
1. [https://stackoverflow.com/questions/41093812/how-to-get-docker-containers-to-talk-to-each-other-while-running-on-my-local-hos](https://stackoverflow.com/questions/41093812/how-to-get-docker-containers-to-talk-to-each-other-while-running-on-my-local-hos)
1. [https://forums.docker.com/t/how-to-create-a-network-of-containers-that-can-communicate-with-each-other-interchangably/134292](https://forums.docker.com/t/how-to-create-a-network-of-containers-that-can-communicate-with-each-other-interchangably/134292)
1. [https://developers.redhat.com/articles/2023/11/30/how-set-and-experiment-prometheus-remote-write](https://developers.redhat.com/articles/2023/11/30/how-set-and-experiment-prometheus-remote-write)
1. [https://blog.devops.dev/dockerizing-monitoring-tools-d31df6d543b8](https://blog.devops.dev/dockerizing-monitoring-tools-d31df6d543b8)
1. [https://github.com/liamzebedee/prometheus-remote-write](https://github.com/liamzebedee/prometheus-remote-write)
1. [https://grafana.com/docs/k6/latest/results-output/real-time/prometheus-remote-write/](https://grafana.com/docs/k6/latest/results-output/real-time/prometheus-remote-write/)
1. [https://faun.pub/how-to-configure-prometheus-server-as-a-remote-write-receiver-4c8e265011c2](https://faun.pub/how-to-configure-prometheus-server-as-a-remote-write-receiver-4c8e265011c2)
1. [https://opentelemetry.io/docs/security/config-best-practices/](https://opentelemetry.io/docs/security/config-best-practices/)
1. [https://cloud.google.com/stackdriver/docs/instrumentation/opentelemetry-collector-cos](https://cloud.google.com/stackdriver/docs/instrumentation/opentelemetry-collector-cos)
1. [https://opentelemetry.io/docs/collector/internal-telemetry/](https://opentelemetry.io/docs/collector/internal-telemetry/)
1. [https://www.controltheory.com/resources/otelgen-with-docker-simulate-telemetry-for-the-otel-collector/](https://www.controltheory.com/resources/otelgen-with-docker-simulate-telemetry-for-the-otel-collector/)
1. [https://www.baeldung.com/java-opentelemetry-collector](https://www.baeldung.com/java-opentelemetry-collector)
1. [https://forums.docker.com/t/possible-to-connect-container-to-another-containers-network-after-creation/147794](https://forums.docker.com/t/possible-to-connect-container-to-another-containers-network-after-creation/147794)
