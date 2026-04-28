SELECT
    EXTRACT(YEAR FROM clicked_at)::INT  AS year,
    EXTRACT(MONTH FROM clicked_at)::INT AS month,
    COUNT(*) AS clicks
FROM clicks
WHERE link_id = $1
GROUP BY year, month
ORDER BY year DESC, month DESC;