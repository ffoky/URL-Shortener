package service

import (
	"URLShortener/internal/domain"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

const (
	defaultShortCodeLen = 7
	maxRetries          = 5
	base62Chars         = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

type LinkService struct {
	links domain.LinkRepository
	cache domain.LinkCache
}

func NewLinkService(links domain.LinkRepository, cache domain.LinkCache) *LinkService {
	return &LinkService{links: links, cache: cache}
}

type CreateLinkInput struct {
	OriginalURL string
	CustomCode  string
	ExpiresAt   *time.Time
}

func (s *LinkService) Create(ctx context.Context, input domain.LinkInput) (*domain.Link, error) {
	link := &domain.Link{
		OriginalURL: input.OriginalURL,
		ShortCode:   input.CustomCode,
		IsCustom:    input.CustomCode != "",
		ExpiresAt:   input.ExpiresAt,
	}

	if err := link.Validate(); err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}

	if link.IsCustom {
		if err := s.links.Save(ctx, link); err != nil {
			return nil, fmt.Errorf("create link: %w", err)
		}
		return link, nil
	}

	for range maxRetries {
		link.ShortCode = generateShortCode(defaultShortCodeLen)
		err := s.links.Save(ctx, link)
		if err == nil {
			return link, nil
		}
		if !errors.Is(err, domain.ErrShortCodeTaken) {
			return nil, fmt.Errorf("create link: %w", err)
		}
	}

	return nil, fmt.Errorf("create link: failed after %d attempts", maxRetries)
}

func (s *LinkService) Resolve(ctx context.Context, shortCode string) (*domain.Link, error) {
	if cached, err := s.cache.Get(ctx, shortCode); err == nil {
		return cached, nil
	}

	link, err := s.links.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, fmt.Errorf("get by short code: %w", err)
	}

	if link.ExpiresAt != nil && time.Now().After(*link.ExpiresAt) {
		return nil, domain.ErrLinkExpired
	}

	_ = s.cache.Set(ctx, link)

	return link, nil
}

func (s *LinkService) Delete(ctx context.Context, shortCode string) error {
	link, err := s.links.GetByShortCode(ctx, shortCode)
	if err != nil {
		return fmt.Errorf("get by short code: %w", err)
	}

	if err = s.links.Delete(ctx, link.ID); err != nil {
		return fmt.Errorf("delete link: %w", err)
	}

	_ = s.cache.Delete(ctx, shortCode)

	return nil
}

func generateShortCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = base62Chars[rand.IntN(len(base62Chars))]
	}
	return string(b)
}
