BEGIN;

ALTER TABLE doctors
    ADD COLUMN license_number TEXT NOT NULL DEFAULT '',
    ADD COLUMN license_country TEXT NOT NULL DEFAULT '',
    ADD COLUMN license_issued_at DATE,
    ADD COLUMN license_expires_at DATE,
    ADD COLUMN verification_status TEXT NOT NULL DEFAULT 'pending'
        CHECK (verification_status IN ('pending', 'approved', 'rejected', 'revoked')),
    ADD COLUMN verified_by UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN verified_at TIMESTAMPTZ,
    ADD COLUMN rejection_reason TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_doctors_verification_status ON doctors(verification_status);

COMMIT;
