-- One row per ad created through POST /ads, to enforce the publication quota. It is not linked to ads on purpose: deleting an ad does not give its slot back.
CREATE TABLE ad_publications (
    user_id      UUID        NOT NULL,
    published_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX ad_publications_user_id_published_at_idx ON ad_publications (user_id, published_at);
