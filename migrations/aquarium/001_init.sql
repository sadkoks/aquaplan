CREATE TABLE IF NOT EXISTS tanks (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    name TEXT NOT NULL,
    volume_liters DOUBLE PRECISION NOT NULL,
    tank_type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS tanks_owner_idx ON tanks (owner_id);
