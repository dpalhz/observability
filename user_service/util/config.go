package util

const (
	EnvPort                  = "PORT"
	ServiceName              = "SERVICE_NAME"
	OTELExporterOTLPEndpoint = "OTEL_EXPORTER_OTLP_ENDPOINT"
)

type config struct {
	port                     string
	serviceName              string
	otelExporterOTLPEndpoint string
}

func (c config) Port() string {
	return c.port
}

func (c config) ServiceName() string {
	return c.serviceName
}

func (c config) OTELExporterOTLPEndpoint() string {
	return c.otelExporterOTLPEndpoint
}

func NewConfig(port, serviceName, otelExporterOTLPEndpoint string) config {
	return config{
		port:                     port,
		serviceName:              serviceName,
		otelExporterOTLPEndpoint: otelExporterOTLPEndpoint,
	}
}
