SELECT
    user_agent,
    COUNT(*) AS clicks
FROM clicks
WHERE link_id = $1
GROUP BY user_agent
ORDER BY clicks DESC;