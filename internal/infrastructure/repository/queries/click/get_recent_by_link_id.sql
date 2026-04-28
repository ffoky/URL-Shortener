SELECT id, link_id, user_agent, ip_address, source, clicked_at
FROM clicks
WHERE link_id = $1
ORDER BY clicked_at DESC
LIMIT $2;