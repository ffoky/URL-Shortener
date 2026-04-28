package cache

import (
	"URLShortener/internal/domain"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	wbfredis "github.com/wb-go/wbf/redis"
)

const cacheTTL = 24 * time.Hour

type linkDTO struct {
	ID          int64      `json:"id"`
	ShortCode   string     `json:"short_code"`
	OriginalURL string     `json:"original_url"`
	IsCustom    bool       `json:"is_custom"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type LinkCacheImpl struct {
	client *wbfredis.Client
}

func NewLinkCache(client *wbfredis.Client) domain.LinkCache {
	return &LinkCacheImpl{client: client}
}

func (c *LinkCacheImpl) Get(ctx context.Context, shortCode string) (*domain.Link, error) {
	val, err := c.client.Get(ctx, cacheKey(shortCode))
	if err != nil {
		if errors.Is(err, wbfredis.NoMatches) {
			return nil, domain.ErrLinkNotFound
		}
		return nil, fmt.Errorf("cache get: %w", err)
	}

	var dto linkDTO
	if err = json.Unmarshal([]byte(val), &dto); err != nil {
		return nil, fmt.Errorf("cache get: unmarshal: %w", err)
	}

	return fromDTO(dto), nil
}

func (c *LinkCacheImpl) Set(ctx context.Context, link *domain.Link) error {
	data, err := json.Marshal(toDTO(link))
	if err != nil {
		return fmt.Errorf("cache set: marshal: %w", err)
	}

	if err = c.client.SetWithExpiration(ctx, cacheKey(link.ShortCode), string(data), cacheTTL); err != nil {
		return fmt.Errorf("cache set: %w", err)
	}

	return nil
}

func (c *LinkCacheImpl) Delete(ctx context.Context, shortCode string) error {
	if err := c.client.Del(ctx, cacheKey(shortCode)); err != nil {
		return fmt.Errorf("cache delete: %w", err)
	}
	return nil
}

func toDTO(l *domain.Link) linkDTO {
	return linkDTO{
		ID:          l.ID,
		ShortCode:   l.ShortCode,
		OriginalURL: l.OriginalURL,
		IsCustom:    l.IsCustom,
		CreatedAt:   l.CreatedAt,
		ExpiresAt:   l.ExpiresAt,
	}
}

func fromDTO(d linkDTO) *domain.Link {
	return &domain.Link{
		ID:          d.ID,
		ShortCode:   d.ShortCode,
		OriginalURL: d.OriginalURL,
		IsCustom:    d.IsCustom,
		CreatedAt:   d.CreatedAt,
		ExpiresAt:   d.ExpiresAt,
	}
}

func cacheKey(shortCode string) string {
	return "link:" + shortCode
}
