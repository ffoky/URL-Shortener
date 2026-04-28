package domain

import (
	"net/url"
	"regexp"
	"time"
)

var shortCodeRegexp = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

type Link struct {
	ID          int64
	ShortCode   string
	OriginalURL string
	IsCustom    bool
	CreatedAt   time.Time
	ExpiresAt   *time.Time
}

type LinkInput struct {
	OriginalURL string
	CustomCode  string
	ExpiresAt   *time.Time
}

func (l *Link) Validate() error {
	if l.OriginalURL == "" {
		return ErrInvalidURL
	}
	u, err := url.ParseRequestURI(l.OriginalURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ErrInvalidURL
	}
	if l.ShortCode != "" && !shortCodeRegexp.MatchString(l.ShortCode) {
		return ErrInvalidShortCode
	}
	return nil
}
