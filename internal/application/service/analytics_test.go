package service_test

import (
	"URLShortener/internal/application/service"
	"URLShortener/internal/domain"
	"URLShortener/test/mocks"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const (
	testClickID = int64(1)
	testRecentN = 20
)

var testClick = &domain.Click{
	ID:        testClickID,
	LinkID:    testLinkID,
	UserAgent: "Mozilla/5.0",
	IPAddress: "127.0.0.1",
	Source:    "https://referrer.com",
	ClickedAt: time.Now(),
}

var testDayStats = []domain.DayStats{
	{Date: time.Now(), Clicks: 5},
	{Date: time.Now().Add(-24 * time.Hour), Clicks: 3},
}

var testMonthStats = []domain.MonthStats{
	{Year: 2026, Month: 4, Clicks: 8},
}

var testUAStats = []domain.UserAgentStats{
	{UserAgent: "Mozilla/5.0", Clicks: 8},
}

func TestAnalyticsService_RecordClick(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	clicks := mocks.NewMockClickRepository(ctrl)

	clicks.EXPECT().
		Save(gomock.Any(), testClick).
		Return(nil)

	svc := service.NewAnalyticsService(
		mocks.NewMockLinkRepository(ctrl),
		clicks,
	)

	err := svc.RecordClick(context.Background(), testClick)
	assert.NoError(t, err)
}

func TestAnalyticsService_RecordClick_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	clicks := mocks.NewMockClickRepository(ctrl)
	errDB := errors.New("db error")

	clicks.EXPECT().
		Save(gomock.Any(), testClick).
		Return(errDB)

	svc := service.NewAnalyticsService(
		mocks.NewMockLinkRepository(ctrl),
		clicks,
	)

	err := svc.RecordClick(context.Background(), testClick)
	assert.ErrorIs(t, err, errDB)
}

func TestAnalyticsService_GetAnalytics_OK(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	clicks := mocks.NewMockClickRepository(ctrl)

	repo.EXPECT().
		GetByShortCode(gomock.Any(), testShortCode).
		Return(testLink, nil)

	clicks.EXPECT().
		GroupByDay(gomock.Any(), testLinkID).
		Return(testDayStats, nil)

	clicks.EXPECT().
		GroupByMonth(gomock.Any(), testLinkID).
		Return(testMonthStats, nil)

	clicks.EXPECT().
		GroupByUserAgent(gomock.Any(), testLinkID).
		Return(testUAStats, nil)

	clicks.EXPECT().
		GetRecentByLinkID(gomock.Any(), testLinkID, testRecentN).
		Return([]domain.Click{*testClick}, nil)

	svc := service.NewAnalyticsService(repo, clicks)
	analytics, err := svc.GetAnalytics(context.Background(), testShortCode)

	assert.NoError(t, err)
	assert.Equal(t, int64(8), analytics.TotalClicks)
	assert.Equal(t, testShortCode, analytics.Link.ShortCode)
	assert.Len(t, analytics.ByDay, 2)
	assert.Len(t, analytics.ByMonth, 1)
	assert.Len(t, analytics.ByUserAgent, 1)
	assert.Len(t, analytics.RecentClicks, 1)
}

func TestAnalyticsService_GetAnalytics_LinkNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)

	repo.EXPECT().
		GetByShortCode(gomock.Any(), testShortCode).
		Return(nil, domain.ErrLinkNotFound)

	svc := service.NewAnalyticsService(repo, mocks.NewMockClickRepository(ctrl))
	_, err := svc.GetAnalytics(context.Background(), testShortCode)

	assert.ErrorIs(t, err, domain.ErrLinkNotFound)
}
