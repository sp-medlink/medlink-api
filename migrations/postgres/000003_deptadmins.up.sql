BEGIN;

CREATE TABLE IF NOT EXISTS depts_admins (
    dept_id UUID NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    admin_id UUID NOT NULL REFERENCES doctors_departments(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (dept_id, admin_id)
);

INSERT INTO roles (id, name, description) VALUES (5, 'dept-admin', 'department admin role') ON CONFLICT DO NOTHING;

COMMIT;