package domain

import (
	"context"
)

//go:generate mockgen -source=service.go -destination=../../test/mocks/service_mocks.go -package=mocks

type LinkService interface {
	Create(ctx context.Context, input LinkInput) (*Link, error)
	Resolve(ctx context.Context, shortCode string) (*Link, error)
	Delete(ctx context.Context, shortCode string) error
}

type AnalyticsService interface {
	RecordClick(ctx context.Context, click *Click) error
	GetAnalytics(ctx context.Context, shortCode string) (*Analytics, error)
}
