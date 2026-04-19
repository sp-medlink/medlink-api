BEGIN;

CREATE TABLE IF NOT EXISTS req_status_types (
    id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO req_status_types (id, name) VALUES (1, 'approved'),
                                               (2, 'rejected') ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS org_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    avatar_path TEXT NOT NULL DEFAULT '',
    name TEXT UNIQUE NOT NULL,
    uin TEXT UNIQUE NOT NULL,
    address TEXT NOT NULL,
    phone_number TEXT UNIQUE NOT NULL,
    launch_date DATE NOT NULL,
    working_hours TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS or_statuses (
    request_id UUID PRIMARY KEY REFERENCES org_requests(id) ON DELETE CASCADE,
    admin_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status_id INTEGER NOT NULL REFERENCES req_status_types(id),
    comments TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS dd_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    doctor_id UUID NOT NULL REFERENCES doctors(id) ON DELETE CASCADE,
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    position TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    appt_duration_in_minutes INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ddr_statuses (
    request_id UUID PRIMARY KEY REFERENCES dd_requests(id) ON DELETE CASCADE,
    status_id INTEGER NOT NULL REFERENCES req_status_types(id),
    comments TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMIT;