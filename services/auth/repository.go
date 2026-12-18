package auth

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Repository struct {
	Pg *pgxpool.Pool
	Redis *redis.Client
	S3 *minio.Client
	Log *zap.Logger

}

func NewRepository(pg *pgxpool.Pool, redis *redis.Client, s3 *minio.Client, log *zap.Logger) *Repository {
	return &Repository{
		Pg: pg,
		Redis: redis,
		S3: s3,
		Log: log,
	}
}

func (r Repository) GetHelloWorld() string{
	return "Hello World"
}
