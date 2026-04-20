-- =============================================================================
-- Medlink development seed
-- =============================================================================
-- Populates the database with a realistic mock dataset for local development.
-- Safe to re-run: it TRUNCATEs every data table except `roles` (which is seeded
-- by migration 000001) and re-inserts everything from scratch.
--
-- Usage (run after `./entrypoint.sh` has applied migrations):
--
--   # Host-side psql:
--   source .env && \
--   psql "postgresql://$PG_USER:$PG_PASS@$PG_HOST:$PG_PORT/$PG_DB?sslmode=disable" \
--     -f ./seeds/dev_seed.sql
--
--   # Or through the Docker container:
--   docker compose exec -T postgres \
--     psql -U "$PG_USER" -d "$PG_DB" < ./seeds/dev_seed.sql
--
-- All mock users share the login password: `password123`
-- Login endpoint: POST /user/login with { email_or_phone_or_iin, password }
--
-- Well-known accounts:
--
--   Platform admin   daulet.syzdykov@medlink.test       (roles: user, admin)
--   Org admin        aigerim.zhanibek@almaty-central.test
--   Dept admin       nurlan.aitbay@almaty-central.test  (cardiology head)
--   Approved doctor  gulnara.sultanova@almaty-central.test
--   Pending doctor   aigerim.tolegenova@pending.test
--   Rejected doctor  ruslan.bekmuhambet@rejected.test
--   Patient          arman.bekov@patient.test
--
-- UUID conventions (so tests can bookmark known rows):
--   users              aaaaaaaa-aaaa-aaaa-aaaa-0000000000XX   (01..37)
--   organizations      bbbbbbbb-bbbb-bbbb-bbbb-0000000000XX   (01..03)
--   departments        cccccccc-cccc-cccc-cccc-0000000000XX   (01..12)
--   doctors            dddddddd-dddd-dddd-dddd-0000000000XX   (XX = owning user id)
--   doctors_departments eeeeeeee-eeee-eeee-eeee-0000000000XX  (01..25)
--   chats              ffffffff-cccc-cccc-cccc-0000000000XX   (01..08)
--   (schedules, appointments, messages, attachments use gen_random_uuid)
--
-- Weekday convention follows Go's time.Weekday: 0=Sun, 1=Mon, ..., 6=Sat.
-- =============================================================================

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- -----------------------------------------------------------------------------
-- Reset
-- -----------------------------------------------------------------------------
-- Truncating users + organizations cascades through every downstream table
-- (users_roles, orgs_admins, departments, doctors, doctors_departments,
--  doctors_schedule, appointments, chats, chat_messages, message_attachments)
-- because every FK is ON DELETE CASCADE. `roles` is left intact.
TRUNCATE TABLE users, organizations RESTART IDENTITY CASCADE;

-- -----------------------------------------------------------------------------
-- Precompute the bcrypt hash once (cost 10 ≈ 30ms, so 37 rows stays snappy).
-- Go's x/crypto/bcrypt accepts the $2a$ prefix produced by pgcrypto.
-- -----------------------------------------------------------------------------
CREATE TEMP TABLE _pw AS SELECT crypt('password123', gen_salt('bf', 10)) AS hash;

-- =============================================================================
-- USERS
-- =============================================================================
INSERT INTO users (id, avatar_path, first_name, last_name, iin, phone_number,
                   email, password, birth_date, gender, address)
SELECT v.id, v.avatar_path, v.first_name, v.last_name, v.iin, v.phone_number,
       v.email, pw.hash, v.birth_date, v.gender, v.address
