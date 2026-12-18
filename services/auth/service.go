package auth

import (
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

func (s Service) TestHelloWorld() string {
	return s.Repository.GetHelloWorld()
}
