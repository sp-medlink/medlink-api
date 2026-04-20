BEGIN;

DROP INDEX IF EXISTS idx_appointments_status;

ALTER TABLE appointments
    DROP COLUMN IF EXISTS cancelled_by,
    DROP COLUMN IF EXISTS cancellation_reason,
    DROP COLUMN IF EXISTS status;

COMMIT;
