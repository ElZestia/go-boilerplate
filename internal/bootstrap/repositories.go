package bootstrap

import (
	"context"

	"github.com/jmoiron/sqlx"
	identitiespostgres "github.com/pengepulls/celestci-marshall/internal/identities/adapters/postgres"
	identitydomain "github.com/pengepulls/celestci-marshall/internal/identities/domain"
	"github.com/pengepulls/celestci-marshall/internal/shared/application/ports"
	"github.com/pengepulls/celestci-marshall/internal/shared/crypto"
	userspostgres "github.com/pengepulls/celestci-marshall/internal/users/adapters/postgres"
	usersdomain "github.com/pengepulls/celestci-marshall/internal/users/domain"
)

type Repositories struct {
	UserRepo     usersdomain.Repository
	IdentityRepo identitydomain.Repository
}

func initRepositories(
	db *sqlx.DB,
	logger ports.Logger,
	userCryptoService *crypto.CryptoService,
	identityCryptoService *crypto.CryptoService,
) *Repositories {
	logger.Info(context.Background(), "Initializing repositories")
	return &Repositories{
		UserRepo:     userspostgres.NewUserRepository(db, logger, userCryptoService),
		IdentityRepo: identitiespostgres.NewIdentityRepository(db, logger, identityCryptoService),
	}
}