FROM (VALUES
    -- Platform admin (01)
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000001'::uuid, '', 'Daulet',    'Syzdykov',
       '800101300011', '+77010000001', 'daulet.syzdykov@medlink.test',
       '1980-01-01'::date, 'male',   'Almaty, Dostyk Ave 1'),

    -- Org admins (02..07) -- two per organization
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000002'::uuid, '', 'Aigerim',   'Zhanibek',
       '850202300012', '+77010000002', 'aigerim.zhanibek@almaty-central.test',
       '1985-02-02', 'female', 'Almaty, Abay Ave 12'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000003'::uuid, '', 'Timur',     'Orazov',
       '870303300013', '+77010000003', 'timur.orazov@almaty-central.test',
       '1987-03-03', 'male',   'Almaty, Satpayev St 7'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000004'::uuid, '', 'Dinara',    'Seitova',
       '880404300014', '+77010000004', 'dinara.seitova@astana-medical.test',
       '1988-04-04', 'female', 'Astana, Kabanbay Batyr 4'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000005'::uuid, '', 'Berik',     'Sagyndykov',
       '860505300015', '+77010000005', 'berik.sagyndykov@astana-medical.test',
       '1986-05-05', 'male',   'Astana, Republic Ave 55'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000006'::uuid, '', 'Madina',    'Tursunova',
       '890606300016', '+77010000006', 'madina.tursunova@shymkent-clinic.test',
       '1989-06-06', 'female', 'Shymkent, Tauke Khan Ave 6'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000007'::uuid, '', 'Erlan',     'Kanatov',
       '900707300017', '+77010000007', 'erlan.kanatov@shymkent-clinic.test',
       '1990-07-07', 'male',   'Shymkent, Baitursynov St 17'),

    -- Doctors (08..27)
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000008'::uuid, '', 'Nurlan',    'Aitbay',
       '780808300018', '+77010000008', 'nurlan.aitbay@almaty-central.test',
       '1978-08-08', 'male',   'Almaty, Dostyk Ave 40'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000009'::uuid, '', 'Gulnara',   'Sultanova',
       '820909300019', '+77010000009', 'gulnara.sultanova@almaty-central.test',
       '1982-09-09', 'female', 'Almaty, Gogol St 88'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000010'::uuid, '', 'Askar',     'Ismailov',
       '751010300020', '+77010000010', 'askar.ismailov@almaty-central.test',
       '1975-10-10', 'male',   'Almaty, Tole Bi St 100'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000011'::uuid, '', 'Aisha',     'Karimova',
       '831111300021', '+77010000011', 'aisha.karimova@almaty-central.test',
       '1983-11-11', 'female', 'Almaty, Panfilov St 11'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000012'::uuid, '', 'Saule',     'Abenova',
       '791212300022', '+77010000012', 'saule.abenova@almaty-central.test',
       '1979-12-12', 'female', 'Almaty, Seifullin Ave 120'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000013'::uuid, '', 'Zhanar',    'Omarova',
       '860113300023', '+77010000013', 'zhanar.omarova@almaty-central.test',
       '1986-01-13', 'female', 'Almaty, Kurmangazy St 13'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000014'::uuid, '', 'Ruslan',    'Myrzabekov',
       '770214300024', '+77010000014', 'ruslan.myrzabekov@almaty-central.test',
       '1977-02-14', 'male',   'Almaty, Nauryzbay Batyr St 14'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000015'::uuid, '', 'Dastan',    'Kairatov',
       '840315300025', '+77010000015', 'dastan.kairatov@almaty-central.test',
       '1984-03-15', 'male',   'Almaty, Zheltoksan St 15'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000016'::uuid, '', 'Gulmira',   'Bekova',
       '810416300026', '+77010000016', 'gulmira.bekova@astana-medical.test',
       '1981-04-16', 'female', 'Astana, Turan Ave 16'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000017'::uuid, '', 'Serik',     'Aliyev',
       '850517300027', '+77010000017', 'serik.aliyev@astana-medical.test',
       '1985-05-17', 'male',   'Astana, Mangilik El 17'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000018'::uuid, '', 'Zarina',    'Zhakupova',
       '780618300028', '+77010000018', 'zarina.zhakupova@astana-medical.test',
       '1978-06-18', 'female', 'Astana, Dostyk Ave 18'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000019'::uuid, '', 'Kanat',     'Tolepbergen',
       '720719300029', '+77010000019', 'kanat.tolepbergen@astana-medical.test',
       '1972-07-19', 'male',   'Astana, Bogenbay Batyr 19'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000020'::uuid, '', 'Yerlan',    'Suleimenov',
       '870820300030', '+77010000020', 'yerlan.suleimenov@astana-medical.test',
       '1987-08-20', 'male',   'Astana, Abylai Khan Ave 20'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000021'::uuid, '', 'Gauhar',    'Amangeldi',
       '830921300031', '+77010000021', 'gauhar.amangeldi@astana-medical.test',
       '1983-09-21', 'female', 'Astana, Tauelsizdik Ave 21'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000022'::uuid, '', 'Murat',     'Beksultan',
       '761022300032', '+77010000022', 'murat.beksultan@shymkent-clinic.test',
       '1976-10-22', 'male',   'Shymkent, Republic Ave 22'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000023'::uuid, '', 'Aliya',     'Zhumabekova',
       '881123300033', '+77010000023', 'aliya.zhumabekova@shymkent-clinic.test',
       '1988-11-23', 'female', 'Shymkent, Kunayev St 23'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000024'::uuid, '', 'Bolat',     'Temirkhan',
       '791224300034', '+77010000024', 'bolat.temirkhan@shymkent-clinic.test',
       '1979-12-24', 'male',   'Shymkent, Kazybek Bi St 24'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000025'::uuid, '', 'Nursultan', 'Ospanov',
       '840125300035', '+77010000025', 'nursultan.ospanov@shymkent-clinic.test',
       '1984-01-25', 'male',   'Shymkent, Auezov St 25'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000026'::uuid, '', 'Aigerim',   'Tolegenova',
       '920226300036', '+77010000026', 'aigerim.tolegenova@pending.test',
       '1992-02-26', 'female', 'Karaganda, Bukhar Zhyrau Ave 26'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000027'::uuid, '', 'Ruslan',    'Bekmuhambet',
       '850327300037', '+77010000027', 'ruslan.bekmuhambet@rejected.test',
       '1985-03-27', 'male',   'Pavlodar, Lenina St 27'),

    -- Patients (28..37)
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000028'::uuid, '', 'Arman',     'Bekov',
       '950428300038', '+77010000028', 'arman.bekov@patient.test',
       '1995-04-28', 'male',   'Almaty, Al-Farabi Ave 28'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000029'::uuid, '', 'Damir',     'Nurlan',
       '920529300039', '+77010000029', 'damir.nurlan@patient.test',
       '1992-05-29', 'male',   'Almaty, Rayimbek Ave 29'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000030'::uuid, '', 'Asel',      'Kabiyeva',
       '980630300040', '+77010000030', 'asel.kabiyeva@patient.test',
       '1998-06-30', 'female', 'Almaty, Shevchenko St 30'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000031'::uuid, '', 'Meruert',   'Sagynova',
       '930731300041', '+77010000031', 'meruert.sagynova@patient.test',
       '1993-07-31', 'female', 'Astana, Sarayshyk St 31'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000032'::uuid, '', 'Yerbol',    'Aitkhozhin',
       '910801300042', '+77010000032', 'yerbol.aitkhozhin@patient.test',
       '1991-08-01', 'male',   'Astana, Akzhol St 32'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000033'::uuid, '', 'Kuralay',   'Satybaldieva',
       '960902300043', '+77010000033', 'kuralay.satybaldieva@patient.test',
       '1996-09-02', 'female', 'Astana, Saryarka Ave 33'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000034'::uuid, '', 'Azat',      'Rakhymbay',
       '941003300044', '+77010000034', 'azat.rakhymbay@patient.test',
       '1994-10-03', 'male',   'Shymkent, Adyrbekov St 34'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000035'::uuid, '', 'Lyazzat',   'Dyussenova',
       '971104300045', '+77010000035', 'lyazzat.dyussenova@patient.test',
       '1997-11-04', 'female', 'Shymkent, Turkestan St 35'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000036'::uuid, '', 'Tamerlan',  'Orazaly',
       '891205300046', '+77010000036', 'tamerlan.orazaly@patient.test',
       '1989-12-05', 'male',   'Karaganda, Universitet St 36'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000037'::uuid, '', 'Gulzhan',   'Zhakenova',
       '920106300047', '+77010000037', 'gulzhan.zhakenova@patient.test',
       '1992-01-06', 'female', 'Karaganda, Abdirov Ave 37')
) AS v(id, avatar_path, first_name, last_name, iin, phone_number, email,
       birth_date, gender, address)
