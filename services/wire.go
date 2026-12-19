package services

import (
	"github.com/ferdian3456/mandorku-be/services/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/knadh/koanf/v2"
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Deps struct {
	Pg     *pgxpool.Pool
	Redis  *redis.Client
	S3     *minio.Client
	Config *koanf.Koanf
	Log    *zap.Logger
}

type Registry struct {
	Auth *auth.Controller
}

func Wire(d Deps) *Registry {
	autbRepository := auth.NewRepository(d.Pg, d.Redis, d.S3, d.Log)
	authService := auth.NewService(autbRepository, d.Log, d.Config)
	authController := auth.NewController(authService, d.Log, d.Config)

	return &Registry{
		Auth: authController,
	}
}
