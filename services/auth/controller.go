package auth

import (
	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/gofiber/fiber/v3"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

type Controller struct {
	Service *Service
	Log     *zap.Logger
	Config  *koanf.Koanf
}

func NewController(service *Service, log *zap.Logger, config *koanf.Koanf) *Controller {
	return &Controller{
		Service: service,
		Log:     log,
		Config:  config,
	}
}

func (c Controller) StartSignup(ctx fiber.Ctx) error {
	var req StartSignupRequest
	if err := shared.ReadRequestBody(ctx, &req); err != nil {
		return err
	}

	res, err := c.Service.StartSignup(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

func (c Controller) VerifyOTP(ctx fiber.Ctx) error {
	var req VerifyOTPRequest
	if err := shared.ReadRequestBody(ctx, &req); err != nil {
		return err
	}

	res, err := c.Service.VerifyOTP(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

func (c Controller) SelectRole(ctx fiber.Ctx) error {
	var req SelectRoleRequest
	if err := shared.ReadRequestBody(ctx, &req); err != nil {
		return err
	}

	res, err := c.Service.SelectRole(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

func (c Controller) SignIn(ctx fiber.Ctx) error {
	var req SignInRequest
	if err := shared.ReadRequestBody(ctx, &req); err != nil {
		return err
	}

	res, err := c.Service.SignIn(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

func (c Controller) ForgotPassword(ctx fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := shared.ReadRequestBody(ctx, &req); err != nil {
		return err
	}

	res, err := c.Service.ForgotPassword(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

func (c Controller) CreatePassword(ctx fiber.Ctx) error {
	var req CreatePasswordRequest
	if err := shared.ReadRequestBody(ctx, &req); err != nil {
		return err
	}

	res, err := c.Service.CreatePassword(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

func (c Controller) GetSignupStep(ctx fiber.Ctx) error {
	var req GetSignupStepRequest
	if err := shared.ReadRequestBody(ctx, &req); err != nil {
		return err
	}

	res, err := c.Service.GetSignupStatus(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}