CROSS JOIN _pw AS pw;

-- -----------------------------------------------------------------------------
-- USERS_ROLES  (roles: 1=user, 2=admin, 3=doctor; all users get role 1)
-- -----------------------------------------------------------------------------
-- Every user gets the base `user` role.
INSERT INTO users_roles (user_id, role_id)
SELECT id, 1 FROM users;

-- Additional `admin` role for the platform admin.
INSERT INTO users_roles (user_id, role_id) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000001', 2);

-- Additional `doctor` role for all 20 doctor users (IDs 08..27).
INSERT INTO users_roles (user_id, role_id)
SELECT id, 3 FROM users
WHERE id >= 'aaaaaaaa-aaaa-aaaa-aaaa-000000000008'::uuid
  AND id <= 'aaaaaaaa-aaaa-aaaa-aaaa-000000000027'::uuid;

-- =============================================================================
-- ORGANIZATIONS
-- =============================================================================
INSERT INTO organizations (id, avatar_path, name, uin, address, phone_number,
                           launch_date, working_hours, rating, is_active) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000001',
     '',
     'Almaty Central Hospital',
     '111111111001',
     'Almaty, Dostyk Ave 100',
     '+77272000001',
     '2010-05-01',
     'Mon-Fri 08:00-20:00, Sat 09:00-14:00',
     4.70, TRUE),
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000002',
     '',
     'Astana Medical Center',
     '111111111002',
     'Astana, Mangilik El Ave 200',
     '+77172000002',
     '2015-09-15',
     'Mon-Sun 24/7',
     4.50, TRUE),
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000003',
     '',
     'Shymkent Family Clinic',
     '111111111003',
     'Shymkent, Republic Ave 300',
     '+77252000003',
     '2019-03-10',
     'Mon-Fri 09:00-18:00',
     4.20, TRUE);

