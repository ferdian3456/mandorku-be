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

func (c Controller) TestHelloWorld(ctx fiber.Ctx) error {
	return shared.SendSuccessResponseWithData(ctx, fiber.Map{
		"Message": c.Service.TestHelloWorld(),
	})
}
