package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ferdian3456/mandorku-be/shared"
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

func (r Repository) CheckUniqueEmail(ctx context.Context,  email string) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)`

	var exists bool
	err := r.Pg.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, shared.Internal("Failed to check email uniqueness", err)
	}

	return exists, nil
}

func (r Repository) CheckSignupEmailSession(ctx context.Context,  email string) (bool, string,error) {
	key := fmt.Sprintf("signup_email:%s", email)

	sessionId, err := r.Redis.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, "", nil
	} else if err != nil {
		return false, "",  shared.Internal("Failed to check signup email session in cache", err)
	}

	return true, sessionId, nil
}

func (r Repository) DeleteSignupEmailSession(ctx context.Context,  email string) error {
	key := fmt.Sprintf("signup_email:%s", email)

	err := r.Redis.Del(ctx, key).Err()
	if err != nil {
		return  shared.Internal("Failed to delete signup email session in cache", err)
	}

	return nil
}

func (r Repository) DeleteEmailSession(ctx context.Context,  sessionId string) error {
	key := fmt.Sprintf("signup:%s", sessionId)

	err := r.Redis.Del(ctx, key).Err()
	if err != nil {
		return  shared.Internal("Failed to delete email session in cache", err)
	}

	return nil
}

func (r Repository) SetSignupEmailSession(ctx context.Context,  sessionId string, email string) error {
	key := fmt.Sprintf("signup_email:%s", email)

	err := r.Redis.Set(ctx, key, sessionId, 30*time.Minute).Err()
	if err != nil {
		return  shared.Internal("Failed to set signup email session in cache", err)
	}

	return nil
}

func (r Repository) SetSignupSession(ctx context.Context, sessionId string, email string, password string, fullname string,otp string, otpExpiresAt int64) error {
	key := fmt.Sprintf("signup:%s", sessionId)

	err := r.Redis.HSet(ctx, key, map[string]interface{}{
		"email":          email,
		"password": password,
		"fullname": fullname,
		"otp":            otp,
		"otp_expires_at": otpExpiresAt,
		"step":           SignupStepStart,
		"created_at":     time.Now().Unix(),
	}).Err()
	if err != nil {
		return  shared.Internal("Failed to set signup session in cache", err)
	}

	err = r.Redis.Expire(ctx, key, 30*time.Minute).Err()
	if err != nil {
		return shared.Internal("Failed to set expire signup session in cache", err)
	}

	return nil
}