-- -----------------------------------------------------------------------------
-- ORG ADMINS
-- -----------------------------------------------------------------------------
INSERT INTO orgs_admins (org_id, admin_id) VALUES
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000001', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000002'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000001', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000003'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000002', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000004'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000002', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000005'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000003', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000006'),
    ('bbbbbbbb-bbbb-bbbb-bbbb-000000000003', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000007');

-- =============================================================================
-- DEPARTMENTS
-- =============================================================================
INSERT INTO departments (id, org_id, name, code, is_enabled, is_active) VALUES
    -- Almaty Central (01..05)
    ('cccccccc-cccc-cccc-cccc-000000000001', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000001', 'Cardiology',    'CARD', TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000002', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000001', 'Neurology',     'NEUR', TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000003', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000001', 'Pediatrics',    'PEDI', TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000004', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000001', 'Emergency',     'EMER', TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000005', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000001', 'Dermatology',   'DERM', TRUE, TRUE),
    -- Astana Medical (06..09)
    ('cccccccc-cccc-cccc-cccc-000000000006', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000002', 'Cardiology',    'CARD', TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000007', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000002', 'Oncology',      'ONCO', TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000008', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000002', 'Surgery',       'SURG', TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000009', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000002', 'OB-GYN',        'OBGY', TRUE, TRUE),
    -- Shymkent Family Clinic (10..12)
    ('cccccccc-cccc-cccc-cccc-000000000010', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000003', 'General Practice', 'GP',   TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000011', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000003', 'Pediatrics',       'PEDI', TRUE, TRUE),
    ('cccccccc-cccc-cccc-cccc-000000000012', 'bbbbbbbb-bbbb-bbbb-bbbb-000000000003', 'Dermatology',      'DERM', TRUE, TRUE);

-- =============================================================================
-- DOCTORS  (profile rows in `doctors` table; verification fields come from 000003)
-- =============================================================================
-- Approved doctors: ids 08..25 (user ids map 1:1 to the trailing digits for clarity).
-- Pending: user 26. Rejected: user 27.
INSERT INTO doctors (id, user_id, education, experience,
                     license_number, license_country, license_issued_at, license_expires_at,
                     verification_status, verified_by, verified_at, rejection_reason) VALUES
    ('dddddddd-dddd-dddd-dddd-000000000008', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000008',
     'MD, Kazakh National Medical University (2003). PhD in Cardiology (2010).',
     '20+ years in interventional cardiology; 500+ angioplasties performed.',
     'KZ-MD-100008', 'KZ', '2010-06-01', '2030-06-01',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '200 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000009', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000009',
     'MD, Semey State Medical University (2006).',
     '15 years general cardiology and non-invasive diagnostics.',
     'KZ-MD-100009', 'KZ', '2013-09-10', '2028-09-10',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '180 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000010', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000010',
     'MD, I.M. Sechenov First Moscow State Medical University (2000). DSc (2011).',
     'Department head for 10 years; specialist in cerebrovascular disease.',
     'KZ-MD-100010', 'KZ', '2011-07-15', '2031-07-15',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '220 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000011', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000011',
     'MD, Kazakh National Medical University (2008).',
     '12 years outpatient neurology; headache specialist.',
     'KZ-MD-100011', 'KZ', '2015-03-20', '2030-03-20',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '160 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000012', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000012',
     'MD, Karaganda Medical University (2004).',
     '18 years general pediatrics; neonatology certification.',
     'KZ-MD-100012', 'KZ', '2012-05-05', '2032-05-05',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '210 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000013', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000013',
     'MD, Kazakh National Medical University (2011).',
     '8 years pediatric infectious diseases.',
     'KZ-MD-100013', 'KZ', '2016-08-01', '2031-08-01',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '140 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000014', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000014',
     'MD, Karaganda Medical University (2002).',
     '22 years ER; ATLS instructor.',
     'KZ-MD-100014', 'KZ', '2010-01-15', '2030-01-15',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '240 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000015', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000015',
     'MD, Astana Medical University (2009).',
     '14 years clinical dermatology.',
     'KZ-MD-100015', 'KZ', '2014-11-12', '2029-11-12',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '170 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000016', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000016',
     'MD, Astana Medical University (2005). PhD (2013).',
     '17 years cardiology; arrhythmology specialist.',
     'KZ-MD-100016', 'KZ', '2013-02-28', '2033-02-28',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '230 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000017', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000017',
     'MD, Kazakh National Medical University (2010).',
     '11 years clinical cardiology; echocardiography.',
     'KZ-MD-100017', 'KZ', '2015-06-15', '2030-06-15',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '150 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000018', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000018',
     'MD, Semey State Medical University (2003). DSc in Oncology (2015).',
     '20 years medical oncology; clinical trials experience.',
     'KZ-MD-100018', 'KZ', '2015-10-01', '2035-10-01',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '260 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000019', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000019',
     'MD, Kazakh National Medical University (1998). PhD in General Surgery (2008).',
     '25 years general and abdominal surgery.',
     'KZ-MD-100019', 'KZ', '2008-04-01', '2033-04-01',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '250 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000020', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000020',
     'MD, Astana Medical University (2012).',
     '9 years general surgery; trauma focus.',
     'KZ-MD-100020', 'KZ', '2017-05-20', '2032-05-20',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '120 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000021', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000021',
     'MD, Kazakh National Medical University (2007).',
     '14 years obstetrics and gynecology; high-risk pregnancy specialist.',
     'KZ-MD-100021', 'KZ', '2014-03-10', '2029-03-10',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '190 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000022', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000022',
     'MD, South-Kazakhstan Medical Academy (2001).',
     '21 years family medicine.',
     'KZ-MD-100022', 'KZ', '2011-09-05', '2031-09-05',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '280 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000023', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000023',
     'MD, South-Kazakhstan Medical Academy (2013).',
     '9 years family medicine with pediatric concentration.',
     'KZ-MD-100023', 'KZ', '2018-02-15', '2033-02-15',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '130 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000024', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000024',
     'MD, South-Kazakhstan Medical Academy (2004).',
     '18 years outpatient pediatrics.',
     'KZ-MD-100024', 'KZ', '2012-07-25', '2032-07-25',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '215 days', ''),

    ('dddddddd-dddd-dddd-dddd-000000000025', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000025',
     'MD, Kazakh National Medical University (2009).',
     '13 years dermatology; cosmetic procedures.',
     'KZ-MD-100025', 'KZ', '2015-12-01', '2030-12-01',
     'approved', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '175 days', ''),

    -- Pending verification
    ('dddddddd-dddd-dddd-dddd-000000000026', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000026',
     'MD, Karaganda Medical University (2017).',
     '5 years residency in internal medicine; just submitted verification.',
     'KZ-MD-100026', 'KZ', '2022-04-10', '2027-04-10',
     'pending', NULL, NULL, ''),

    -- Rejected verification
    ('dddddddd-dddd-dddd-dddd-000000000027', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000027',
     'MD, claimed but unverified.',
     'N/A',
     'ZZ-FAKE-100027', 'ZZ', '2020-01-01', '2025-01-01',
     'rejected', 'aaaaaaaa-aaaa-aaaa-aaaa-000000000001', NOW() - INTERVAL '60 days',
     'License number could not be validated against the registry. Please submit an authentic document.');

-- =============================================================================
-- DOCTORS_DEPARTMENTS  (assignments -- dept admins flagged)
-- =============================================================================
INSERT INTO doctors_departments (id, doctor_id, department_id, position,
                                 description, appt_duration_in_minutes,
                                 is_dept_admin, rating, is_enabled, is_active) VALUES
    -- Almaty Central
    ('eeeeeeee-eeee-eeee-eeee-000000000001', 'dddddddd-dddd-dddd-dddd-000000000008', 'cccccccc-cccc-cccc-cccc-000000000001',
     'Head of Cardiology',   'Leads the interventional cardiology team.', 30, TRUE,  4.9, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000002', 'dddddddd-dddd-dddd-dddd-000000000009', 'cccccccc-cccc-cccc-cccc-000000000001',
     'Cardiologist',         'General cardiology consultations.',         30, FALSE, 4.6, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000003', 'dddddddd-dddd-dddd-dddd-000000000010', 'cccccccc-cccc-cccc-cccc-000000000002',
     'Head of Neurology',    'Cerebrovascular disease specialist.',       45, TRUE,  4.8, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000004', 'dddddddd-dddd-dddd-dddd-000000000011', 'cccccccc-cccc-cccc-cccc-000000000002',
     'Neurologist',          'Headache and migraine clinic.',             30, FALSE, 4.5, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000005', 'dddddddd-dddd-dddd-dddd-000000000012', 'cccccccc-cccc-cccc-cccc-000000000003',
     'Head of Pediatrics',   'Well-child visits and neonatology.',        30, TRUE,  4.9, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000006', 'dddddddd-dddd-dddd-dddd-000000000013', 'cccccccc-cccc-cccc-cccc-000000000003',
     'Pediatrician',         'Infectious diseases and vaccinations.',     30, FALSE, 4.7, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000007', 'dddddddd-dddd-dddd-dddd-000000000014', 'cccccccc-cccc-cccc-cccc-000000000004',
     'Head of Emergency',    'On-call emergency leadership.',             20, TRUE,  4.6, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000008', 'dddddddd-dddd-dddd-dddd-000000000015', 'cccccccc-cccc-cccc-cccc-000000000005',
     'Head of Dermatology',  'General and cosmetic dermatology.',         20, TRUE,  4.4, TRUE, TRUE),

    -- Astana Medical
    ('eeeeeeee-eeee-eeee-eeee-000000000009', 'dddddddd-dddd-dddd-dddd-000000000016', 'cccccccc-cccc-cccc-cccc-000000000006',
     'Head of Cardiology',   'Arrhythmology and device implantation.',    45, TRUE,  4.8, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000010', 'dddddddd-dddd-dddd-dddd-000000000017', 'cccccccc-cccc-cccc-cccc-000000000006',
     'Cardiologist',         'Echocardiography and stress testing.',      30, FALSE, 4.5, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000011', 'dddddddd-dddd-dddd-dddd-000000000018', 'cccccccc-cccc-cccc-cccc-000000000007',
     'Head of Oncology',     'Solid tumor medical oncology.',             60, TRUE,  4.9, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000012', 'dddddddd-dddd-dddd-dddd-000000000019', 'cccccccc-cccc-cccc-cccc-000000000008',
     'Head of Surgery',      'General and abdominal surgery.',            60, TRUE,  4.8, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000013', 'dddddddd-dddd-dddd-dddd-000000000020', 'cccccccc-cccc-cccc-cccc-000000000008',
     'Surgeon',              'Trauma and emergency procedures.',          45, FALSE, 4.4, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000014', 'dddddddd-dddd-dddd-dddd-000000000021', 'cccccccc-cccc-cccc-cccc-000000000009',
     'Head of OB-GYN',       'High-risk pregnancy management.',           45, TRUE,  4.7, TRUE, TRUE),

    -- Shymkent Family Clinic
    ('eeeeeeee-eeee-eeee-eeee-000000000015', 'dddddddd-dddd-dddd-dddd-000000000022', 'cccccccc-cccc-cccc-cccc-000000000010',
     'Head of GP',           'Family medicine.',                          20, TRUE,  4.3, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000016', 'dddddddd-dddd-dddd-dddd-000000000023', 'cccccccc-cccc-cccc-cccc-000000000010',
     'General Practitioner', 'Family medicine with pediatric focus.',     20, FALSE, 4.2, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000017', 'dddddddd-dddd-dddd-dddd-000000000023', 'cccccccc-cccc-cccc-cccc-000000000011',
     'Pediatrician',         'Secondary assignment to Pediatrics.',       30, FALSE, 4.1, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000018', 'dddddddd-dddd-dddd-dddd-000000000024', 'cccccccc-cccc-cccc-cccc-000000000011',
     'Head of Pediatrics',   'Well-child visits.',                        30, TRUE,  4.5, TRUE, TRUE),
    ('eeeeeeee-eeee-eeee-eeee-000000000019', 'dddddddd-dddd-dddd-dddd-000000000025', 'cccccccc-cccc-cccc-cccc-000000000012',
     'Head of Dermatology',  'Cosmetic and medical dermatology.',         20, TRUE,  4.3, TRUE, TRUE);

-- =============================================================================
-- DOCTORS_SCHEDULE
-- =============================================================================
-- Every active doctors_departments row gets a Mon-Fri 09:00-20:00 roster.
INSERT INTO doctors_schedule (doctor_dept_id, weekday, start_time, end_time, is_enabled, is_active)
SELECT dd.id,
       wd::int,
       '09:00:00'::time,
       '20:00:00'::time,
       TRUE,
       TRUE
FROM doctors_departments dd
CROSS JOIN generate_series(1, 5) AS wd;

-- Heads of department (is_dept_admin=TRUE) also take Saturday 09:00-20:00.
INSERT INTO doctors_schedule (doctor_dept_id, weekday, start_time, end_time, is_enabled, is_active)
SELECT dd.id,
       6,
       '09:00:00'::time,
       '20:00:00'::time,
       TRUE,
       TRUE
FROM doctors_departments dd
WHERE dd.is_dept_admin = TRUE;

-- =============================================================================
-- APPOINTMENTS
-- =============================================================================
-- Mix of past (last 30 days), today, and future (next 30 days). Unique constraint
-- is (doctor_dept_id, date, time), so we stagger by offsetting time per patient.
INSERT INTO appointments (id, user_id, doctor_dept_id, date, time, is_online,
                          is_enabled, is_on_schedule) VALUES
    -- ---- PAST ----
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'eeeeeeee-eeee-eeee-eeee-000000000001', CURRENT_DATE - 30, '10:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000029',
     'eeeeeeee-eeee-eeee-eeee-000000000001', CURRENT_DATE - 28, '11:30', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'eeeeeeee-eeee-eeee-eeee-000000000002', CURRENT_DATE - 25, '14:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000031',
     'eeeeeeee-eeee-eeee-eeee-000000000003', CURRENT_DATE - 22, '09:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000032',
     'eeeeeeee-eeee-eeee-eeee-000000000005', CURRENT_DATE - 20, '12:00', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000033',
     'eeeeeeee-eeee-eeee-eeee-000000000005', CURRENT_DATE - 20, '14:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000034',
     'eeeeeeee-eeee-eeee-eeee-000000000007', CURRENT_DATE - 18, '15:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000035',
     'eeeeeeee-eeee-eeee-eeee-000000000008', CURRENT_DATE - 15, '10:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000036',
     'eeeeeeee-eeee-eeee-eeee-000000000009', CURRENT_DATE - 14, '11:00', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000037',
     'eeeeeeee-eeee-eeee-eeee-000000000011', CURRENT_DATE - 12, '13:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'eeeeeeee-eeee-eeee-eeee-000000000012', CURRENT_DATE - 10, '09:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000029',
     'eeeeeeee-eeee-eeee-eeee-000000000014', CURRENT_DATE - 9,  '10:30', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'eeeeeeee-eeee-eeee-eeee-000000000015', CURRENT_DATE - 8,  '13:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000031',
     'eeeeeeee-eeee-eeee-eeee-000000000016', CURRENT_DATE - 7,  '15:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000032',
     'eeeeeeee-eeee-eeee-eeee-000000000018', CURRENT_DATE - 6,  '11:00', TRUE,  TRUE, TRUE),
    -- One cancelled appointment
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000033',
     'eeeeeeee-eeee-eeee-eeee-000000000019', CURRENT_DATE - 5,  '10:00', FALSE, TRUE, FALSE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000034',
     'eeeeeeee-eeee-eeee-eeee-000000000009', CURRENT_DATE - 4,  '14:00', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000035',
     'eeeeeeee-eeee-eeee-eeee-000000000010', CURRENT_DATE - 3,  '16:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000036',
     'eeeeeeee-eeee-eeee-eeee-000000000013', CURRENT_DATE - 2,  '09:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000037',
     'eeeeeeee-eeee-eeee-eeee-000000000004', CURRENT_DATE - 1,  '11:00', TRUE,  TRUE, TRUE),

    -- ---- TODAY ----
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'eeeeeeee-eeee-eeee-eeee-000000000001', CURRENT_DATE,       '10:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000029',
     'eeeeeeee-eeee-eeee-eeee-000000000003', CURRENT_DATE,       '11:30', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'eeeeeeee-eeee-eeee-eeee-000000000005', CURRENT_DATE,       '13:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000031',
     'eeeeeeee-eeee-eeee-eeee-000000000009', CURRENT_DATE,       '14:30', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000032',
     'eeeeeeee-eeee-eeee-eeee-000000000015', CURRENT_DATE,       '16:00', FALSE, TRUE, TRUE),

    -- ---- FUTURE ----
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000033',
     'eeeeeeee-eeee-eeee-eeee-000000000001', CURRENT_DATE + 1,   '09:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000034',
     'eeeeeeee-eeee-eeee-eeee-000000000002', CURRENT_DATE + 1,   '10:30', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000035',
     'eeeeeeee-eeee-eeee-eeee-000000000003', CURRENT_DATE + 2,   '11:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000036',
     'eeeeeeee-eeee-eeee-eeee-000000000004', CURRENT_DATE + 3,   '14:00', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000037',
     'eeeeeeee-eeee-eeee-eeee-000000000005', CURRENT_DATE + 3,   '15:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'eeeeeeee-eeee-eeee-eeee-000000000006', CURRENT_DATE + 4,   '09:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000029',
     'eeeeeeee-eeee-eeee-eeee-000000000007', CURRENT_DATE + 5,   '10:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'eeeeeeee-eeee-eeee-eeee-000000000008', CURRENT_DATE + 6,   '12:00', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000031',
     'eeeeeeee-eeee-eeee-eeee-000000000009', CURRENT_DATE + 7,   '13:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000032',
     'eeeeeeee-eeee-eeee-eeee-000000000010', CURRENT_DATE + 8,   '09:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000033',
     'eeeeeeee-eeee-eeee-eeee-000000000011', CURRENT_DATE + 9,   '11:00', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000034',
     'eeeeeeee-eeee-eeee-eeee-000000000012', CURRENT_DATE + 10,  '14:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000035',
     'eeeeeeee-eeee-eeee-eeee-000000000013', CURRENT_DATE + 11,  '15:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000036',
     'eeeeeeee-eeee-eeee-eeee-000000000014', CURRENT_DATE + 12,  '09:00', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000037',
     'eeeeeeee-eeee-eeee-eeee-000000000015', CURRENT_DATE + 13,  '10:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'eeeeeeee-eeee-eeee-eeee-000000000016', CURRENT_DATE + 14,  '12:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000029',
     'eeeeeeee-eeee-eeee-eeee-000000000018', CURRENT_DATE + 15,  '13:30', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'eeeeeeee-eeee-eeee-eeee-000000000019', CURRENT_DATE + 16,  '15:00', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000031',
     'eeeeeeee-eeee-eeee-eeee-000000000001', CURRENT_DATE + 20,  '09:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000032',
     'eeeeeeee-eeee-eeee-eeee-000000000003', CURRENT_DATE + 22,  '10:30', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000033',
     'eeeeeeee-eeee-eeee-eeee-000000000005', CURRENT_DATE + 25,  '11:30', FALSE, TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000034',
     'eeeeeeee-eeee-eeee-eeee-000000000009', CURRENT_DATE + 28,  '13:00', TRUE,  TRUE, TRUE),
    (gen_random_uuid(), 'aaaaaaaa-aaaa-aaaa-aaaa-000000000035',
     'eeeeeeee-eeee-eeee-eeee-000000000011', CURRENT_DATE + 30,  '14:30', FALSE, TRUE, TRUE);

