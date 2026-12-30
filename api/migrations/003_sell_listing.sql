ALTER TABLE listings
    ADD COLUMN IF NOT EXISTS owner_id UUID REFERENCES users(id),
    ADD COLUMN IF NOT EXISTS photo_data BYTEA,
    ADD COLUMN IF NOT EXISTS photo_content_type TEXT,
    ADD COLUMN IF NOT EXISTS price_baht INTEGER,
    ADD COLUMN IF NOT EXISTS market_status TEXT NOT NULL DEFAULT 'unpublished',
    ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS listings_owner_id_idx ON listings(owner_id);
