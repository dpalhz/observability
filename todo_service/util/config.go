package util

const (
	EnvPort                  = "PORT"
	EnvUserServiceBasePath   = "USER_SERVICE_BASE_PATH"
	ServiceName              = "SERVICE_NAME"
	OTELExporterOTLPEndpoint = "OTEL_EXPORTER_OTLP_ENDPOINT"
)

type config struct {
	port                     string
	userServiceBasePath      string
	serviceName              string
	otelExporterOTLPEndpoint string
}

func (c config) Port() string {
	return c.port
}

func (c config) UserServiceBasePath() string {
	return c.userServiceBasePath
}

func (c config) ServiceName() string {
	return c.serviceName
}

func (c config) OTELExporterOTLPEndpoint() string {
	return c.otelExporterOTLPEndpoint
}

func NewConfig(port, userServiceBasePath, serviceName, otelExporterOTLPEndpoint string) config {
	return config{
		port:                     port,
		userServiceBasePath:      userServiceBasePath,
		serviceName:              serviceName,
		otelExporterOTLPEndpoint: otelExporterOTLPEndpoint,
	}
}
