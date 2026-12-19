package auth

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Repository struct {
	Pg    *pgxpool.Pool
	Redis *redis.Client
	S3    *minio.Client
	Log   *zap.Logger
}

func NewRepository(pg *pgxpool.Pool, redis *redis.Client, s3 *minio.Client, log *zap.Logger) *Repository {
	return &Repository{
		Pg:    pg,
		Redis: redis,
		S3:    s3,
		Log:   log,
	}
}

func (r Repository) CheckUniqueEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)`

	var exists bool
	err := r.Pg.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, shared.Internal("Failed to check email uniqueness", err)
	}

	return exists, nil
}

func (r Repository) CheckSignupEmailSession(ctx context.Context, email string) (bool, string, error) {
	key := fmt.Sprintf("signup_email:%s", email)

	sessionId, err := r.Redis.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return false, "", nil
	} else if err != nil {
		return false, "", shared.Internal("Failed to check signup email session in cache", err)
	}

	return true, sessionId, nil
}

func (r Repository) DeleteSignupEmailSession(ctx context.Context, email string) error {
	key := fmt.Sprintf("signup_email:%s", email)

	err := r.Redis.Del(ctx, key).Err()
	if err != nil {
		return shared.Internal("Failed to delete signup email session in cache", err)
	}

	return nil
}

func (r Repository) DeleteEmailSession(ctx context.Context, sessionId string) error {
	key := fmt.Sprintf("signup:%s", sessionId)

	err := r.Redis.Del(ctx, key).Err()
	if err != nil {
		return shared.Internal("Failed to delete email session in cache", err)
	}

	return nil
}

func (r Repository) SetSignupEmailSession(ctx context.Context, sessionId string, email string) error {
	key := fmt.Sprintf("signup_email:%s", email)

	err := r.Redis.Set(ctx, key, sessionId, 30*time.Minute).Err()
	if err != nil {
		return shared.Internal("Failed to set signup email session in cache", err)
	}

	return nil
}

func (r Repository) SetSignupSession(ctx context.Context, sessionId string, email string, password string, fullname string, otp string, otpExpiresAt int64) error {
	key := fmt.Sprintf("signup:%s", sessionId)

	err := r.Redis.HSet(ctx, key, map[string]interface{}{
		"email":          email,
		"password":       password,
		"fullname":       fullname,
		"otp":            otp,
		"otp_expires_at": otpExpiresAt,
		"step":           SignupStepStart,
		"created_at":     time.Now().Unix(),
	}).Err()
	if err != nil {
		return shared.Internal("Failed to set signup session in cache", err)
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

func (r Repository) DeleteOTPState(ctx context.Context, sessionId string) error {
	key := fmt.Sprintf("signup:%s", sessionId)

	err := r.Redis.HDel(ctx, key, "otp", "otp_expires_at").Err()
	if err != nil {
		return shared.Internal("Failed to delete OTP state from cache", err)
	}

	return nil
}

func (r Repository) DeletePasswordOTPState(ctx context.Context, sessionId string) error {
	key := fmt.Sprintf("forgot_password:%s", sessionId)

	err := r.Redis.HDel(ctx, key, "otp", "otp_expires_at").Err()
	if err != nil {
		return shared.Internal("Failed to delete OTP state from cache", err)
	}

	return nil
}

func (r Repository) SetPasswordVerificationOTPState(ctx context.Context, sessionId string, verifiedAt int64, status string) error {
	key := fmt.Sprintf("forgot_password:%s", sessionId)

	err := r.Redis.HSet(ctx, key, map[string]interface{}{
		"status":          status,
		"otp_verified_at": verifiedAt,
	}).Err()
	if err != nil {
		return shared.Internal("Failed to set verification OTP state in cache", err)
	}

	return nil
}

func (r Repository) SetVerificationOTPState(ctx context.Context, sessionId string, verifiedAt int64) error {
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

	_, err := r.Pg.Exec(ctx, query, user.PublicId, user.Role, user.Fullname, user.Email, user.Password, user.CreatedAt, user.UpdatedAt, user.CreatedBy, user.UpdatedBy)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return shared.Conflict(shared.FieldError{
				Field: "email",
				Code:  shared.ERR_ALREADY_EXISTS_CODE,
			})
		}

		return shared.Internal("Failed to register user", err)
	}

	return nil
}

var createSessionScript = redis.NewScript(`
local old = redis.call('HMGET', KEYS[1], 'access_key', 'refresh_key')
if old[1] then redis.call('DEL', old[1]) end
if old[2] then redis.call('DEL', old[2]) end
redis.call('SET', KEYS[2], ARGV[1], 'EX', ARGV[2])
redis.call('SET', KEYS[3], ARGV[1], 'EX', ARGV[3])
redis.call('HSET', KEYS[1], 'access_key', KEYS[2], 'refresh_key', KEYS[3])
redis.call('EXPIRE', KEYS[1], ARGV[3])
return 1
`)

// CreateSession stores a new token pair and revokes the user's previous one (single session).
func (r Repository) CreateSession(ctx context.Context, userUUID string, accessToken string, refreshToken string) error {
	userSessionKey := fmt.Sprintf("auth:user_session:%s", userUUID)
	accessTokenKey := fmt.Sprintf("auth:access_token:%s", shared.HashSHA256(accessToken))
	refreshTokenKey := fmt.Sprintf("auth:refresh_token:%s", shared.HashSHA256(refreshToken))

	err := createSessionScript.Run(ctx, r.Redis,
		[]string{userSessionKey, accessTokenKey, refreshTokenKey},
		userUUID, int(AccessTokenDuration.Seconds()), int(RefreshTokenDuration.Seconds()),
	).Err()
	if err != nil {
		return shared.Internal("Failed to create session in cache", err)
	}

	return nil
}

func (r Repository) GetUserAuthByEmail(ctx context.Context, email string) (string, string, error) {
	query := `SELECT public_id, password FROM users WHERE email = $1 AND deleted_at IS NULL LIMIT 1`

	var id, passwordHash string
	err := r.Pg.QueryRow(ctx, query, email).Scan(&id, &passwordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", shared.NotFound(shared.FieldError{
				Field: "email",
				Code:  shared.ERR_NOT_FOUND_CODE,
			})
		}

		return "", "", shared.Internal("Failed to get user auth by email", err)
	}

	return id, passwordHash, nil
}

func (r Repository) GetUserIdByEmail(ctx context.Context, email string) (string, error) {
	query := `SELECT public_id FROM users WHERE email = $1 AND deleted_at IS NULL LIMIT 1`

	var userId string
	err := r.Pg.QueryRow(ctx, query, email).Scan(&userId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", shared.NotFound(shared.FieldError{
				Field: "email",
				Code:  shared.ERR_NOT_FOUND_CODE,
			})
		}

		return "", shared.Internal("Failed to get user auth by email", err)
	}

	return userId, nil
}

func (r Repository) SetForgotPasswordSession(ctx context.Context, sessionId string, otp string, otpExpiresAt int64, userId string) error {
	key := fmt.Sprintf("forgot_password:%s", sessionId)

	err := r.Redis.HSet(ctx, key, map[string]interface{}{
		"status":         "unverified",
		"user_id":        userId,
		"otp":            otp,
		"otp_expires_at": otpExpiresAt,
		"created_at":     time.Now().Unix(),
	}).Err()
	if err != nil {
		return shared.Internal("Failed to set forgot password session in cache", err)
	}

	err = r.Redis.Expire(ctx, key, OTPExpiresDuration).Err()
	if err != nil {
		return shared.Internal("Failed to set expire forgot password session in cache", err)
	}

	return nil
}

func (r Repository) GetForgotPasswordStatus(ctx context.Context, sessionId string) (*OTPForgotPaswordData, error) {
	key := fmt.Sprintf("forgot_password:%s", sessionId)
	var session OTPForgotPaswordData

	vals, err := r.Redis.HMGet(ctx, key, "status", "otp", "otp_expires_at").Result()
	if err != nil {
		return &session, shared.Internal("Failed to get forgot password session status in cache", err)
	}

	if vals[0] == nil && vals[1] == nil {
		return nil, nil
	}

	if status, ok := vals[0].(string); ok {
		session.Status = status
	}

	if otp, ok := vals[1].(string); ok {
		session.OTP = otp
	}

	if expiresAtStr, ok := vals[2].(string); ok {
		expiresAt, err := strconv.ParseInt(expiresAtStr, 10, 64)
		if err != nil {
			return &session, shared.Internal("Failed to parse otp expires at", err)
		}
		session.ExpiresAt = expiresAt
	}

	return &session, nil
}

func (r Repository) GetForgotPasswordStatusOnly(ctx context.Context, sessionId string) (*ForgotPasswordStatusData, error) {
	key := fmt.Sprintf("forgot_password:%s", sessionId)

	vals, err := r.Redis.HMGet(ctx, key, "status", "user_id").Result()
	if err != nil {
		return nil, shared.Internal("Failed to get forgot password session status only in cache", err)
	}

	status, okStatus := vals[0].(string)
	userID, okUser := vals[1].(string)

	if !okStatus && !okUser {
		return nil, nil
	}
	if !okStatus || !okUser {
		return nil, shared.Internal("Forgot password session is incomplete", fmt.Errorf("key %s missing fields", key))
	}

	return &ForgotPasswordStatusData{Status: status, UserID: userID}, nil
}

func (r Repository) DeleteForgotPasswordSession(ctx context.Context, sessionId string) error {
	key := fmt.Sprintf("forgot_password:%s", sessionId)

	err := r.Redis.Del(ctx, key).Err()
	if err != nil {
		return shared.Internal("Failed to delete forgot password session in cache", err)
	}

	return nil
}

func (r Repository) UpdatePassword(ctx context.Context, userId string, password string) error {
	query := `UPDATE users set password=$1 WHERE public_id=$2 AND deleted_at IS NULL `

	_, err := r.Pg.Exec(ctx, query, password, userId)
	if err != nil {
		return shared.Internal("Failed to update user password by user id", err)
	}

	return nil
}

func (r Repository) GetSignupStep(ctx context.Context, sessionId string) (string, error) {
	key := fmt.Sprintf("signup:%s", sessionId)

	step, err := r.Redis.HGet(ctx, key, "step").Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	if err != nil {
		return "", shared.Internal("Failed to get signup step", err)
	}

	return step, nil
}
