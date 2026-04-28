SELECT
    DATE_TRUNC('day', clicked_at) AS date,
    COUNT(*) AS clicks
FROM clicks
WHERE link_id = $1
GROUP BY date
ORDER BY date DESC;