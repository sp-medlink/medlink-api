BEGIN;

DROP INDEX IF EXISTS idx_doctors_verification_status;

ALTER TABLE doctors
    DROP COLUMN IF EXISTS rejection_reason,
    DROP COLUMN IF EXISTS verified_at,
    DROP COLUMN IF EXISTS verified_by,
    DROP COLUMN IF EXISTS verification_status,
    DROP COLUMN IF EXISTS license_expires_at,
    DROP COLUMN IF EXISTS license_issued_at,
    DROP COLUMN IF EXISTS license_country,
    DROP COLUMN IF EXISTS license_number;

COMMIT;
