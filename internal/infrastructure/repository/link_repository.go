package repository

import (
	"URLShortener/internal/domain"
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
)

//go:embed queries/link/save.sql
var sqlSaveLink string

//go:embed queries/link/get_by_short_code.sql
var sqlGetLinkByShortCode string

//go:embed queries/link/get_by_id.sql
var sqlGetLinkByID string

//go:embed queries/link/delete.sql
var sqlDeleteLink string

type LinkRepositoryImpl struct {
	db *pgxdriver.Postgres
}

func NewLinkRepository(db *pgxdriver.Postgres) domain.LinkRepository {
	return &LinkRepositoryImpl{db: db}
}

func (r *LinkRepositoryImpl) Save(ctx context.Context, link *domain.Link) error {
	err := r.db.QueryRow(ctx, sqlSaveLink,
		link.ShortCode,
		link.OriginalURL,
		link.IsCustom,
		link.ExpiresAt,
	).Scan(&link.ID, &link.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrShortCodeTaken
		}
		return fmt.Errorf("save link: %w", err)
	}
	return nil
}

func (r *LinkRepositoryImpl) GetByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {
	row := r.db.QueryRow(ctx, sqlGetLinkByShortCode, shortCode)
	link, err := scanLink(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrLinkNotFound
		}
		return nil, fmt.Errorf("get link by short code: %w", err)
	}
	return link, nil
}

func (r *LinkRepositoryImpl) GetByID(ctx context.Context, id int64) (*domain.Link, error) {
	row := r.db.QueryRow(ctx, sqlGetLinkByID, id)
	link, err := scanLink(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrLinkNotFound
		}
		return nil, fmt.Errorf("get link by id: %w", err)
	}
	return link, nil
}

func (r *LinkRepositoryImpl) Delete(ctx context.Context, id int64) error {
	if _, err := r.db.Exec(ctx, sqlDeleteLink, id); err != nil {
		return fmt.Errorf("delete link: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanLink(s scanner) (*domain.Link, error) {
	link := &domain.Link{}
	if err := s.Scan(
		&link.ID,
		&link.ShortCode,
		&link.OriginalURL,
		&link.IsCustom,
		&link.CreatedAt,
		&link.ExpiresAt,
	); err != nil {
		return nil, fmt.Errorf("scan: %w", err)
	}
	return link, nil
}
