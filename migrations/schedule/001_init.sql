CREATE TABLE IF NOT EXISTS care_schedules (
    id TEXT PRIMARY KEY,
    tank_id TEXT NOT NULL,
    kind TEXT NOT NULL,
    interval_hours INT NOT NULL,
    next_due_at TIMESTAMPTZ NOT NULL,
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS care_schedules_tank_idx ON care_schedules (tank_id);

CREATE TABLE IF NOT EXISTS care_tasks (
    id TEXT PRIMARY KEY,
    schedule_id TEXT NOT NULL,
    tank_id TEXT NOT NULL,
    kind TEXT NOT NULL,
    due_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL,
    completed_at TIMESTAMPTZ,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS care_tasks_tank_idx ON care_tasks (tank_id, due_at);
CREATE INDEX IF NOT EXISTS care_tasks_status_idx ON care_tasks (status, due_at);