-- =============================================================================
-- CHATS  (one per user + doctor_dept pair — enforced by unique constraint)
-- =============================================================================
INSERT INTO chats (id, user_id, doctor_dept_id) VALUES
    ('ffffffff-cccc-cccc-cccc-000000000001',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000028', 'eeeeeeee-eeee-eeee-eeee-000000000001'),
    ('ffffffff-cccc-cccc-cccc-000000000002',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000029', 'eeeeeeee-eeee-eeee-eeee-000000000003'),
    ('ffffffff-cccc-cccc-cccc-000000000003',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000030', 'eeeeeeee-eeee-eeee-eeee-000000000005'),
    ('ffffffff-cccc-cccc-cccc-000000000004',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000031', 'eeeeeeee-eeee-eeee-eeee-000000000009'),
    ('ffffffff-cccc-cccc-cccc-000000000005',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000032', 'eeeeeeee-eeee-eeee-eeee-000000000011'),
    ('ffffffff-cccc-cccc-cccc-000000000006',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000033', 'eeeeeeee-eeee-eeee-eeee-000000000012'),
    ('ffffffff-cccc-cccc-cccc-000000000007',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000034', 'eeeeeeee-eeee-eeee-eeee-000000000015'),
    ('ffffffff-cccc-cccc-cccc-000000000008',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000035', 'eeeeeeee-eeee-eeee-eeee-000000000018');

-- =============================================================================
-- CHAT MESSAGES
-- =============================================================================
-- sender_id references users(id). For doctor-side messages we use the doctor's
-- user_id (the user who owns the doctor profile backing the doctors_departments row).
INSERT INTO chat_messages (id, chat_id, sender_id, text_content, created_at) VALUES
    -- Chat 1: Arman <-> Dr Nurlan Aitbay (Almaty Cardiology)
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000001',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'Hello doctor, I have been feeling chest tightness after my last visit.',
     NOW() - INTERVAL '3 days'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000001',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000008',
     'Thanks for reaching out. Can you describe how long it lasts and what triggers it?',
     NOW() - INTERVAL '3 days' + INTERVAL '2 hours'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000001',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'About 15 minutes, usually after climbing stairs. Attaching my latest ECG.',
     NOW() - INTERVAL '2 days'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000001',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000008',
     'Received. Please come in tomorrow; I will run a stress test.',
     NOW() - INTERVAL '2 days' + INTERVAL '3 hours'),

    -- Chat 2: Damir <-> Dr Askar Ismailov (Almaty Neurology)
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000002',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000029',
     'My migraines are getting worse in the morning.',
     NOW() - INTERVAL '5 days'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000002',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000010',
     'Let us review your medication dose at our next appointment.',
     NOW() - INTERVAL '4 days'),

    -- Chat 3: Asel <-> Dr Saule Abenova (Almaty Pediatrics)
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000003',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'Good morning, my son has a fever of 38.5 since last night.',
     NOW() - INTERVAL '2 days'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000003',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000012',
     'Keep him hydrated and monitor. If it crosses 39 or persists 48h, come in.',
     NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000003',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'Thank you. I will report back tomorrow.',
     NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),

    -- Chat 4: Meruert <-> Dr Gulmira Bekova (Astana Cardiology)
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000004',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000031',
     'My Holter results are ready. Where should I send them?',
     NOW() - INTERVAL '7 days'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000004',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000016',
     'Attach the PDF here. I will review and call you within 24 hours.',
     NOW() - INTERVAL '7 days' + INTERVAL '30 minutes'),

    -- Chat 5: Yerbol <-> Dr Zarina Zhakupova (Astana Oncology)
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000005',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000032',
     'Requesting a follow-up after my last imaging.',
     NOW() - INTERVAL '10 days'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000005',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000018',
     'Imaging looks stable. Keep the current regimen; next appointment in 4 weeks.',
     NOW() - INTERVAL '9 days'),

    -- Chat 6: Kuralay <-> Dr Kanat Tolepbergen (Astana Surgery)
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000006',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000033',
     'Post-op wound is a little red. Is this normal?',
     NOW() - INTERVAL '1 day'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000006',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000019',
     'Slight redness is normal day 5. Send a photo; I will judge.',
     NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),

    -- Chat 7: Azat <-> Dr Murat Beksultan (Shymkent GP)
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000007',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000034',
     'Need a prescription refill for my blood pressure meds.',
     NOW() - INTERVAL '4 hours'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000007',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000022',
     'Sent to your pharmacy. Pick up tomorrow.',
     NOW() - INTERVAL '3 hours'),

    -- Chat 8: Lyazzat <-> Dr Bolat Temirkhan (Shymkent Pediatrics)
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000008',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000035',
     'Scheduling the vaccination for my daughter.',
     NOW() - INTERVAL '6 days'),
    (gen_random_uuid(), 'ffffffff-cccc-cccc-cccc-000000000008',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000024',
     'Any morning next week works. Book through the app.',
     NOW() - INTERVAL '6 days' + INTERVAL '2 hours');

