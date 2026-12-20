package foreman

import (
	"net/http"

	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

type Controller struct {
	Service *Service
	Log     *zap.Logger
}

func NewController(service *Service, log *zap.Logger) *Controller {
	return &Controller{
		Service: service,
		Log:     log,
	}
}

func (c Controller) ListForemen(ctx fiber.Ctx) error {
	var req ListForemenRequest
	if err := ctx.Bind().Query(&req); err != nil {
		return &shared.AppError{Status: http.StatusBadRequest, Message: shared.ERR_MALFORMED_REQUEST_MESSAGE}
	}

	res, err := c.Service.ListForemen(ctx.Context(), req)
	if err != nil {
		return err
	}

	return ctx.JSON(res)
}
