BEGIN;

CREATE TABLE IF NOT EXISTS depts_admins (
    doctor_dept_id UUID PRIMARY KEY REFERENCES doctors_departments(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO roles (id, name, description) VALUES (5, 'dept-admin', 'department admin role') ON CONFLICT DO NOTHING;

COMMIT;