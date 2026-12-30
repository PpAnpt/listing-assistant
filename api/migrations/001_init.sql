CREATE TABLE IF NOT EXISTS listings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status TEXT NOT NULL DEFAULT 'reviewing',
    ai_category TEXT NOT NULL DEFAULT 'other',
    ai_mode TEXT NOT NULL,
    model_name TEXT,
    prompt_version TEXT,
    latency_ms INTEGER,
    final_title TEXT NOT NULL DEFAULT '',
    final_description TEXT NOT NULL DEFAULT '',
    seconds_spent INTEGER,
    fields_edited INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    confirmed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS claims (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id UUID NOT NULL REFERENCES listings(id),
    position INTEGER NOT NULL,
    field TEXT NOT NULL,
    value TEXT,
    source TEXT NOT NULL,
    evidence TEXT,
    final_value TEXT,
    review_status TEXT NOT NULL DEFAULT 'pending'
);
