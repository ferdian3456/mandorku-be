package foreman

import (
	"context"
	"strings"

	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Repository struct {
	Pg  *pgxpool.Pool
	Log *zap.Logger
}

func NewRepository(pg *pgxpool.Pool, log *zap.Logger) *Repository {
	return &Repository{
		Pg:  pg,
		Log: log,
	}
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// ListForemen returns active foremen matching the filters, highest rating first.
// A foreman without a profile or portfolio still appears with zero values.
func (r Repository) ListForemen(ctx context.Context, req ListForemenRequest) ([]ForemanRow, error) {
	query := `SELECT u.public_id, u.fullname,
			COALESCE(fp.headline, ''), COALESCE(fp.location_name, ''), fp.avatar_key, COALESCE(fp.years_experience, 0),
			COALESCE(fp.rating_avg, 0)::float8, COALESCE(fp.rating_count, 0), COALESCE(fp.projects_done, 0),
			COALESCE(fp.on_time_rate, 0), COALESCE(fp.is_verified, false), fp.available_from::text,
			COALESCE(fp.price_per_m2_min, 0), COALESCE(fp.price_per_m2_max, 0),
			(SELECT COUNT(*) FROM foreman_portfolios p WHERE p.foreman_id = u.id),
			ARRAY(SELECT p.photo_key FROM foreman_portfolios p WHERE p.foreman_id = u.id
				ORDER BY p.created_at DESC LIMIT $1)
		FROM users u
		LEFT JOIN foreman_profiles fp ON fp.user_id = u.id
		WHERE u.role = 'foreman' AND u.deleted_at IS NULL
			AND ($2 = '' OR u.fullname ILIKE $2 OR fp.headline ILIKE $2 OR fp.location_name ILIKE $2)
			AND (NOT $3 OR fp.is_verified)
			AND COALESCE(fp.rating_avg, 0) >= $4
			AND ($5 = 0 OR fp.available_from <= current_date + $5::int)
		ORDER BY COALESCE(fp.rating_avg, 0) DESC, u.fullname`

	pattern := ""
	if q := strings.TrimSpace(req.Q); q != "" {
		pattern = "%" + escapeLike(q) + "%"
	}

	rows, err := r.Pg.Query(ctx, query, listPhotoLimit, pattern, req.Verified, req.MinRating, req.AvailableWithinDays)
	if err != nil {
		return nil, shared.Internal("Failed to list foremen", err)
	}
	defer rows.Close()

	items := []ForemanRow{}
	for rows.Next() {
		var row ForemanRow
		f := &row.Item
		err = rows.Scan(&f.Id, &f.Fullname, &f.Headline, &f.LocationName, &row.AvatarKey, &f.YearsExperience,
			&f.RatingAvg, &f.RatingCount, &f.ProjectsDone, &f.OnTimeRate, &f.IsVerified, &f.AvailableFrom,
			&f.PricePerM2Min, &f.PricePerM2Max, &f.PortfolioCount, &row.PhotoKeys)
		if err != nil {
			return nil, shared.Internal("Failed to scan foreman", err)
		}
		items = append(items, row)
	}
	if err = rows.Err(); err != nil {
		return nil, shared.Internal("Failed to iterate foremen", err)
	}

	return items, nil
}
