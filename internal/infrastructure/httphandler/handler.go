package httphandler

import (
	"URLShortener/internal/domain"
	"context"
	"errors"
	"github.com/wb-go/wbf/zlog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	links     domain.LinkService
	analytics domain.AnalyticsService
}

func New(links domain.LinkService, analytics domain.AnalyticsService) *Handler {
	return &Handler{links: links, analytics: analytics}
}

func (h *Handler) CreateLink(c *gin.Context) {
	var req CreateLinkJSONRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	input := domain.LinkInput{
		OriginalURL: req.OriginalUrl,
		ExpiresAt:   req.ExpiresAt,
	}
	if req.CustomCode != nil {
		input.CustomCode = *req.CustomCode
	}

	link, err := h.links.Create(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidURL),
			errors.Is(err, domain.ErrInvalidShortCode):
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		case errors.Is(err, domain.ErrShortCodeTaken):
			c.JSON(http.StatusConflict, ErrorResponse{Error: err.Error()})
		default:
			zlog.Logger.Error().Err(err).Msg("internal error")
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, linkToResponse(link))
}

func (h *Handler) RedirectLink(c *gin.Context, shortCode string) {
	link, err := h.links.Resolve(c.Request.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrLinkNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		case errors.Is(err, domain.ErrLinkExpired):
			c.JSON(http.StatusGone, ErrorResponse{Error: err.Error()})
		default:
			zlog.Logger.Error().Err(err).Msg("internal error")
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
		}
		return
	}

	click := &domain.Click{
		LinkID:    link.ID,
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.ClientIP(),
		Source:    c.GetHeader("Referer"),
	}
	go func() {
		_ = h.analytics.RecordClick(context.Background(), click)
	}()

	c.Redirect(http.StatusMovedPermanently, link.OriginalURL)
}

func (h *Handler) GetAnalytics(c *gin.Context, shortCode string) {
	analytics, err := h.analytics.GetAnalytics(c.Request.Context(), shortCode)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrLinkNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		default:
			zlog.Logger.Error().Err(err).Msg("internal error")
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, analyticsToResponse(analytics))
}

func (h *Handler) DeleteLink(c *gin.Context, shortCode string) {
	if err := h.links.Delete(c.Request.Context(), shortCode); err != nil {
		switch {
		case errors.Is(err, domain.ErrLinkNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		default:
			zlog.Logger.Error().Err(err).Msg("internal error")
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
		}
		return
	}

	c.Status(http.StatusNoContent)
}
