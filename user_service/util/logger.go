package util

import (
	"go.uber.org/zap"
)

var Log logger

type logger interface {
	Debugf(template string, args ...any)
	Debugw(msg string, keysAndValues ...any)
	Infof(template string, args ...any)
	Infow(msg string, keysAndValues ...any)
	Warnf(template string, args ...any)
	Warnw(msg string, keysAndValues ...any)
	Errorf(template string, args ...any)
	Errorw(msg string, keysAndValues ...any)
	Sync() error
}

func setLogger(logger logger) {
	Log = logger
}

type zapSugaredLogger struct {
	log *zap.SugaredLogger
}

func InitZapSugaredLogger(serviceName string) error {
	if Log != nil {
		return nil
	}

	config := zap.NewProductionConfig()
	config.InitialFields = map[string]any{
		"service_name": serviceName,
	}

	l, err := config.Build()
	if err != nil {
		return err
	}
	sl := l.Sugar()

	setLogger(&zapSugaredLogger{log: sl})
	return nil
}

func (l *zapSugaredLogger) Debugf(template string, args ...any) {
	l.log.Debugf(template, args...)
}

func (l *zapSugaredLogger) Debugw(msg string, keysAndValues ...any) {
	l.log.Debugw(msg, keysAndValues...)
}

func (l *zapSugaredLogger) Infof(template string, args ...any) {
	l.log.Infof(template, args...)
}

func (l *zapSugaredLogger) Infow(msg string, keysAndValues ...any) {
	l.log.Infow(msg, keysAndValues...)
}

func (l *zapSugaredLogger) Warnf(template string, args ...any) {
	l.log.Warnf(template, args...)
}

func (l *zapSugaredLogger) Warnw(msg string, keysAndValues ...any) {
	l.log.Warnw(msg, keysAndValues...)
}

func (l *zapSugaredLogger) Errorf(template string, args ...any) {
	l.log.Errorf(template, args...)
}

func (l *zapSugaredLogger) Errorw(msg string, keysAndValues ...any) {
	l.log.Errorw(msg, keysAndValues...)
}

func (l *zapSugaredLogger) Sync() error {
	return l.log.Sync()
}
