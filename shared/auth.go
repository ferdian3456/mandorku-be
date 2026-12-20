package shared

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	ROLE_OWNER   = "owner"
	ROLE_FOREMAN = "foreman"
)

const authUserKey = "auth_user"

type AuthUser struct {
	Id       int64
	PublicId string
	Fullname string
	Role     string
}

// AuthMiddleware resolves the Bearer access token (stored in Redis by auth.CreateSession) to a user.
func AuthMiddleware(pg *pgxpool.Pool, rds *redis.Client) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		header := ctx.Get(fiber.HeaderAuthorization)
		token, ok := strings.CutPrefix(header, "Bearer ")
		token = strings.TrimSpace(token)
		if !ok || token == "" {
			return Unauthorized(ERR_TOKEN_INVALID_CODE, ERR_UNAUTHORIZED_MESSAGE)
		}

		key := fmt.Sprintf("auth:access_token:%s", HashSHA256(token))
		userUUID, err := rds.Get(ctx.Context(), key).Result()
		if errors.Is(err, redis.Nil) {
			return Unauthorized(ERR_TOKEN_INVALID_CODE, ERR_UNAUTHORIZED_MESSAGE)
		} else if err != nil {
			return Internal("Failed to get access token from cache", err)
		}

		var user AuthUser
		query := `SELECT id, public_id, fullname, role FROM users WHERE public_id = $1 AND deleted_at IS NULL`
		err = pg.QueryRow(ctx.Context(), query, userUUID).Scan(&user.Id, &user.PublicId, &user.Fullname, &user.Role)
		if errors.Is(err, pgx.ErrNoRows) {
			return Unauthorized(ERR_TOKEN_INVALID_CODE, ERR_UNAUTHORIZED_MESSAGE)
		} else if err != nil {
			return Internal("Failed to get auth user", err)
		}

		ctx.Locals(authUserKey, user)
		return ctx.Next()
	}
}

func RequireRole(role string) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if GetAuthUser(ctx).Role != role {
			return Forbidden()
		}
		return ctx.Next()
	}
}

func GetAuthUser(ctx fiber.Ctx) AuthUser {
	user, _ := ctx.Locals(authUserKey).(AuthUser)
	return user
}
