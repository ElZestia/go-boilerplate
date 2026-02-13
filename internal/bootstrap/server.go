package bootstrap

import (
	"context"

	"github.com/labstack/echo/v4"
	"github.com/pengepulls/celestci-marshall/internal/adapters/http"
	authhttp "github.com/pengepulls/celestci-marshall/internal/auth/adapters/http"
	"github.com/pengepulls/celestci-marshall/internal/shared/application/ports"
	"github.com/pengepulls/celestci-marshall/internal/shared/config"
	usershttp "github.com/pengepulls/celestci-marshall/internal/users/adapters/http"
)

func initServer(cfg *config.Config, services *Services, logger ports.Logger) *echo.Echo {
	logger.Info(context.Background(), "Initializing HTTP server")

	// Create Echo server with OTel middleware if enabled
	server := http.NewServer(cfg, logger, cfg.OTel.Enabled)

	v1 := server.Group("/v1")
	{
		// Initialize handlers
		authhttp.NewAuthHandler(v1, services.AuthService, services.DiscordProvider, services.TokenService, services.Validator)
		usershttp.NewUserHandler(v1, services.UserService, services.TokenService, services.Validator)
	}

	return server
}
