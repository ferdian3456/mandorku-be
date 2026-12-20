package foreman

import "time"

const (
	listPhotoLimit = 3
	photoUrlExpiry = 24 * time.Hour
)

type ListResponse[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

type ListForemenRequest struct {
	Q                   string  `query:"q" json:"q" validate:"max=100"`
	Verified            bool    `query:"verified" json:"verified"`
	MinRating           float64 `query:"minRating" json:"minRating" validate:"min=0,max=5"`
	AvailableWithinDays int     `query:"availableWithinDays" json:"availableWithinDays" validate:"min=0,max=365"`
	AreaM2              int     `query:"areaM2" json:"areaM2" validate:"min=0,max=100000"`
}

type Estimate struct {
	AreaM2 int   `json:"areaM2"`
	Min    int64 `json:"min"`
	Max    int64 `json:"max"`
}

type ForemanListItem struct {
	Id              string    `json:"id"`
	Fullname        string    `json:"fullname"`
	Headline        string    `json:"headline"`
	LocationName    string    `json:"locationName"`
	AvatarUrl       *string   `json:"avatarUrl"`
	YearsExperience int       `json:"yearsExperience"`
	RatingAvg       float64   `json:"ratingAvg"`
	RatingCount     int       `json:"ratingCount"`
	ProjectsDone    int       `json:"projectsDone"`
	OnTimeRate      int       `json:"onTimeRate"`
	IsVerified      bool      `json:"isVerified"`
	AvailableFrom   *string   `json:"availableFrom"`
	PricePerM2Min   int64     `json:"pricePerM2Min"`
	PricePerM2Max   int64     `json:"pricePerM2Max"`
	Estimate        *Estimate `json:"estimate"`
	PortfolioCount  int       `json:"portfolioCount"`
	CoverPhotoUrl   *string   `json:"coverPhotoUrl"`
	PhotoUrls       []string  `json:"photoUrls"`
}

// ForemanRow is a foreman as stored; photo fields are object keys, not urls.
type ForemanRow struct {
	Item      ForemanListItem
	AvatarKey *string
	PhotoKeys []string
}
