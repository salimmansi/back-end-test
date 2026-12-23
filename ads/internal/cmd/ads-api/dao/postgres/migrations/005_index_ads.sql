-- Lets the title index serve ILIKE '%...%' searches.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- The ads list, newest first, for everyone and for one owner.
CREATE INDEX ads_created_at_id_idx ON ads (created_at DESC, id DESC);
CREATE INDEX ads_user_id_created_at_id_idx ON ads (user_id, created_at DESC, id DESC);
CREATE INDEX ads_title_trgm_idx ON ads USING gin (title gin_trgm_ops);
