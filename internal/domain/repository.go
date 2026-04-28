package domain

import "context"

//go:generate mockgen -source=repository.go -destination=../../test/mocks/repository_mocks.go -package=mocks

type LinkRepository interface {
	Save(ctx context.Context, link *Link) error
	GetByShortCode(ctx context.Context, shortCode string) (*Link, error)
	GetByID(ctx context.Context, id int64) (*Link, error)
	Delete(ctx context.Context, id int64) error
}

type ClickRepository interface {
	Save(ctx context.Context, click *Click) error
	GetRecentByLinkID(ctx context.Context, linkID int64, limit int) ([]Click, error)
	GroupByDay(ctx context.Context, linkID int64) ([]DayStats, error)
	GroupByMonth(ctx context.Context, linkID int64) ([]MonthStats, error)
	GroupByUserAgent(ctx context.Context, linkID int64) ([]UserAgentStats, error)
}

type LinkCache interface {
	Get(ctx context.Context, shortCode string) (*Link, error)
	Set(ctx context.Context, link *Link) error
	Delete(ctx context.Context, shortCode string) error
}
