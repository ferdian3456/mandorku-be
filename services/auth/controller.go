package auth

import (
	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/gofiber/fiber/v3"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

type Controller struct {
	Service *Service
	Log *zap.Logger
	Config *koanf.Koanf
}

func NewController(service *Service, log *zap.Logger, config *koanf.Koanf) *Controller {
	return &Controller{
		Service: service,
		Log: log,
		Config: config,
	}
}

func (c Controller) TestSuccess(ctx fiber.Ctx) error {
	res, err := c.Service.TestSuccess(ctx.Context())
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

func (c Controller) TestFail(ctx fiber.Ctx) error {
	var req TestFailRequest
	if err := shared.ReadRequestBody(ctx, &req); err != nil {
		return err
	}

	res, err := c.Service.TestFail(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}

func (c Controller) TestPanic(ctx fiber.Ctx) error {
	res, err := c.Service.TestPanic(ctx.Context())
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(res)
}
