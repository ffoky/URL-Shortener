package domain

import "time"

type Analytics struct {
	Link         Link
	TotalClicks  int64
	ByDay        []DayStats
	ByMonth      []MonthStats
	ByUserAgent  []UserAgentStats
	RecentClicks []Click
}

type DayStats struct {
	Date   time.Time
	Clicks int64
}

type MonthStats struct {
	Year   int
	Month  int
	Clicks int64
}

type UserAgentStats struct {
	UserAgent string
	Clicks    int64
}
