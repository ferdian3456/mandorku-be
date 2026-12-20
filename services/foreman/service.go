package foreman

import (
	"context"

	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/minio/minio-go/v7"
	"go.uber.org/zap"
)

type Service struct {
	Repository *Repository
	Presign    *minio.Client
	Bucket     string
	Log        *zap.Logger
}

func NewService(repository *Repository, presign *minio.Client, bucket string, log *zap.Logger) *Service {
	return &Service{
		Repository: repository,
		Presign:    presign,
		Bucket:     bucket,
		Log:        log,
	}
}

func (s Service) photoUrl(ctx context.Context, key string) (string, error) {
	u, err := s.Presign.PresignedGetObject(ctx, s.Bucket, key, photoUrlExpiry, nil)
	if err != nil {
		return "", shared.Internal("Failed to sign photo url", err)
	}
	return u.String(), nil
}

func (s Service) ListForemen(ctx context.Context, req ListForemenRequest) (ListResponse[ForemanListItem], error) {
	var res ListResponse[ForemanListItem]

	if err := shared.Validate(req); err != nil {
		return res, err
	}

	rows, err := s.Repository.ListForemen(ctx, req)
	if err != nil {
		return res, err
	}

	res.Items = make([]ForemanListItem, 0, len(rows))
	for _, row := range rows {
		item := row.Item

		if row.AvatarKey != nil {
			avatarUrl, err := s.photoUrl(ctx, *row.AvatarKey)
			if err != nil {
				return res, err
			}
			item.AvatarUrl = &avatarUrl
		}

		item.PhotoUrls = make([]string, 0, len(row.PhotoKeys))
		for _, key := range row.PhotoKeys {
			photoUrl, err := s.photoUrl(ctx, key)
			if err != nil {
				return res, err
			}
			item.PhotoUrls = append(item.PhotoUrls, photoUrl)
		}
		if len(item.PhotoUrls) > 0 {
			item.CoverPhotoUrl = &item.PhotoUrls[0]
		}

		if req.AreaM2 > 0 && item.PricePerM2Max > 0 {
			item.Estimate = &Estimate{
				AreaM2: req.AreaM2,
				Min:    int64(req.AreaM2) * item.PricePerM2Min,
				Max:    int64(req.AreaM2) * item.PricePerM2Max,
			}
		}

		res.Items = append(res.Items, item)
	}

	return res, nil
}
