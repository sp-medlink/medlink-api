BEGIN;

ALTER TABLE appointments
    ADD COLUMN status TEXT NOT NULL DEFAULT 'scheduled'
        CHECK (status IN ('scheduled','confirmed','in_progress','completed','cancelled','no_show')),
    ADD COLUMN cancellation_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN cancelled_by UUID REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_appointments_status ON appointments(status);

COMMIT;
