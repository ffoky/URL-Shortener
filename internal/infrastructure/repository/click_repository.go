package repository

import (
	"URLShortener/internal/domain"
	"context"
	_ "embed"
	"fmt"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
)

//go:embed queries/click/save.sql
var sqlSaveClick string

//go:embed queries/click/get_recent_by_link_id.sql
var sqlGetRecentClicksByLinkID string

//go:embed queries/click/group_by_day.sql
var sqlGroupClicksByDay string

//go:embed queries/click/group_by_month.sql
var sqlGroupClicksByMonth string

//go:embed queries/click/group_by_user_agent.sql
var sqlGroupClicksByUserAgent string

type ClickRepositoryImpl struct {
	db *pgxdriver.Postgres
}

func NewClickRepository(db *pgxdriver.Postgres) domain.ClickRepository {
	return &ClickRepositoryImpl{db: db}
}

func (r *ClickRepositoryImpl) Save(ctx context.Context, click *domain.Click) error {
	if _, err := r.db.Exec(ctx, sqlSaveClick,
		click.LinkID,
		click.UserAgent,
		click.IPAddress,
		click.Source,
	); err != nil {
		return fmt.Errorf("save click: %w", err)
	}
	return nil
}

func (r *ClickRepositoryImpl) GetRecentByLinkID(ctx context.Context, linkID int64, limit int) ([]domain.Click, error) {
	rows, err := r.db.Query(ctx, sqlGetRecentClicksByLinkID, linkID, limit)
	if err != nil {
		return nil, fmt.Errorf("get recent clicks: %w", err)
	}
	defer rows.Close()

	var clicks []domain.Click
	for rows.Next() {
		var c domain.Click
		if err = rows.Scan(&c.ID, &c.LinkID, &c.UserAgent, &c.IPAddress, &c.Source, &c.ClickedAt); err != nil {
			return nil, fmt.Errorf("get recent clicks: scan: %w", err)
		}
		clicks = append(clicks, c)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("get recent clicks: rows: %w", err)
	}
	return clicks, nil
}

func (r *ClickRepositoryImpl) GroupByDay(ctx context.Context, linkID int64) ([]domain.DayStats, error) {
	rows, err := r.db.Query(ctx, sqlGroupClicksByDay, linkID)
	if err != nil {
		return nil, fmt.Errorf("group clicks by day: %w", err)
	}
	defer rows.Close()

	var buckets []domain.DayStats
	for rows.Next() {
		var b domain.DayStats
		if err = rows.Scan(&b.Date, &b.Clicks); err != nil {
			return nil, fmt.Errorf("group clicks by day: scan: %w", err)
		}
		buckets = append(buckets, b)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("group clicks by day: rows: %w", err)
	}
	return buckets, nil
}

func (r *ClickRepositoryImpl) GroupByMonth(ctx context.Context, linkID int64) ([]domain.MonthStats, error) {
	rows, err := r.db.Query(ctx, sqlGroupClicksByMonth, linkID)
	if err != nil {
		return nil, fmt.Errorf("group clicks by month: %w", err)
	}
	defer rows.Close()

	var buckets []domain.MonthStats
	for rows.Next() {
		var b domain.MonthStats
		if err = rows.Scan(&b.Year, &b.Month, &b.Clicks); err != nil {
			return nil, fmt.Errorf("group clicks by month: scan: %w", err)
		}
		buckets = append(buckets, b)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("group clicks by month: rows: %w", err)
	}
	return buckets, nil
}

func (r *ClickRepositoryImpl) GroupByUserAgent(ctx context.Context, linkID int64) ([]domain.UserAgentStats, error) {
	rows, err := r.db.Query(ctx, sqlGroupClicksByUserAgent, linkID)
	if err != nil {
		return nil, fmt.Errorf("group clicks by user agent: %w", err)
	}
	defer rows.Close()

	var buckets []domain.UserAgentStats
	for rows.Next() {
		var b domain.UserAgentStats
		if err = rows.Scan(&b.UserAgent, &b.Clicks); err != nil {
			return nil, fmt.Errorf("group clicks by user agent: scan: %w", err)
		}
		buckets = append(buckets, b)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("group clicks by user agent: rows: %w", err)
	}
	return buckets, nil
}
