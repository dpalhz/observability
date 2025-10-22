# Prometheus Configuration File

```yaml
global:
  scrape_interval: 10s
```

**global** - Defines default settings that apply to all scrape jobs.[1][2]

**scrape_interval: 10s** - Sets how often Prometheus collects metrics from targets (every 10 seconds). This provides near real-time monitoring while balancing resource usage. Can be overridden per job if needed.[2][9][1]

```yaml
scrape_configs:
  - job_name: otel-collector
    static_configs:
      - targets: ["otel-collector:8889"]
```

**scrape_configs** - Defines what targets Prometheus will scrape for metrics.[1][2]

**job_name: otel-collector** - Labels all metrics from this job with `job="otel-collector"`, making them easy to filter in queries and dashboards.[2][1]

**static_configs** - Manually defines targets instead of using dynamic service discovery. Ideal for stable, known targets in development environments.[1][2]

**targets: ["otel-collector:8889"]** - Specifies the exact endpoint Prometheus will scrape. Uses Docker's internal DNS to resolve the `otel-collector` hostname. Prometheus will send HTTP GET requests to `http://otel-collector:8889/metrics` every 10 seconds to collect metrics.[2][1]

**Reasoning:** This configuration implements pull-based monitoring where Prometheus actively fetches metrics from the OpenTelemetry Collector's Prometheus exporter endpoint. The collector aggregates metrics from all microservices, and Prometheus scrapes this single centralized endpoint rather than scraping each service individually.[9][10]

1. [https://prometheus.io/docs/prometheus/latest/configuration/configuration/](https://prometheus.io/docs/prometheus/latest/configuration/configuration/)
1. [https://www.fosstechnix.com/understanding-prometheus-configuration-file/](https://www.fosstechnix.com/understanding-prometheus-configuration-file/)
1. [https://notes.kodekloud.com/docs/Prometheus-Certified-Associate-PCA/Prometheus-Fundamentals/Prometheus-Configuration](https://notes.kodekloud.com/docs/Prometheus-Certified-Associate-PCA/Prometheus-Fundamentals/Prometheus-Configuration)
1. [https://prometheus.io/docs/prometheus/latest/getting_started/](https://prometheus.io/docs/prometheus/latest/getting_started/)
1. [https://www.youtube.com/watch?v=vxUZFXl2Os4](https://www.youtube.com/watch?v=vxUZFXl2Os4)
1. [https://docs.itential.com/docs/prometheus-metrics-configuration-itential-platform](https://docs.itential.com/docs/prometheus-metrics-configuration-itential-platform)
1. [https://stackoverflow.com/questions/68827493/understand-the-config-file](https://stackoverflow.com/questions/68827493/understand-the-config-file)
1. [https://adinusa.id/pro-training/sections/preview/k9mon-007-2](https://adinusa.id/pro-training/sections/preview/k9mon-007-2)
1. [https://betterstack.com/community/guides/monitoring/prometheus/](https://betterstack.com/community/guides/monitoring/prometheus/)
1. [https://devopscube.com/prometheus-architecture/](https://devopscube.com/prometheus-architecture/)
