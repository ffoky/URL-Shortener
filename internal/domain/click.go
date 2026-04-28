package domain

import "time"

type Click struct {
	ID        int64
	LinkID    int64
	UserAgent string
	IPAddress string
	Source    string
	ClickedAt time.Time
}
