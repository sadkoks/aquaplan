CREATE TABLE IF NOT EXISTS tanks (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    name TEXT NOT NULL,
    volume_liters DOUBLE PRECISION NOT NULL,
    tank_type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS tanks_owner_idx ON tanks (owner_id);

CREATE TABLE IF NOT EXISTS inhabitants (
    id TEXT PRIMARY KEY,
    tank_id TEXT NOT NULL REFERENCES tanks(id) ON DELETE CASCADE,
    species TEXT NOT NULL,
    count INT NOT NULL,
    notes TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS inhabitants_tank_idx ON inhabitants (tank_id);

CREATE TABLE IF NOT EXISTS water_parameters (
    id TEXT PRIMARY KEY,
    tank_id TEXT NOT NULL REFERENCES tanks(id) ON DELETE CASCADE,
    measured_at TIMESTAMPTZ NOT NULL,
    ph DOUBLE PRECISION,
    temperature_c DOUBLE PRECISION,
    ammonia DOUBLE PRECISION,
    nitrite DOUBLE PRECISION,
    nitrate DOUBLE PRECISION,
    kh DOUBLE PRECISION,
    gh DOUBLE PRECISION
);

CREATE INDEX IF NOT EXISTS water_parameters_tank_idx ON water_parameters (tank_id, measured_at DESC);
