CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL CHECK (length(trim(title)) > 0),
    description TEXT NOT NULL DEFAULT '',
    venue TEXT NOT NULL,
    starts_at TIMESTAMPTZ NOT NULL,
    capacity INTEGER NOT NULL,
    price NUMERIC NOT NULL DEFAULT 0,
    sold INTEGER NOT NULL DEFAULT 0 CONSTRAINT events_sold_nonnegative CHECK (sold >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE events DROP CONSTRAINT IF EXISTS events_capacity_check;
ALTER TABLE events ADD CONSTRAINT events_capacity_check CHECK (capacity > 0);

ALTER TABLE events ADD COLUMN IF NOT EXISTS price NUMERIC NOT NULL DEFAULT 0;
ALTER TABLE events ALTER COLUMN price TYPE NUMERIC USING price::numeric;
ALTER TABLE events DROP CONSTRAINT IF EXISTS events_price_nonnegative;
ALTER TABLE events ADD CONSTRAINT events_price_nonnegative CHECK (price >= 0);

CREATE INDEX IF NOT EXISTS events_starts_at_id_idx
    ON events (starts_at, id);
