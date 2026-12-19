package auth

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r Repository) GetOTPSignupSessionData(ctx context.Context, sessionId string) (OTPSignupData, error) {
	key := fmt.Sprintf("signup:%s", sessionId)
	var otp OTPSignupData

	vals, err := r.Redis.HMGet(ctx, key, "otp", "otp_expires_at", "step").Result()
	if err != nil {
		return otp, shared.Internal("Failed to get OTP signup session data", err)
	}

	if step, ok := vals[2].(string); ok {
		otp.Step = step
	}

	if vals[0] == nil || vals[1] == nil {
		return otp, nil
	}

	otp.OTP = vals[0].(string)
	expiresAt, parseErr := strconv.ParseInt(vals[1].(string), 10, 64)
	if parseErr != nil {
		err = parseErr
		return otp, shared.Internal("Failed to parse otp expires at", err)
	}
	otp.ExpiresAt = expiresAt

	return otp, nil
}

func (r Repository) DeleteOTPState(ctx context.Context,  sessionId string) error {
	key := fmt.Sprintf("signup:%s", sessionId)

	err := r.Redis.HDel(ctx, key, "otp", "otp_expires_at").Err()
	if err != nil {
		return shared.Internal("Failed to delete OTP state from cache", err)
	}

	return nil
}

func (r Repository) SetVerificationOTPState(ctx context.Context,  sessionId string, verifiedAt int64) error {
	key := fmt.Sprintf("signup:%s", sessionId)

	err := r.Redis.HSet(ctx, key, map[string]interface{}{
		"step":            SignupStepSelectRole,
		"otp_verified_at": verifiedAt,
	}).Err()
	if err != nil {
		return shared.Internal("Failed to set verification OTP state in cache", err)
	}

	return nil
}

func (r Repository) GetSignupSession(ctx context.Context, sessionId string) (*SignupSessionData, error) {
	key := fmt.Sprintf("signup:%s", sessionId)
	var session SignupSessionData

	vals, err := r.Redis.HMGet(ctx, key, "step", "email", "password", "fullname").Result()
	if err != nil {
		return nil, shared.Internal("Failed to get signup session data", err)
	}

	if vals[0] == nil && vals[1] == nil && vals[2] == nil && vals[3] == nil {
		return nil, nil
	}

	if step, ok := vals[0].(string); ok {
		session.Step = step
	}
	if email, ok := vals[1].(string); ok {
		session.Email = email
	}
	if password, ok := vals[2].(string); ok {
		session.Password = password
	}
	if fullname, ok := vals[3].(string); ok {
		session.Fullname = fullname
	}

	return &session, nil
}

func (r Repository) Register(ctx context.Context, user User) error {
	query := `INSERT INTO users (public_id, role, fullname, email, password, created_at, updated_at, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err := r.Pg.Exec(ctx, query,user.PublicId, user.Role, user.Fullname, user.Email, user.Password, user.CreatedAt, user.UpdatedAt, user.CreatedBy, user.UpdatedBy)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return shared.Conflict(shared.FieldError{
				Field: "email",
				Code: shared.ERR_ALREADY_EXISTS_CODE,
			})
		}

		return shared.Internal("Failed to register user", err)
	}

	return nil
}

func (r Repository) SetAccessToken(ctx context.Context, accessToken string,userUUID string) error {
	accessTokenKey := fmt.Sprintf("auth:access_token:%s", shared.HashSHA256(accessToken))

	err := r.Redis.Set(ctx, accessTokenKey, userUUID, AccessTokenDuration).Err()
	if err != nil {
		return shared.Internal("Failed to set access token in cache", err)
	}

	return nil
}

func (r Repository) SetRefreshToken(ctx context.Context, refreshToken string,userUUID string) error {
	refreshTokenKey := fmt.Sprintf("auth:refresh_token:%s", shared.HashSHA256(refreshToken))

	err := r.Redis.Set(ctx, refreshTokenKey, userUUID, RefreshTokenDuration).Err()
	if err != nil {
		return shared.Internal("Failed to set refresh token in cache", err)
	}

	return nil
}



