BEGIN;

DROP INDEX IF EXISTS idx_prescriptions_doctor;
DROP INDEX IF EXISTS idx_prescriptions_appt;
DROP TABLE IF EXISTS prescriptions;

COMMIT;
