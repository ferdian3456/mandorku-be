package auth

import (
	"context"

	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/gofiber/fiber/v3"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

type Service struct {
	Repository *Repository
	Log *zap.Logger
	Config *koanf.Koanf
}

func NewService(repository *Repository, log *zap.Logger, config *koanf.Koanf) *Service {
	return &Service{
		Repository: repository,
		Log: log,
		Config: config,
	}
}

func (s Service) TestSuccess(ctx context.Context) (fiber.Map, error)  {
	return fiber.Map{
		"Message": "Success",
	}, nil
}

func (s Service) TestFail(ctx context.Context, req TestFailRequest) (fiber.Map, error)  {
	err := shared.Validate(req)
	if err != nil {
		return nil, err
	}

	return fiber.Map{
		"name": req.Name,
		"email": req.Email,
	}, nil
}

func (s Service) TestPanic(ctx context.Context) (fiber.Map, error)  {
	panic("sengaja panic")

	return fiber.Map{
		"Message": "Success",
	}, nil
}

