package service_test

import (
	"URLShortener/internal/application/service"
	"URLShortener/internal/domain"
	"URLShortener/test/mocks"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const (
	testShortCode   = "abc1234"
	testOriginalURL = "https://example.com"
	testCustomCode  = "my-link"
	testLinkID      = int64(1)
)

var testLink = &domain.Link{
	ID:          testLinkID,
	ShortCode:   testShortCode,
	OriginalURL: testOriginalURL,
	IsCustom:    false,
}

var testCustomLink = &domain.Link{
	ID:          testLinkID,
	ShortCode:   testCustomCode,
	OriginalURL: testOriginalURL,
	IsCustom:    true,
}

func TestLinkService_Create_GeneratesShortCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	repo.EXPECT().
		Save(gomock.Any(), gomock.Any()).
		Return(nil)

	svc := service.NewLinkService(repo, cache)
	link, err := svc.Create(context.Background(), domain.LinkInput{
		OriginalURL: testOriginalURL,
	})

	assert.NoError(t, err)
	assert.NotEmpty(t, link.ShortCode)
	assert.Equal(t, testOriginalURL, link.OriginalURL)
	assert.False(t, link.IsCustom)
}

func TestLinkService_Create_CustomCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	repo.EXPECT().
		Save(gomock.Any(), gomock.AssignableToTypeOf(&domain.Link{})).
		DoAndReturn(func(_ context.Context, l *domain.Link) error {
			assert.Equal(t, testCustomCode, l.ShortCode)
			assert.True(t, l.IsCustom)
			return nil
		})

	svc := service.NewLinkService(repo, cache)
	link, err := svc.Create(context.Background(), domain.LinkInput{
		OriginalURL: testOriginalURL,
		CustomCode:  testCustomCode,
	})

	assert.NoError(t, err)
	assert.Equal(t, testCustomCode, link.ShortCode)
}

func TestLinkService_Create_InvalidURL(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := service.NewLinkService(
		mocks.NewMockLinkRepository(ctrl),
		mocks.NewMockLinkCache(ctrl),
	)

	_, err := svc.Create(context.Background(), domain.LinkInput{
		OriginalURL: "not-a-url",
	})

	assert.ErrorIs(t, err, domain.ErrInvalidURL)
}

func TestLinkService_Create_InvalidCustomCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := service.NewLinkService(
		mocks.NewMockLinkRepository(ctrl),
		mocks.NewMockLinkCache(ctrl),
	)

	_, err := svc.Create(context.Background(), domain.LinkInput{
		OriginalURL: testOriginalURL,
		CustomCode:  "a",
	})

	assert.ErrorIs(t, err, domain.ErrInvalidShortCode)
}

func TestLinkService_Create_ShortCodeTakenRetry(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	gomock.InOrder(
		repo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(domain.ErrShortCodeTaken),
		repo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(domain.ErrShortCodeTaken),
		repo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil),
	)

	svc := service.NewLinkService(repo, cache)
	link, err := svc.Create(context.Background(), domain.LinkInput{
		OriginalURL: testOriginalURL,
	})

	assert.NoError(t, err)
	assert.NotNil(t, link)
}

func TestLinkService_Create_ShortCodeTakenExhausted(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	repo.EXPECT().
		Save(gomock.Any(), gomock.Any()).
		Return(domain.ErrShortCodeTaken).
		Times(5)

	svc := service.NewLinkService(repo, cache)
	_, err := svc.Create(context.Background(), domain.LinkInput{
		OriginalURL: testOriginalURL,
	})

	assert.Error(t, err)
}

func TestLinkService_Resolve_CacheHit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	cache.EXPECT().
		Get(gomock.Any(), testShortCode).
		Return(testLink, nil)

	svc := service.NewLinkService(repo, cache)
	link, err := svc.Resolve(context.Background(), testShortCode)

	assert.NoError(t, err)
	assert.Equal(t, testShortCode, link.ShortCode)
}

func TestLinkService_Resolve_CacheMiss(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	cache.EXPECT().
		Get(gomock.Any(), testShortCode).
		Return(nil, domain.ErrLinkNotFound)

	repo.EXPECT().
		GetByShortCode(gomock.Any(), testShortCode).
		Return(testLink, nil)

	cache.EXPECT().
		Set(gomock.Any(), testLink).
		Return(nil)

	svc := service.NewLinkService(repo, cache)
	link, err := svc.Resolve(context.Background(), testShortCode)

	assert.NoError(t, err)
	assert.Equal(t, testShortCode, link.ShortCode)
}

func TestLinkService_Resolve_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	cache.EXPECT().
		Get(gomock.Any(), testShortCode).
		Return(nil, domain.ErrLinkNotFound)

	repo.EXPECT().
		GetByShortCode(gomock.Any(), testShortCode).
		Return(nil, domain.ErrLinkNotFound)

	svc := service.NewLinkService(repo, cache)
	_, err := svc.Resolve(context.Background(), testShortCode)

	assert.ErrorIs(t, err, domain.ErrLinkNotFound)
}

func TestLinkService_Resolve_Expired(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	expired := time.Now().Add(-time.Hour)
	expiredLink := &domain.Link{
		ID:          testLinkID,
		ShortCode:   testShortCode,
		OriginalURL: testOriginalURL,
		ExpiresAt:   &expired,
	}

	cache.EXPECT().
		Get(gomock.Any(), testShortCode).
		Return(nil, domain.ErrLinkNotFound)

	repo.EXPECT().
		GetByShortCode(gomock.Any(), testShortCode).
		Return(expiredLink, nil)

	svc := service.NewLinkService(repo, cache)
	_, err := svc.Resolve(context.Background(), testShortCode)

	assert.ErrorIs(t, err, domain.ErrLinkExpired)
}

func TestLinkService_Delete_OK(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	repo.EXPECT().
		GetByShortCode(gomock.Any(), testShortCode).
		Return(testLink, nil)

	repo.EXPECT().
		Delete(gomock.Any(), testLinkID).
		Return(nil)

	cache.EXPECT().
		Delete(gomock.Any(), testShortCode).
		Return(nil)

	svc := service.NewLinkService(repo, cache)
	err := svc.Delete(context.Background(), testShortCode)

	assert.NoError(t, err)
}

func TestLinkService_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockLinkRepository(ctrl)
	cache := mocks.NewMockLinkCache(ctrl)

	repo.EXPECT().
		GetByShortCode(gomock.Any(), testShortCode).
		Return(nil, domain.ErrLinkNotFound)

	svc := service.NewLinkService(repo, cache)
	err := svc.Delete(context.Background(), testShortCode)

	assert.ErrorIs(t, err, domain.ErrLinkNotFound)
}