-- =============================================================================
-- MESSAGE ATTACHMENTS
-- =============================================================================
-- Attach files to two messages: Arman's ECG and Kuralay's wound photo.
INSERT INTO message_attachments (id, message_id, file_path)
SELECT gen_random_uuid(), m.id, 'https://cdn.medlink.test/dev/ecg-sample-001.pdf'
FROM chat_messages m
WHERE m.chat_id = 'ffffffff-cccc-cccc-cccc-000000000001'
  AND m.text_content LIKE '%ECG%'
LIMIT 1;

INSERT INTO message_attachments (id, message_id, file_path)
SELECT gen_random_uuid(), m.id, 'https://cdn.medlink.test/dev/wound-photo-006.jpg'
FROM chat_messages m
WHERE m.chat_id = 'ffffffff-cccc-cccc-cccc-000000000006'
  AND m.sender_id = 'aaaaaaaa-aaaa-aaaa-aaaa-000000000033'
LIMIT 1;

-- =============================================================================
-- APRIL 20 DEMO (Astana Cardiology head — Dr Gulmira Bekova)
-- =============================================================================
-- Matches the platform-wide 09:00-20:00 roster — this block is kept for
-- symmetry with the earlier one-off override and as the hook point for
-- any future April-20-specific tweaks.
DELETE FROM doctors_schedule
 WHERE doctor_dept_id = 'eeeeeeee-eeee-eeee-eeee-000000000009'
   AND weekday = 1;
