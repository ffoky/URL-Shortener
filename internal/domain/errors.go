package domain

import "errors"

var (
	ErrLinkNotFound     = errors.New("link not found")
	ErrShortCodeTaken   = errors.New("short code already taken")
	ErrInvalidURL       = errors.New("invalid url")
	ErrInvalidShortCode = errors.New("invalid short code")
	ErrLinkExpired      = errors.New("link expired")
)
