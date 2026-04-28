INSERT INTO links (short_code, original_url, is_custom, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING id, created_at;