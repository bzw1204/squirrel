//go:build wireinject
// +build wireinject

package wire

import (
	"time"

	"github.com/bzw1204/squirrel/internal/controller/admin"
	"github.com/bzw1204/squirrel/internal/controller/api"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/internal/repository"
	"github.com/bzw1204/squirrel/pkg/auth"
	"github.com/bzw1204/squirrel/pkg/cache"
	"github.com/bzw1204/squirrel/pkg/config"
	"github.com/google/wire"
	"gorm.io/gorm"
)

// InitializeApp 初始化整个应用
func InitializeApp(
	db *gorm.DB,
	cache cache.Cache,
	cfg *config.Config,
) (*Application, error) {
	wire.Build(
		// Repositories
		repository.NewAppRepository,
		repository.NewParseRepository,
		repository.NewPlatformRepository,
		repository.NewUserRepository,

		// Services
		provideJWTService,

		// Manager
		manager.NewManager,

		// Controllers
		admin.NewAuthAPI,
		admin.NewAppAdminAPI,
		admin.NewParseAdminAPI,
		admin.NewPlatformAdminAPI,
		api.NewVodAPI,
		api.NewProxyAPI,
		api.NewParseAPI,

		// Application
		wire.Struct(new(Application), "*"),
	)
	return &Application{}, nil
}

func provideJWTService(cfg *config.Config) *auth.JWTService {
	secret := cfg.Server.Password
	if secret == "" {
		secret = "squirrel-jwt-secret-key-change-in-production"
	}
	return auth.NewJWTService(secret, "squirrel", 24*time.Hour)
}

// Application 应用容器
type Application struct {
	Manager *manager.Manager

	// Admin APIs
	AuthAPI       *admin.AuthAPI
	AppAdminAPI   *admin.AppAdminAPI
	ParseAdminAPI *admin.ParseAdminAPI
	PlatformAPI   *admin.PlatformAdminAPI

	// Public APIs
	VodAPI   *api.VodAPI
	ProxyAPI *api.ProxyAPI
	ParseAPI *api.ParseAPI
}
