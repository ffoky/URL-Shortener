SELECT id, short_code, original_url, is_custom, created_at, expires_at
FROM links
WHERE short_code = $1;