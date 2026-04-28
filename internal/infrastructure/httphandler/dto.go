package httphandler

import "URLShortener/internal/domain"

func linkToResponse(l *domain.Link) LinkResponse {
	return LinkResponse{
		Id:          l.ID,
		ShortCode:   l.ShortCode,
		OriginalUrl: l.OriginalURL,
		IsCustom:    l.IsCustom,
		CreatedAt:   l.CreatedAt,
		ExpiresAt:   l.ExpiresAt,
	}
}

func analyticsToResponse(a *domain.Analytics) AnalyticsResponse {
	byDay := make([]DayStats, len(a.ByDay))
	for i, d := range a.ByDay {
		byDay[i] = DayStats{Date: d.Date, Clicks: d.Clicks}
	}

	byMonth := make([]MonthStats, len(a.ByMonth))
	for i, m := range a.ByMonth {
		byMonth[i] = MonthStats{Year: m.Year, Month: m.Month, Clicks: m.Clicks}
	}

	byUA := make([]UserAgentStats, len(a.ByUserAgent))
	for i, u := range a.ByUserAgent {
		byUA[i] = UserAgentStats{UserAgent: u.UserAgent, Clicks: u.Clicks}
	}

	recent := make([]ClickResponse, len(a.RecentClicks))
	for i, cl := range a.RecentClicks {
		var src *string
		if cl.Source != "" {
			s := cl.Source
			src = &s
		}
		recent[i] = ClickResponse{
			Id:        cl.ID,
			UserAgent: cl.UserAgent,
			IpAddress: cl.IPAddress,
			Source:    src,
			ClickedAt: cl.ClickedAt,
		}
	}

	return AnalyticsResponse{
		Link:         linkToResponse(&a.Link),
		TotalClicks:  a.TotalClicks,
		ByDay:        byDay,
		ByMonth:      byMonth,
		ByUserAgent:  byUA,
		RecentClicks: recent,
	}
}
