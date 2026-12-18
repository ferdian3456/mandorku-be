package shared

import "github.com/gofiber/fiber/v3"

func SendSuccessResponseWithData(ctx fiber.Ctx, data interface{}) error {
	return ctx.Status(fiber.StatusOK).JSON(data)
}
