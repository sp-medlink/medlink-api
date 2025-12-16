CREATE TABLE IF NOT EXISTS deps_admins (
    dep_id UUID NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    admin_id UUID NOT NULL REFERENCES doctors_departments(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (dep_id, admin_id)
);