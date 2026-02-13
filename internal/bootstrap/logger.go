package bootstrap

import (
	"github.com/pengepulls/celestci-marshall/internal/shared/adapters/logger"
	"github.com/pengepulls/celestci-marshall/internal/shared/adapters/telemetry"
	"github.com/pengepulls/celestci-marshall/internal/shared/application/ports"
	"github.com/pengepulls/celestci-marshall/internal/shared/config"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

func initLogger(cfg *config.Config, otelProvider *telemetry.Provider) (ports.Logger, error) {
	var logProvider *sdklog.LoggerProvider
	if otelProvider != nil {
		logProvider = otelProvider.LoggerProvider()
	}
	return logger.NewZapLogger(cfg, logProvider)
}