INSERT INTO doctors_schedule (doctor_dept_id, weekday, start_time, end_time,
                              is_enabled, is_active)
VALUES ('eeeeeeee-eeee-eeee-eeee-000000000009', 1,
        '09:00:00', '20:00:00', TRUE, TRUE);

-- Deterministic-id appointments so encounter/prescription/notification
-- seeds below can link by FK without `gen_random_uuid` chasing.
INSERT INTO appointments (id, user_id, doctor_dept_id, date, time,
                          is_online, is_enabled, is_on_schedule, status) VALUES
    -- Completed earlier in the day (encounter + prescription attached).
    ('99999999-9999-9999-9999-000000000001',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'eeeeeeee-eeee-eeee-eeee-000000000009',
     DATE '2026-04-20', '09:30', TRUE,  TRUE, TRUE, 'completed'),
    -- Confirmed, upcoming (notification seeded).
    ('99999999-9999-9999-9999-000000000002',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000029',
     'eeeeeeee-eeee-eeee-eeee-000000000009',
     DATE '2026-04-20', '11:00', TRUE,  TRUE, TRUE, 'confirmed'),
    -- Scheduled, upcoming (fresh booking target).
    ('99999999-9999-9999-9999-000000000003',
     'aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'eeeeeeee-eeee-eeee-eeee-000000000009',
     DATE '2026-04-20', '13:30', FALSE, TRUE, TRUE, 'scheduled');

