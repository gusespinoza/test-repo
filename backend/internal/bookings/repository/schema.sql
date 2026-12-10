ALTER TABLE events
    ADD COLUMN IF NOT EXISTS sold INTEGER NOT NULL DEFAULT 0;

ALTER TABLE events
    DROP CONSTRAINT IF EXISTS events_sold_nonnegative;

ALTER TABLE events
    ADD CONSTRAINT events_sold_nonnegative CHECK (sold >= 0);

CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES auth_users(id) ON DELETE CASCADE,
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE RESTRICT,
    ticket_type_id UUID NOT NULL REFERENCES ticket_types(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    status TEXT NOT NULL CHECK (status IN ('pending', 'confirmed', 'cancelled')),
    idempotency_key TEXT NOT NULL CHECK (length(trim(idempotency_key)) BETWEEN 1 AND 200),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, idempotency_key)
);

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

ALTER TABLE orders
    ADD COLUMN IF NOT EXISTS ticket_type_id UUID REFERENCES ticket_types(id) ON DELETE RESTRICT;

UPDATE orders AS o
SET ticket_type_id = tt.id
FROM ticket_types AS tt
WHERE o.ticket_type_id IS NULL
  AND tt.event_id = o.event_id
  AND tt.name = 'General';

ALTER TABLE orders
    ALTER COLUMN ticket_type_id SET NOT NULL;

CREATE INDEX IF NOT EXISTS orders_user_created_at_idx
    ON orders (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS orders_event_status_idx
    ON orders (event_id, status);

CREATE INDEX IF NOT EXISTS orders_ticket_type_status_idx
    ON orders (ticket_type_id, status);
