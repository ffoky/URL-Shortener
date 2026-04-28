-- +goose Up
CREATE TABLE links (
                       id           BIGSERIAL PRIMARY KEY,
                       short_code   VARCHAR(32) NOT NULL UNIQUE,
                       original_url TEXT NOT NULL,
                       is_custom    BOOLEAN NOT NULL DEFAULT FALSE,
                       created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                       expires_at   TIMESTAMPTZ
);

CREATE INDEX idx_links_created_at ON links (created_at DESC);


CREATE TABLE clicks (
                        id          BIGSERIAL PRIMARY KEY,
                        link_id     BIGINT NOT NULL REFERENCES links(id) ON DELETE CASCADE,
                        user_agent  TEXT NOT NULL DEFAULT '',
                        ip_address  TEXT NOT NULL DEFAULT '',
                        source     TEXT NOT NULL DEFAULT '',
                        clicked_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_clicks_link_id ON clicks (link_id);
CREATE INDEX idx_clicks_link_id_clicked_at ON clicks (link_id, clicked_at DESC);
CREATE INDEX idx_clicks_clicked_at ON clicks (clicked_at);
-- +goose Down
DROP TABLE links;

DROP TABLE clicks;