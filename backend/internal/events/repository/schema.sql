CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL CHECK (length(trim(title)) > 0),
    description TEXT NOT NULL DEFAULT '',
    venue TEXT NOT NULL,
    starts_at TIMESTAMPTZ NOT NULL,
    capacity INTEGER NOT NULL,
    price NUMERIC(12, 2) NOT NULL DEFAULT 0,
    sold INTEGER NOT NULL DEFAULT 0 CONSTRAINT events_sold_nonnegative CHECK (sold >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE events DROP CONSTRAINT IF EXISTS events_capacity_check;
ALTER TABLE events ADD CONSTRAINT events_capacity_check CHECK (capacity > 0);

ALTER TABLE events ADD COLUMN IF NOT EXISTS price NUMERIC NOT NULL DEFAULT 0;
ALTER TABLE events ALTER COLUMN price TYPE NUMERIC(12, 2) USING price::numeric;
ALTER TABLE events DROP CONSTRAINT IF EXISTS events_price_nonnegative;
ALTER TABLE events ADD CONSTRAINT events_price_nonnegative CHECK (price >= 0);
ALTER TABLE events ADD COLUMN IF NOT EXISTS sold INTEGER NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS ticket_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL CHECK (length(trim(name)) > 0),
    price INTEGER NOT NULL CHECK (price >= 0),
    capacity INTEGER NOT NULL CHECK (capacity > 0),
    sold INTEGER NOT NULL DEFAULT 0 CHECK (sold >= 0 AND sold <= capacity),
    UNIQUE (event_id, name)
);

INSERT INTO ticket_types (event_id, name, price, capacity, sold)
SELECT id, 'General', GREATEST(0, ROUND(price)::INTEGER), capacity, sold
FROM events
WHERE NOT EXISTS (SELECT 1 FROM ticket_types);

CREATE INDEX IF NOT EXISTS ticket_types_event_id_idx
    ON ticket_types (event_id, id);

CREATE INDEX IF NOT EXISTS events_starts_at_id_idx
    ON events (starts_at, id);
