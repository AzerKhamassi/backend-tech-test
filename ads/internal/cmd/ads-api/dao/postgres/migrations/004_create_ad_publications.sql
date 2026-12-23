-- One row per ad published through POST /ads, to enforce the publishing quota.
-- It is separate from ads so that deleting an ad does not free a slot, and that imported ads do not count.
CREATE TABLE ad_publications (
    id           BIGSERIAL   PRIMARY KEY,
    user_id      UUID        NOT NULL,
    published_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX ad_publications_user_id_published_at_idx ON ad_publications (user_id, published_at);