-- Flip past-dated, still-`scheduled` visits to `completed` so the "Past"
-- tab and flat prescriptions history don't look suspiciously empty.
UPDATE appointments
   SET status = 'completed'
 WHERE date < CURRENT_DATE
   AND is_on_schedule = TRUE
   AND status = 'scheduled';

-- The one cancelled row in the past-appointments block uses the
-- cancelled status + reason so the UI renders the red "Reason" pill.
UPDATE appointments
   SET status = 'cancelled',
       cancellation_reason = 'Feeling better, no longer need the visit',
       cancelled_by = user_id
 WHERE date = CURRENT_DATE - 5
   AND is_on_schedule = FALSE
   AND status = 'scheduled';

-- =============================================================================
-- PATIENT HEALTH PROFILES
-- =============================================================================
-- Arman carries a penicillin allergy — when the doctor opens his
-- appointment the amber alert in PatientHealthSnapshot lights up.
INSERT INTO patient_health_profiles (user_id, blood_type, height_cm, weight_kg,
                                     allergies, chronic_conditions,
                                     current_medications,
                                     emergency_contact_name,
                                     emergency_contact_phone, notes) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000028',
     'O+', 178, 82.5,
     'Penicillin (severe rash + swelling)',
     'Mild hypertension',
     'Lisinopril 10 mg daily',
     'Aigul Bekova', '+77019001234',
     'Prefers morning visits.'),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000029',
     'A-', 165, 60.0,
     'No known allergies',
     '', '', '', '', ''),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000030',
     'B+', 182, 90.0,
     'Shellfish',
     'Asthma (well-controlled)',
     'Salbutamol inhaler PRN',
     'Askhat Nurseit', '+77019002345', '');

-- =============================================================================
-- ENCOUNTERS (clinical notes for the demo completed visit)
-- =============================================================================
INSERT INTO encounters (appointment_id, doctor_id, note, diagnosis, follow_up)
VALUES
    ('99999999-9999-9999-9999-000000000001',
     'dddddddd-dddd-dddd-dddd-000000000016',
     'Patient presented with occasional chest tightness during exertion. '
     'ECG normal. Reviewed medications and confirmed compliance.',
     'Stable hypertension. No acute ischemic findings.',
     'Continue lisinopril. Follow-up in 3 months with repeat ECG.');

-- =============================================================================
-- PRESCRIPTIONS
-- =============================================================================
INSERT INTO prescriptions (appointment_id, doctor_id, drug_name, dose,
                           frequency, duration_days, notes) VALUES
    ('99999999-9999-9999-9999-000000000001',
     'dddddddd-dddd-dddd-dddd-000000000016',
     'Atorvastatin', '20 mg', 'Once daily at night', 90,
     'Monitor LFT at next visit.'),
    ('99999999-9999-9999-9999-000000000001',
     'dddddddd-dddd-dddd-dddd-000000000016',
     'Aspirin', '75 mg', 'Once daily with food', 180, '');

-- =============================================================================
-- NOTIFICATIONS (patient-facing bell content)
-- =============================================================================
INSERT INTO notifications (user_id, kind, title, body, payload) VALUES
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000028', 'appt.completed',
     'Appointment completed',
     'Your visit with Dr. Gulmira Bekova is marked complete. Notes and '
     'prescriptions are in your records.',
     jsonb_build_object(
        'appointment_id', '99999999-9999-9999-9999-000000000001',
        'status', 'completed')),
    ('aaaaaaaa-aaaa-aaaa-aaaa-000000000029', 'appt.confirmed',
     'Appointment confirmed',
     'Dr. Gulmira Bekova confirmed your upcoming visit.',
     jsonb_build_object(
        'appointment_id', '99999999-9999-9999-9999-000000000002',
        'status', 'confirmed'));

-- =============================================================================
-- Summary (handy when running interactively)
-- =============================================================================
DO $$
DECLARE
    r record;
BEGIN
    RAISE NOTICE '---------------- Medlink seed summary ----------------';
    FOR r IN
        SELECT 'users'                   AS tbl, COUNT(*)::bigint AS n FROM users
        UNION ALL SELECT 'users_roles',             COUNT(*) FROM users_roles
        UNION ALL SELECT 'organizations',           COUNT(*) FROM organizations
        UNION ALL SELECT 'orgs_admins',             COUNT(*) FROM orgs_admins
        UNION ALL SELECT 'departments',             COUNT(*) FROM departments
        UNION ALL SELECT 'doctors',                 COUNT(*) FROM doctors
        UNION ALL SELECT 'doctors_departments',     COUNT(*) FROM doctors_departments
        UNION ALL SELECT 'doctors_schedule',        COUNT(*) FROM doctors_schedule
        UNION ALL SELECT 'appointments',            COUNT(*) FROM appointments
        UNION ALL SELECT 'patient_health_profiles', COUNT(*) FROM patient_health_profiles
        UNION ALL SELECT 'encounters',              COUNT(*) FROM encounters
        UNION ALL SELECT 'prescriptions',           COUNT(*) FROM prescriptions
        UNION ALL SELECT 'notifications',           COUNT(*) FROM notifications
        UNION ALL SELECT 'chats',                   COUNT(*) FROM chats
        UNION ALL SELECT 'chat_messages',           COUNT(*) FROM chat_messages
        UNION ALL SELECT 'message_attachments',     COUNT(*) FROM message_attachments
    LOOP
        RAISE NOTICE '  % %', rpad(r.tbl, 26), r.n;
    END LOOP;
    RAISE NOTICE 'Default password for every user: password123';
    RAISE NOTICE '------------------------------------------------------';
END $$;

COMMIT;
