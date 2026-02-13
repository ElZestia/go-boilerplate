package bootstrap

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	authadapters "github.com/pengepulls/celestci-marshall/internal/auth/adapters"
	authoauth "github.com/pengepulls/celestci-marshall/internal/auth/adapters/oauth"
	authpaseto "github.com/pengepulls/celestci-marshall/internal/auth/adapters/paseto"
	authpostgres "github.com/pengepulls/celestci-marshall/internal/auth/adapters/postgres"
	authredis "github.com/pengepulls/celestci-marshall/internal/auth/adapters/redis"
	authapp "github.com/pengepulls/celestci-marshall/internal/auth/application"
	authports "github.com/pengepulls/celestci-marshall/internal/auth/application/ports"
	authdomain "github.com/pengepulls/celestci-marshall/internal/auth/domain"
	identitiesapp "github.com/pengepulls/celestci-marshall/internal/identities/application"
	identitydomain "github.com/pengepulls/celestci-marshall/internal/identities/domain"
	"github.com/pengepulls/celestci-marshall/internal/shared/adapters/postgres"
	"github.com/pengepulls/celestci-marshall/internal/shared/application/ports"
	"github.com/pengepulls/celestci-marshall/internal/shared/config"
	"github.com/pengepulls/celestci-marshall/internal/shared/crypto"
	"github.com/pengepulls/celestci-marshall/internal/shared/validation"
	usersapp "github.com/pengepulls/celestci-marshall/internal/users/application"
	"github.com/redis/go-redis/v9"
)

type Services struct {
	UserService      usersapp.Service
	AuthService      authapp.Service
	TokenService     authports.TokenService
	RefreshTokenRepo authdomain.RefreshTokenRepository
	DiscordProvider  authoauth.Provider
	Validator        validation.Validator
}

func initServices(db *sqlx.DB, redis *redis.Client, repos *Repositories, cfg *config.Config, logger ports.Logger) *Services {

	// Infrastructure adapters
	txManager := postgres.NewTransactionManager(db, logger)
	var passwordHasher identitydomain.PasswordHasher = crypto.NewPasswordHasher()

	// Initialize refresh token repositories
	// Postgres is the source of truth, Redis is the cache layer
	postgresRefreshTokenRepo := authpostgres.NewRefreshTokenRepository(db, logger)
	refreshTokenRepo := authredis.NewCachedRefreshTokenRepository(postgresRefreshTokenRepo, redis, logger)

	// Initialize PASETO token service
	tokenService, err := authpaseto.NewTokenService(
		cfg.PASETO.SymmetricKey,
		cfg.PASETO.AccessTokenDuration,
		cfg.PASETO.RefreshTokenDuration,
		refreshTokenRepo,
	)
	if err != nil {
		logger.Error(context.Background(), "Failed to initialize token service", ports.Error(err))
		panic(fmt.Sprintf("failed to initialize token service: %v", err))
	}

	discordProvider := authoauth.NewDiscordProvider(cfg.OAuth.Discord)

	// Initialize validator
	validator := validation.NewValidator()

	// Application services
	userSvc := usersapp.NewUserService(repos.UserRepo, logger)
	userServiceAdapter := authadapters.NewUserServiceAdapter(userSvc)

	// Create identity service
	identitySvc := identitiesapp.NewIdentityService(
		repos.IdentityRepo,
		passwordHasher,
		logger,
	)
	identityServiceAdapter := authadapters.NewIdentityServiceAdapter(identitySvc)

	// Initialize auth service with transaction management
	authSvc := authapp.NewAuthService(
		txManager,              // Transaction management via port
		userServiceAdapter,     // User service port (ACL)
		identityServiceAdapter, // Identity service port (ACL)
		tokenService,           // Token service port
		refreshTokenRepo,       // Refresh token repository
		logger,                 // Logger port
		discordProvider,        // OAuth provider
	)

	return &Services{
		UserService:      userSvc,
		AuthService:      authSvc,
		TokenService:     tokenService,
		RefreshTokenRepo: refreshTokenRepo,
		DiscordProvider:  discordProvider,
		Validator:        validator,
	}
}
