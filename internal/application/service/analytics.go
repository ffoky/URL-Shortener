package service

import (
	"URLShortener/internal/domain"
	"context"
	"fmt"
)

const recentClicksLimit = 20

type AnalyticsService struct {
	links  domain.LinkRepository
	clicks domain.ClickRepository
}

func NewAnalyticsService(links domain.LinkRepository, clicks domain.ClickRepository) *AnalyticsService {
	return &AnalyticsService{links: links, clicks: clicks}
}

func (s *AnalyticsService) RecordClick(ctx context.Context, click *domain.Click) error {
	if err := s.clicks.Save(ctx, click); err != nil {
		return fmt.Errorf("record click: %w", err)
	}
	return nil
}

func (s *AnalyticsService) GetAnalytics(ctx context.Context, shortCode string) (*domain.Analytics, error) {
	link, err := s.links.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, fmt.Errorf("get by short code: %w", err)
	}

	byDay, err := s.clicks.GroupByDay(ctx, link.ID)
	if err != nil {
		return nil, fmt.Errorf("get analytics: %w", err)
	}

	byMonth, err := s.clicks.GroupByMonth(ctx, link.ID)
	if err != nil {
		return nil, fmt.Errorf("get analytics: %w", err)
	}

	byUA, err := s.clicks.GroupByUserAgent(ctx, link.ID)
	if err != nil {
		return nil, fmt.Errorf("get analytics: %w", err)
	}

	recent, err := s.clicks.GetRecentByLinkID(ctx, link.ID, recentClicksLimit)
	if err != nil {
		return nil, fmt.Errorf("get analytics: %w", err)
	}

	var total int64
	for _, d := range byDay {
		total += d.Clicks
	}

	return &domain.Analytics{
		Link:         *link,
		TotalClicks:  total,
		ByDay:        byDay,
		ByMonth:      byMonth,
		ByUserAgent:  byUA,
		RecentClicks: recent,
	}, nil
}
