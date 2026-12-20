package services

import (
	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app fiber.Router, r *Registry, d Deps) {
	api := app.Group("/api")

	api.Get("/health", func(fiberCtx fiber.Ctx) error {
		ctx := fiberCtx.Context()

		health := fiber.Map{
			"status": "ok",
			"checks": fiber.Map{},
		}

		if err := d.Pg.Ping(ctx); err != nil {
			health["status"] = "error"
			health["checks"].(fiber.Map)["postgres"] = "down: " + err.Error()
		} else {
			health["checks"].(fiber.Map)["postgres"] = "up"
		}

		if err := d.Redis.Ping(ctx).Err(); err != nil {
			health["status"] = "error"
			health["checks"].(fiber.Map)["redis"] = "down: " + err.Error()
		} else {
			health["checks"].(fiber.Map)["redis"] = "up"
		}

		if _, err := d.S3.ListBuckets(ctx); err != nil {
			health["status"] = "error"
			health["checks"].(fiber.Map)["rustfs"] = "down: " + err.Error()
		} else {
			health["checks"].(fiber.Map)["rustfs"] = "up"
		}

		if health["status"] == "error" {
			return fiberCtx.Status(fiber.StatusServiceUnavailable).JSON(health)
		}
		return fiberCtx.JSON(health)
	})

	authGroup := api.Group("/auth")
	authGroup.Post("/signup/start", r.Auth.StartSignup)
	authGroup.Post("/signup/verify-otp", r.Auth.VerifyOTP)
	authGroup.Post("/signup/select-role", r.Auth.SelectRole)
	authGroup.Post("/signin", r.Auth.SignIn)
	authGroup.Post("/forgot-password", r.Auth.ForgotPassword)
	authGroup.Post("/create-password", r.Auth.CreatePassword)
	authGroup.Post("/signup/step", r.Auth.GetSignupStep)

	authed := shared.AuthMiddleware(d.Pg, d.Redis)
	owner := shared.RequireRole(shared.ROLE_OWNER)

	// Middleware order matters in fiber: auth, then role check, then the handler.
	api.Get("/foremen", authed, owner, r.Foreman.ListForemen)
}
